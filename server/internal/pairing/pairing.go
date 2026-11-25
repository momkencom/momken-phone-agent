package pairing

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
	"momken-phone-agent/server/internal/relay"
)

type AuthConfig struct {
	Email        string
	PasswordHash string
}
type loginSession struct {
	expires time.Time
	csrf    string
}
type Service struct {
	db           *sql.DB
	relay        *relay.Relay
	auth         AuthConfig
	sessionMu    sync.Mutex
	sessions     map[string]loginSession
	failedLogins map[string][]time.Time
}

func New(db *sql.DB, r *relay.Relay, auth ...AuthConfig) *Service {
	config := AuthConfig{}
	if len(auth) > 0 {
		config = auth[0]
	}
	return &Service{db: db, relay: r, auth: config, sessions: map[string]loginSession{}, failedLogins: map[string][]time.Time{}}
}

func (s *Service) Migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS phone_device_pair_requests (
  device_code_hash TEXT PRIMARY KEY,
  user_code TEXT NOT NULL UNIQUE,
  approval_nonce TEXT NOT NULL,
  device_id TEXT NOT NULL,
  device_name TEXT NOT NULL,
  code_challenge TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('pending','approved','consumed','expired','denied')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  approved_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS phone_device_pair_user_code_idx ON phone_device_pair_requests(user_code);
CREATE TABLE IF NOT EXISTS phone_device_credentials (
  device_id TEXT PRIMARY KEY,
  token_hash TEXT NOT NULL UNIQUE,
  device_name TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  revoked_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS phone_device_credentials_active_idx ON phone_device_credentials(revoked_at);
`)
	return err
}

func VerifyPKCE(verifier, challenge string) bool {
	if len(verifier) < 43 || len(verifier) > 128 || len(challenge) != 43 {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	expected := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(expected), []byte(challenge)) == 1
}

func randomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/device/pair/start", s.start)
	mux.HandleFunc("/device/pair/token", s.token)
	mux.HandleFunc("/device/pair/revoke", s.revoke)
	mux.HandleFunc("/device/login", s.login)
	mux.HandleFunc("/device/logout", s.logout)
	mux.HandleFunc("/device/authorize", s.authorizePage)
	mux.HandleFunc("/device/approve", s.approve)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Service) start(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	var body struct {
		DeviceID   string `json:"device_id"`
		DeviceName string `json:"device_name"`
		Challenge  string `json:"code_challenge"`
		Method     string `json:"code_challenge_method"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	if body.DeviceID == "" || len(body.DeviceID) > 128 || body.DeviceName == "" || len(body.DeviceName) > 160 || body.Method != "S256" || len(body.Challenge) != 43 {
		writeJSON(w, 400, map[string]string{"error": "invalid device or PKCE parameters"})
		return
	}
	deviceCode, err := randomString(32)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not create pairing request"})
		return
	}
	nonce, err := randomString(24)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not create pairing request"})
		return
	}
	userCode, err := newUserCode()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not create pairing request"})
		return
	}
	_, err = s.db.Exec(`INSERT INTO phone_device_pair_requests(device_code_hash,user_code,approval_nonce,device_id,device_name,code_challenge,status,expires_at) VALUES($1,$2,$3,$4,$5,$6,'pending',now()+interval '5 minutes')`, tokenHash(deviceCode), userCode, nonce, body.DeviceID, body.DeviceName, body.Challenge)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not save pairing request"})
		return
	}
	writeJSON(w, 200, map[string]any{"device_code": deviceCode, "user_code": userCode, "verification_uri": "https://dev.phone.momken.com/device/authorize?user_code=" + userCode, "expires_in": 300, "interval": 2})
}

func newUserCode() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = alphabet[int(raw[i])%len(alphabet)]
	}
	return string(b[:4]) + "-" + string(b[4:]), nil
}

func urlQueryEscape(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, "+", "%2B"), " ", "%20")
}

func (s *Service) currentSession(r *http.Request) (string, loginSession, bool) {
	cookie, err := r.Cookie("momken_device_session")
	if err != nil {
		return "", loginSession{}, false
	}
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	session, ok := s.sessions[cookie.Value]
	if !ok || time.Now().After(session.expires) {
		delete(s.sessions, cookie.Value)
		return "", loginSession{}, false
	}
	return cookie.Value, session, true
}

func (s *Service) loginAllowed(ip string) bool {
	now := time.Now()
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	kept := s.failedLogins[ip][:0]
	for _, attempt := range s.failedLogins[ip] {
		if now.Sub(attempt) < 5*time.Minute {
			kept = append(kept, attempt)
		}
	}
	s.failedLogins[ip] = kept
	return len(kept) < 5
}

func (s *Service) recordFailedLogin(ip string) {
	s.sessionMu.Lock()
	s.failedLogins[ip] = append(s.failedLogins[ip], time.Now())
	s.sessionMu.Unlock()
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if _, _, ok := s.currentSession(r); ok {
			code := r.URL.Query().Get("user_code")
			http.Redirect(w, r, "/device/authorize?user_code="+url.QueryEscape(code), http.StatusSeeOther)
			return
		}
		s.renderLogin(w, r, "")
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := r.ParseForm(); err != nil {
		s.renderLogin(w, r, "Invalid request")
		return
	}
	ip := r.Header.Get("X-Real-IP")
	if ip == "" {
		ip = r.RemoteAddr
	}
	if !s.loginAllowed(ip) {
		http.Error(w, "Too many sign-in attempts. Try again in five minutes.", 429)
		return
	}
	email := strings.TrimSpace(strings.ToLower(r.Form.Get("email")))
	password := r.Form.Get("password")
	hash := strings.Replace(s.auth.PasswordHash, "$2y$", "$2a$", 1)
	if s.auth.Email == "" || hash == "" || email != strings.ToLower(s.auth.Email) || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		s.recordFailedLogin(ip)
		s.renderLogin(w, r, "Email or password is incorrect")
		return
	}
	id, err := randomString(32)
	if err != nil {
		http.Error(w, "could not create session", 500)
		return
	}
	csrf, err := randomString(24)
	if err != nil {
		http.Error(w, "could not create session", 500)
		return
	}
	s.sessionMu.Lock()
	for key, session := range s.sessions {
		if time.Now().After(session.expires) {
			delete(s.sessions, key)
		}
	}
	delete(s.failedLogins, ip)
	s.sessions[id] = loginSession{expires: time.Now().Add(20 * time.Minute), csrf: csrf}
	s.sessionMu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "momken_device_session", Value: id, Path: "/device/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode, MaxAge: 1200})
	code := strings.ToUpper(strings.TrimSpace(r.Form.Get("user_code")))
	http.Redirect(w, r, "/device/authorize?user_code="+url.QueryEscape(code), http.StatusSeeOther)
}

func (s *Service) renderLogin(w http.ResponseWriter, r *http.Request, message string) {
	ar := strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "ar")
	title, emailLabel, passwordLabel, submit, description, errorText := "Sign in to Momken", "Email", "Password", "Continue", "Use your Momken account to authorize this device.", ""
	if ar {
		title, emailLabel, passwordLabel, submit, description = "تسجيل الدخول إلى مُمكّن", "البريد الإلكتروني", "كلمة المرور", "متابعة", "سجّل الدخول إلى حسابك في مُمكّن لربط هذا الجهاز."
	}
	if message != "" {
		errorText = `<p style="color:#b42318;background:#fef3f2;padding:12px;border-radius:10px">` + html.EscapeString(message) + `</p>`
	}
	direction, lang := "ltr", "en"
	if ar {
		direction, lang = "rtl", "ar"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	userCode := r.URL.Query().Get("user_code")
	if userCode == "" {
		userCode = r.Form.Get("user_code")
	}
	_, _ = fmt.Fprintf(w, `<!doctype html><html lang="%s" dir="%s"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s</title><style>body{margin:0;background:#f5f6fa;color:#171923;font:16px system-ui;display:grid;min-height:100vh;place-items:center}.card{background:white;width:min(420px,calc(100%% - 40px));padding:30px;border-radius:22px;box-shadow:0 12px 45px #10182812}h1{font-size:24px;margin:0 0 8px}label{display:block;font-size:13px;font-weight:650;margin:18px 0 7px}input{box-sizing:border-box;width:100%%;padding:13px;border:1px solid #d0d5dd;border-radius:10px;font:inherit}button{width:100%%;border:0;border-radius:12px;padding:15px;background:#4f46e5;color:white;font-size:16px;font-weight:700;margin-top:22px;cursor:pointer}.muted{color:#667085;font-size:13px;line-height:1.6}</style><main class="card"><h1>%s</h1><p class="muted">%s</p>%s<form method="post" action="/device/login"><input type="hidden" name="user_code" value="%s"><label>%s</label><input type="email" name="email" autocomplete="username" required autofocus><label>%s</label><input type="password" name="password" autocomplete="current-password" required><button type="submit">%s</button></form></main></html>`, lang, direction, title, title, html.EscapeString(description), errorText, html.EscapeString(userCode), emailLabel, passwordLabel, submit)
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if id, _, ok := s.currentSession(r); ok {
		s.sessionMu.Lock()
		delete(s.sessions, id)
		s.sessionMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "momken_device_session", Value: "", Path: "/device/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode, MaxAge: -1})
	http.Redirect(w, r, "/device/login", http.StatusSeeOther)
}

func (s *Service) authorizePage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	_, session, authenticated := s.currentSession(r)
	if !authenticated {
		http.Redirect(w, r, "/device/login?user_code="+urlQueryEscape(r.URL.Query().Get("user_code")), http.StatusSeeOther)
		return
	}
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("user_code")))
	var deviceName, nonce, status string
	var expires time.Time
	err := s.db.QueryRow(`SELECT device_name,approval_nonce,status,expires_at FROM phone_device_pair_requests WHERE user_code=$1`, code).Scan(&deviceName, &nonce, &status, &expires)
	if err != nil || status != "pending" || time.Now().After(expires) {
		http.Error(w, "This device link has expired or was already used. Return to the app and try again.", 410)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	w.Header().Set("X-Frame-Options", "DENY")
	ar := strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "ar")
	lang, direction, heading, description, deviceLabel, approveLabel, fine := "en", "ltr", "Link this Android device", "You are authorizing Momken Phone Agent to connect this phone to your account.", "Device", "Approve and link device", "Only approve if you started this request in the Momken Phone Agent app. This code expires in five minutes."
	if ar {
		lang, direction, heading, description, deviceLabel, approveLabel, fine = "ar", "rtl", "ربط جهاز Android", "أنت توافق على ربط هذا الهاتف بحسابك في مُمكّن.", "الجهاز", "الموافقة وربط الجهاز", "وافق فقط إذا بدأت طلب الربط من تطبيق مُمكّن. تنتهي صلاحية الرمز خلال خمس دقائق."
	}
	_, _ = fmt.Fprintf(w, `<!doctype html><html lang="%s" dir="%s"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s · Momken</title><style>body{margin:0;background:#f5f6fa;color:#171923;font:16px system-ui;display:grid;min-height:100vh;place-items:center}.card{background:white;width:min(440px,calc(100%% - 40px));padding:30px;border-radius:22px;box-shadow:0 12px 45px #10182812}h1{font-size:24px;margin:0 0 8px}.muted{color:#667085;line-height:1.6}.code{font-size:25px;font-weight:800;letter-spacing:3px;background:#f2f4f7;padding:16px;border-radius:12px;text-align:center;margin:20px 0}.device{font-weight:650;margin:12px 0 24px}button{width:100%%;border:0;border-radius:12px;padding:15px;background:#4f46e5;color:white;font-size:16px;font-weight:700;cursor:pointer}.fine{font-size:12px;color:#667085;margin-top:18px}</style><main class="card"><h1>%s</h1><p class="muted">%s</p><div class="device">%s: %s</div><div class="code">%s</div><form method="post" action="/device/approve"><input type="hidden" name="user_code" value="%s"><input type="hidden" name="approval_nonce" value="%s"><input type="hidden" name="csrf" value="%s"><button type="submit">%s</button></form><p class="fine">%s</p></main></html>`, lang, direction, heading, heading, description, deviceLabel, html.EscapeString(deviceName), html.EscapeString(code), html.EscapeString(code), html.EscapeString(nonce), html.EscapeString(session.csrf), approveLabel, fine)
}

// isAllowedApprovalOrigin validates the HTTPS origin by scheme and authority.
// Some embedded Android WebViews submit opaque Origin ("null"). This is
// accepted only after session authentication; approve() still requires the
// session-bound CSRF token. Endpoint paths do not change a normal web origin.
func isAllowedApprovalOrigin(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "null" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Opaque != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	if !strings.EqualFold(u.Scheme, "https") || !strings.EqualFold(u.Hostname(), "dev.phone.momken.com") {
		return false
	}
	return u.Port() == "" || u.Port() == "443"
}

func (s *Service) approve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	_, session, authenticated := s.currentSession(r)
	if !authenticated {
		http.Error(w, "unauthorized", 401)
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && !isAllowedApprovalOrigin(origin) {
		log.Printf("device approval rejected origin: origin=%q host=%q referer=%q user_agent=%q", origin, r.Host, r.Referer(), r.UserAgent())
		http.Error(w, "invalid origin", 403)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	code := strings.ToUpper(strings.TrimSpace(r.Form.Get("user_code")))
	nonce := r.Form.Get("approval_nonce")
	if subtle.ConstantTimeCompare([]byte(r.Form.Get("csrf")), []byte(session.csrf)) != 1 {
		http.Error(w, "invalid csrf token", 403)
		return
	}
	result, err := s.db.Exec(`UPDATE phone_device_pair_requests SET status='approved',approved_at=now() WHERE user_code=$1 AND approval_nonce=$2 AND status='pending' AND expires_at>now()`, code, nonce)
	if err != nil {
		http.Error(w, "could not approve device", 500)
		return
	}
	count, _ := result.RowsAffected()
	if count != 1 {
		http.Error(w, "This device link has expired or was already used.", 410)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Device linked · Momken</title><body style="font:16px system-ui;background:#f5f6fa;display:grid;min-height:90vh;place-items:center;color:#171923"><main style="background:white;padding:32px;border-radius:20px;max-width:420px"><h1>Device approved</h1><p>You can return to Momken Phone Agent. The app will securely receive its device credential automatically.</p></main></body></html>`)
}

func (s *Service) token(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	var body struct {
		DeviceCode string `json:"device_code"`
		Verifier   string `json:"code_verifier"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	var deviceID, deviceName, challenge, status string
	var expires time.Time
	err := s.db.QueryRow(`SELECT device_id,device_name,code_challenge,status,expires_at FROM phone_device_pair_requests WHERE device_code_hash=$1`, tokenHash(body.DeviceCode)).Scan(&deviceID, &deviceName, &challenge, &status, &expires)
	if err != nil || time.Now().After(expires) {
		writeJSON(w, 410, map[string]string{"error": "expired_token"})
		return
	}
	if !VerifyPKCE(body.Verifier, challenge) {
		writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	if status == "pending" {
		writeJSON(w, 428, map[string]string{"error": "authorization_pending"})
		return
	}
	if status != "approved" {
		writeJSON(w, 410, map[string]string{"error": "pairing_request_consumed"})
		return
	}
	token, err := randomString(48)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "token_generation_failed"})
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "database_error"})
		return
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE phone_device_pair_requests SET status='consumed' WHERE device_code_hash=$1 AND status='approved' AND expires_at>now()`, tokenHash(body.DeviceCode))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "database_error"})
		return
	}
	count, _ := result.RowsAffected()
	if count != 1 {
		writeJSON(w, 410, map[string]string{"error": "pairing_request_consumed"})
		return
	}
	_, err = tx.Exec(`INSERT INTO phone_device_credentials(device_id,token_hash,device_name) VALUES($1,$2,$3) ON CONFLICT(device_id) DO UPDATE SET token_hash=EXCLUDED.token_hash,device_name=EXCLUDED.device_name,created_at=now(),revoked_at=NULL`, deviceID, tokenHash(token), deviceName)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could_not_register_device"})
		return
	}
	if err = tx.Commit(); err != nil {
		writeJSON(w, 500, map[string]string{"error": "database_error"})
		return
	}
	s.relay.AddDeviceToken(token)
	writeJSON(w, 200, map[string]string{"device_token": token, "device_id": deviceID})
}

func (s *Service) revoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", 405)
		return
	}
	auth := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if auth == "" || auth == r.Header.Get("Authorization") {
		http.Error(w, "unauthorized", 401)
		return
	}
	result, err := s.db.Exec(`UPDATE phone_device_credentials SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`, tokenHash(auth))
	if err != nil {
		http.Error(w, "could not revoke device", 500)
		return
	}
	count, _ := result.RowsAffected()
	if count != 1 {
		http.Error(w, "device not found", 404)
		return
	}
	s.relay.RemoveDeviceToken(auth)
	w.WriteHeader(http.StatusNoContent)
}

// DeviceIDForToken resolves an active paired-device bearer token without exposing its stored hash.
func (s *Service) DeviceIDForToken(token string) (string, bool) {
	if token == "" || s.db == nil {
		return "", false
	}
	var deviceID string
	err := s.db.QueryRow(`SELECT device_id FROM phone_device_credentials WHERE token_hash=$1 AND revoked_at IS NULL`, tokenHash(token)).Scan(&deviceID)
	return deviceID, err == nil && deviceID != ""
}

// SingleActiveDeviceID resolves the only active paired device for legacy single-device deployments.
// It deliberately fails closed when more than one device is paired.
func (s *Service) SingleActiveDeviceID() (string, bool) {
	if s.db == nil {
		return "", false
	}
	var deviceID string
	var count int
	err := s.db.QueryRow(`SELECT COALESCE(MIN(device_id), ''), COUNT(*) FROM phone_device_credentials WHERE revoked_at IS NULL`).Scan(&deviceID, &count)
	return deviceID, err == nil && count == 1 && deviceID != ""
}

func (s *Service) LoadActiveTokens() error {
	rows, err := s.db.Query(`SELECT token_hash FROM phone_device_credentials WHERE revoked_at IS NULL`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return err
		}
		s.relay.AddDeviceTokenHash(hash)
	}
	return rows.Err()
}

var ErrNotConfigured = errors.New("device pairing store is not configured")
