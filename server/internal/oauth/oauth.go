package oauth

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
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

type Config struct{ Issuer, Resource, Email, PasswordHash string }
type Service struct {
	db     *sql.DB
	config Config
	mu     sync.Mutex
	failed map[string][]time.Time
}
type authorizationCopy struct {
	lang, direction, heading, description, approve, deny, revoke, signOut string
}

func authorizationPageCopy(acceptLanguage string) authorizationCopy {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(acceptLanguage)), "ar") {
		return authorizationCopy{
			lang: "ar", direction: "rtl", heading: "ربط",
			description: "راجع صلاحيات الوصول التي يطلبها وكيل الذكاء الاصطناعي قبل الموافقة.",
			approve:     "الموافقة على الوصول", deny: "رفض",
			revoke: "يمكنك إلغاء وصول هذا الوكيل لاحقاً.", signOut: "تسجيل الخروج",
		}
	}
	return authorizationCopy{
		lang: "en", direction: "ltr", heading: "Connect",
		description: "Sign in to Momken and review the access requested by this AI agent.",
		approve:     "Approve access", deny: "Deny",
		revoke: "You can revoke this agent's access later.", signOut: "Sign out",
	}
}

type AccessTokenValidator interface {
	ValidateAccessToken(token, audience string) ([]string, bool)
}

var supportedScopes = map[string]bool{
	"phone:read": true, "apps:read": true, "apps:control": true, "apps:install": true,
	"screen:read": true, "screen:capture": true, "ui:inspect": true, "ui:control": true,
	"browser:control": true, "offline_access": true,
}
// legacyScopes are accepted only to let ChatGPT connections created against an
// older scope catalog reconnect. normalizeScopes deliberately drops them, so
// they are never shown as granted permissions or embedded in issued tokens.
var legacyScopes = map[string]bool{
	"contacts:read": true, "contacts:write": true,
	"sms:read": true, "sms:send": true, "calls:read": true,
	"media:read": true, "media:play": true, "media:manage": true,
	"files:read": true, "files:write": true, "files:manage": true,
	"apps:export": true, "apps:manage": true, "notifications:read": true,
}

func New(db *sql.DB, c Config) *Service {
	c.Issuer = strings.TrimRight(strings.TrimSpace(c.Issuer), "/")
	if c.Issuer == "" {
		c.Issuer = "https://dev.phone.momken.com"
	}
	if c.Resource == "" {
		c.Resource = c.Issuer + "/mcp"
	}
	return &Service{db: db, config: c, failed: map[string][]time.Time{}}
}
func (s *Service) Migrate() error {
	if s.db == nil {
		return errors.New("OAuth database is not configured")
	}
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS phone_oauth_clients (
 client_id TEXT PRIMARY KEY, client_name TEXT NOT NULL, redirect_uris JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS phone_oauth_codes (
 code_hash TEXT PRIMARY KEY, client_id TEXT NOT NULL REFERENCES phone_oauth_clients(client_id) ON DELETE CASCADE,
 redirect_uri TEXT NOT NULL, code_challenge TEXT NOT NULL, scope TEXT NOT NULL, audience TEXT NOT NULL, subject TEXT NOT NULL DEFAULT '',
 expires_at TIMESTAMPTZ NOT NULL, consumed_at TIMESTAMPTZ
);
CREATE TABLE IF NOT EXISTS phone_oauth_access_tokens (
 token_hash TEXT PRIMARY KEY, client_id TEXT NOT NULL REFERENCES phone_oauth_clients(client_id) ON DELETE CASCADE,
 subject TEXT NOT NULL, audience TEXT NOT NULL, scope TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 expires_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ, family_id TEXT
);
ALTER TABLE phone_oauth_access_tokens ADD COLUMN IF NOT EXISTS family_id TEXT;
ALTER TABLE phone_oauth_codes ADD COLUMN IF NOT EXISTS subject TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS phone_oauth_tokens_active_idx ON phone_oauth_access_tokens(expires_at,revoked_at);
CREATE TABLE IF NOT EXISTS phone_oauth_refresh_families (
 family_id TEXT PRIMARY KEY, client_id TEXT NOT NULL REFERENCES phone_oauth_clients(client_id) ON DELETE CASCADE,
 subject TEXT NOT NULL, audience TEXT NOT NULL, scope TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 expires_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ
);
CREATE TABLE IF NOT EXISTS phone_oauth_refresh_tokens (
 token_hash TEXT PRIMARY KEY, family_id TEXT NOT NULL REFERENCES phone_oauth_refresh_families(family_id) ON DELETE CASCADE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), expires_at TIMESTAMPTZ NOT NULL, used_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS phone_oauth_refresh_family_idx ON phone_oauth_refresh_tokens(family_id,expires_at);
CREATE TABLE IF NOT EXISTS phone_oauth_csrf_tokens (
 token_hash TEXT PRIMARY KEY, client_id TEXT NOT NULL REFERENCES phone_oauth_clients(client_id) ON DELETE CASCADE,
 request_hash TEXT NOT NULL, expires_at TIMESTAMPTZ NOT NULL
);
ALTER TABLE phone_oauth_csrf_tokens ADD COLUMN IF NOT EXISTS request_query TEXT NOT NULL DEFAULT '';
ALTER TABLE phone_oauth_csrf_tokens ADD COLUMN IF NOT EXISTS session_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE phone_oauth_csrf_tokens ADD COLUMN IF NOT EXISTS consumed_at TIMESTAMPTZ;
ALTER TABLE phone_oauth_csrf_tokens ADD COLUMN IF NOT EXISTS result_url TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS phone_oauth_csrf_expiry_idx ON phone_oauth_csrf_tokens(expires_at);
CREATE TABLE IF NOT EXISTS phone_oauth_sessions (
 session_hash TEXT PRIMARY KEY, subject TEXT NOT NULL, email TEXT NOT NULL DEFAULT '', created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 expires_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ
);
ALTER TABLE phone_oauth_sessions ADD COLUMN IF NOT EXISTS email TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS phone_oauth_sessions_expiry_idx ON phone_oauth_sessions(expires_at,revoked_at);
CREATE TABLE IF NOT EXISTS phone_oauth_login_csrf_tokens (
 token_hash TEXT PRIMARY KEY, return_to_hash TEXT NOT NULL, return_to TEXT NOT NULL, expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS phone_oauth_login_csrf_expiry_idx ON phone_oauth_login_csrf_tokens(expires_at);
`)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
DELETE FROM phone_oauth_login_csrf_tokens WHERE expires_at < now();
DELETE FROM phone_oauth_csrf_tokens WHERE expires_at < now();
DELETE FROM phone_oauth_codes WHERE expires_at < now() OR consumed_at < now()-interval '1 day';
DELETE FROM phone_oauth_sessions WHERE expires_at < now() OR revoked_at < now()-interval '30 days';
DELETE FROM phone_oauth_access_tokens WHERE expires_at < now() OR revoked_at < now()-interval '30 days';
DELETE FROM phone_oauth_refresh_families WHERE expires_at < now() OR revoked_at < now()-interval '30 days';
`)
	return err
}
func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func hashToken(v string) string { h := sha256.Sum256([]byte(v)); return hex.EncodeToString(h[:]) }

// authorizationRequestHash binds a one-time CSRF nonce to the exact OAuth request.
// The nonce is stored server-side, so approval does not depend on third-party cookies.
func authorizationRequestHash(v url.Values) string {
	fields := []string{"client_id", "redirect_uri", "response_type", "code_challenge", "code_challenge_method", "resource", "scope", "state"}
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		value := v.Get(field)
		if field == "scope" {
			if scopes, err := normalizeScopes(value); err == nil {
				value = strings.Join(scopes, " ")
			}
		}
		parts = append(parts, value)
	}
	return hashToken(strings.Join(parts, "\x00"))
}

func verifyS256(v, c string) bool {
	if len(v) < 43 || len(v) > 128 || len(c) != 43 {
		return false
	}
	h := sha256.Sum256([]byte(v))
	return subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(h[:])), []byte(c)) == 1
}
func validVerifier(v string) bool {
	if len(v) < 43 || len(v) > 128 {
		return false
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-._~", r)) {
			return false
		}
	}
	return true
}
func validRedirectURI(raw string) bool {
	if raw == "" || strings.ContainsAny(raw, "\r\n") {
		return false
	}
	u, e := url.Parse(raw)
	if e != nil || u.User != nil || u.Fragment != "" || u.Opaque != "" || u.Host == "" || strings.Contains(raw, "*") {
		return false
	}
	if u.Scheme == "https" {
		return u.Hostname() != ""
	}
	if u.Scheme != "http" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}
func sameStringSet(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	seen := map[string]bool{}
	for _, v := range got {
		if seen[v] {
			return false
		}
		seen[v] = true
	}
	for _, v := range want {
		if !seen[v] {
			return false
		}
	}
	return true
}
func normalizeScopes(raw string) ([]string, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range strings.Fields(raw) {
		if legacyScopes[v] {
			continue
		}
		if !supportedScopes[v] {
			return nil, fmt.Errorf("unsupported scope: %s", v)
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out, nil
}
func scopeNames() []string {
	a := []string{}
	for k := range supportedScopes {
		a = append(a, k)
	}
	sort.Strings(a)
	return a
}
func (s *Service) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/.well-known/oauth-protected-resource", s.resourceMetadata)
	m.HandleFunc("/.well-known/oauth-protected-resource/", s.resourceMetadata)
	m.HandleFunc("/.well-known/oauth-authorization-server", s.serverMetadata)
	m.HandleFunc("/oauth/login", s.login)
	m.HandleFunc("/oauth/logout", s.logout)
	m.HandleFunc("/oauth/register", s.register)
	m.HandleFunc("/oauth/authorize", s.authorize)
	m.HandleFunc("/oauth/token", s.token)
	m.HandleFunc("/oauth/revoke", s.revoke)
	return m
}
func (s *Service) resourceMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	writeJSON(w, 200, map[string]any{"resource": s.config.Resource, "authorization_servers": []string{s.config.Issuer}, "scopes_supported": scopeNames(), "bearer_methods_supported": []string{"header"}})
}
func (s *Service) serverMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	writeJSON(w, 200, map[string]any{"issuer": s.config.Issuer, "authorization_endpoint": s.config.Issuer + "/oauth/authorize", "token_endpoint": s.config.Issuer + "/oauth/token", "registration_endpoint": s.config.Issuer + "/oauth/register", "revocation_endpoint": s.config.Issuer + "/oauth/revoke", "response_types_supported": []string{"code"}, "grant_types_supported": []string{"authorization_code", "refresh_token"}, "token_endpoint_auth_methods_supported": []string{"none"}, "code_challenge_methods_supported": []string{"S256"}, "scopes_supported": scopeNames(), "authorization_response_iss_parameter_supported": true})
}
func (s *Service) register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	var b struct {
		ClientName              string   `json:"client_name"`
		RedirectURIs            []string `json:"redirect_uris"`
		GrantTypes              []string `json:"grant_types"`
		ResponseTypes           []string `json:"response_types"`
		TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
		Scope                   string   `json:"scope"`
	}
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&b); e != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_client_metadata"})
		return
	}
	if len(b.RedirectURIs) == 0 || len(b.RedirectURIs) > 10 {
		writeJSON(w, 400, map[string]string{"error": "invalid_redirect_uri"})
		return
	}
	if len(b.GrantTypes) > 0 && !sameStringSet(b.GrantTypes, []string{"authorization_code", "refresh_token"}) {
		writeJSON(w, 400, map[string]string{"error": "invalid_client_metadata"})
		return
	}
	if len(b.ResponseTypes) > 0 && !sameStringSet(b.ResponseTypes, []string{"code"}) {
		writeJSON(w, 400, map[string]string{"error": "invalid_client_metadata"})
		return
	}
	if b.TokenEndpointAuthMethod != "" && b.TokenEndpointAuthMethod != "none" {
		writeJSON(w, 400, map[string]string{"error": "invalid_client_metadata"})
		return
	}
	if b.Scope != "" {
		if _, err := normalizeScopes(b.Scope); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid_scope"})
			return
		}
	}
	seen := map[string]bool{}
	for _, u := range b.RedirectURIs {
		if !validRedirectURI(u) || seen[u] {
			writeJSON(w, 400, map[string]string{"error": "invalid_redirect_uri"})
			return
		}
		seen[u] = true
	}
	name := strings.TrimSpace(b.ClientName)
	if name == "" {
		name = "MCP client"
	}
	if len(name) > 120 {
		name = name[:120]
	}
	id, e := randomToken(24)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	redirects, _ := json.Marshal(b.RedirectURIs)
	if _, e = s.db.Exec(`INSERT INTO phone_oauth_clients(client_id,client_name,redirect_uris) VALUES($1,$2,$3)`, id, name, string(redirects)); e != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	writeJSON(w, 201, map[string]any{"client_id": id, "client_id_issued_at": time.Now().Unix(), "client_name": name, "redirect_uris": b.RedirectURIs, "token_endpoint_auth_method": "none", "grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"}, "scope": strings.Join(scopeNames(), " ")})
}

const sessionCookieName = "momken_phone_session"

func safeAuthorizeReturnTo(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.IsAbs() == false && u.Host == "" && u.User == nil && u.Fragment == "" && u.Path == "/oauth/authorize"
}

func (s *Service) sessionSubject(r *http.Request) (string, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	var subject string
	err = s.db.QueryRow(`SELECT subject FROM phone_oauth_sessions WHERE session_hash=$1 AND revoked_at IS NULL AND expires_at>now()`, hashToken(c.Value)).Scan(&subject)
	return subject, err == nil && subject != ""
}

// LookupBrowserSession validates a durable OAuth browser session for console SSO.
func (s *Service) LookupBrowserSession(token string) (string, string, time.Time, bool) {
	if s.db == nil || strings.TrimSpace(token) == "" {
		return "", "", time.Time{}, false
	}
	var subject, email string
	var expires time.Time
	err := s.db.QueryRow(`SELECT subject,email,expires_at FROM phone_oauth_sessions WHERE session_hash=$1 AND revoked_at IS NULL AND expires_at>now()`, hashToken(token)).Scan(&subject, &email, &expires)
	return subject, email, expires, err == nil && subject != "" && time.Now().Before(expires)
}

// CreateBrowserSession issues the OAuth approval session for a verified Momken Identity subject.
// The raw cookie value is returned only to the trusted pairing callback and is never persisted.
func (s *Service) CreateBrowserSession(subject, email string, identityExpiry time.Time) (string, time.Time, error) {
	if s.db == nil || strings.TrimSpace(subject) == "" {
		return "", time.Time{}, errors.New("valid Momken Identity subject and OAuth database are required")
	}
	expires := time.Now().Add(8 * time.Hour)
	if !identityExpiry.IsZero() && identityExpiry.Before(expires) {
		expires = identityExpiry
	}
	if !expires.After(time.Now()) {
		return "", time.Time{}, errors.New("Momken Identity session is expired")
	}
	token, err := randomToken(32)
	if err != nil {
		return "", time.Time{}, err
	}
	_, err = s.db.Exec(`INSERT INTO phone_oauth_sessions(session_hash,subject,email,expires_at) VALUES($1,$2,$3,$4)`, hashToken(token), subject, strings.TrimSpace(email), expires)
	if err != nil {
		return "", time.Time{}, err
	}
	return token, expires, nil
}

func (s *Service) IdentityLoginFailure(returnTo, errorCode string) (string, bool) {
	if !safeAuthorizeReturnTo(returnTo) || s.db == nil {
		return "", false
	}
	u, err := url.Parse(returnTo)
	if err != nil {
		return "", false
	}
	v := u.Query()
	clientID, redirect := v.Get("client_id"), v.Get("redirect_uri")
	if clientID == "" || !validRedirectURI(redirect) || v.Get("response_type") != "code" || v.Get("code_challenge_method") != "S256" || len(v.Get("code_challenge")) != 43 || v.Get("resource") != s.config.Resource || v.Get("state") == "" {
		return "", false
	}
	scopes, scopeErr := normalizeScopes(v.Get("scope"))
	if scopeErr != nil || len(scopes) == 0 {
		return "", false
	}
	var raw []byte
	if err := s.db.QueryRow(`SELECT redirect_uris FROM phone_oauth_clients WHERE client_id=$1`, clientID).Scan(&raw); err != nil {
		return "", false
	}
	var redirects []string
	if json.Unmarshal(raw, &redirects) != nil || !contains(redirects, redirect) {
		return "", false
	}
	callback, err := url.Parse(redirect)
	if err != nil {
		return "", false
	}
	q := callback.Query()
	q.Set("error", errorCode)
	q.Set("error_description", "Momken Identity sign-in was not completed")
	q.Set("state", v.Get("state"))
	q.Set("iss", s.config.Issuer)
	callback.RawQuery = q.Encode()
	return callback.String(), true
}

func (s *Service) RevokeBrowserSession(token string) error {
	if token == "" || s.db == nil {
		return nil
	}
	_, err := s.db.Exec(`UPDATE phone_oauth_sessions SET revoked_at=now() WHERE session_hash=$1 AND revoked_at IS NULL`, hashToken(token))
	return err
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodGet {
		returnTo := r.URL.Query().Get("return_to")
		if !safeAuthorizeReturnTo(returnTo) {
			http.Error(w, "invalid login return target", 400)
			return
		}
		target := "/console/login?return_to=" + url.QueryEscape(returnTo)
		http.Redirect(w, r, target, http.StatusSeeOther)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
		_, _ = s.db.Exec(`UPDATE phone_oauth_sessions SET revoked_at=now() WHERE session_hash=$1 AND revoked_at IS NULL`, hashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: "", Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(1, 0)})
	http.Redirect(w, r, s.config.Issuer+"/", http.StatusSeeOther)
}

func authorizationRequestValues(v url.Values) url.Values {
	keys := []string{"response_type", "client_id", "redirect_uri", "code_challenge", "code_challenge_method", "resource", "scope", "state"}
	out := url.Values{}
	for _, key := range keys {
		if values, ok := v[key]; ok && len(values) > 0 {
			out.Set(key, values[0])
		}
	}
	return out
}

func authorizationReturnTo(v url.Values) string {
	keys := []string{"response_type", "client_id", "redirect_uri", "code_challenge", "code_challenge_method", "resource", "scope", "state"}
	q := url.Values{}
	for _, k := range keys {
		if value := v.Get(k); value != "" {
			q.Set(k, value)
		}
	}
	return "/oauth/authorize?" + q.Encode()
}

func (s *Service) authorize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	if r.Method == http.MethodGet {
		s.renderAuthorize(w, r, "")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	if e := r.ParseForm(); e != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	csrf := strings.TrimSpace(r.Form.Get("csrf"))
	if csrf == "" || len(csrf) > 128 {
		http.Error(w, "invalid or expired approval token; restart the connection", http.StatusForbidden)
		return
	}

	// Serialize approval attempts on the nonce row. Embedded OAuth browsers can
	// retry a form POST after the first request has already succeeded. Retain the
	// original callback briefly and replay the same redirect instead of treating
	// the browser retry as a second authorization or showing a misleading error.
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "could not process approval", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()
	var clientID, requestQuery, subject, resultURL string
	var csrfExpires, sessionExpires time.Time
	var consumedAt sql.NullTime
	var sessionRevoked sql.NullTime
	err = tx.QueryRowContext(r.Context(), `SELECT c.client_id,c.request_query,c.expires_at,c.consumed_at,c.result_url,s.subject,s.expires_at,s.revoked_at FROM phone_oauth_csrf_tokens AS c JOIN phone_oauth_sessions AS s ON s.session_hash=c.session_hash WHERE c.token_hash=$1 FOR UPDATE OF c`, hashToken(csrf)).Scan(&clientID, &requestQuery, &csrfExpires, &consumedAt, &resultURL, &subject, &sessionExpires, &sessionRevoked)
	if err != nil || !csrfExpires.After(time.Now()) || !sessionExpires.After(time.Now()) || sessionRevoked.Valid {
		http.Error(w, "approval token expired or session is no longer valid; restart the connection", http.StatusForbidden)
		return
	}
	if consumedAt.Valid {
		if resultURL == "" {
			http.Error(w, "approval token expired or already used; restart the connection", http.StatusForbidden)
			return
		}
		if err = tx.Commit(); err != nil {
			http.Error(w, "could not complete approval", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, resultURL, http.StatusSeeOther)
		return
	}

	authorizationValues, parseErr := url.ParseQuery(requestQuery)
	if parseErr != nil {
		http.Error(w, "invalid authorization transaction", 400)
		return
	}
	decision := r.Form.Get("decision")
	authorizationValues.Set("decision", decision)
	redirect := authorizationValues.Get("redirect_uri")
	var raw []byte
	if e := tx.QueryRowContext(r.Context(), `SELECT redirect_uris FROM phone_oauth_clients WHERE client_id=$1`, clientID).Scan(&raw); e != nil {
		http.Error(w, "invalid client", 400)
		return
	}
	var redirects []string
	if json.Unmarshal(raw, &redirects) != nil || !contains(redirects, redirect) {
		http.Error(w, "invalid redirect_uri", 400)
		return
	}
	challenge, resource := authorizationValues.Get("code_challenge"), authorizationValues.Get("resource")
	if authorizationValues.Get("response_type") != "code" || authorizationValues.Get("code_challenge_method") != "S256" || len(challenge) != 43 || resource != s.config.Resource {
		http.Error(w, "invalid authorization request", 400)
		return
	}
	scopes, e := normalizeScopes(authorizationValues.Get("scope"))
	if e != nil || len(scopes) == 0 {
		http.Error(w, "invalid scope", 400)
		return
	}
	if subject == "" {
		http.Error(w, "approval session is no longer valid; restart the connection", http.StatusUnauthorized)
		return
	}

	var callbackURL string
	if decision == "deny" {
		target, _ := url.Parse(redirect)
		q := target.Query()
		q.Set("error", "access_denied")
		q.Set("error_description", "The resource owner denied the request")
		if state := authorizationValues.Get("state"); state != "" {
			q.Set("state", state)
		}
		q.Set("iss", s.config.Issuer)
		target.RawQuery = q.Encode()
		callbackURL = target.String()
	} else {
		if decision != "" && decision != "approve" {
			http.Error(w, "invalid decision", 400)
			return
		}
		code, e := randomToken(32)
		if e != nil {
			http.Error(w, "could not issue authorization code", 500)
			return
		}
		if _, e = tx.ExecContext(r.Context(), `INSERT INTO phone_oauth_codes(code_hash,client_id,redirect_uri,code_challenge,scope,audience,subject,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,now()+interval '90 seconds')`, hashToken(code), clientID, redirect, challenge, strings.Join(scopes, " "), resource, subject); e != nil {
			http.Error(w, "could not issue authorization code", 500)
			return
		}
		target, _ := url.Parse(redirect)
		q := target.Query()
		q.Set("code", code)
		if state := authorizationValues.Get("state"); state != "" {
			q.Set("state", state)
		}
		q.Set("iss", s.config.Issuer)
		target.RawQuery = q.Encode()
		callbackURL = target.String()
	}
	if _, err = tx.ExecContext(r.Context(), `UPDATE phone_oauth_csrf_tokens SET consumed_at=now(),result_url=$2 WHERE token_hash=$1 AND consumed_at IS NULL`, hashToken(csrf), callbackURL); err != nil {
		http.Error(w, "could not complete approval", http.StatusInternalServerError)
		return
	}
	if err = tx.Commit(); err != nil {
		http.Error(w, "could not complete approval", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, callbackURL, http.StatusSeeOther)
}
func (s *Service) renderAuthorize(w http.ResponseWriter, r *http.Request, message string) {
	v := r.URL.Query()
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		v = r.Form
	}
	id, redirect := v.Get("client_id"), v.Get("redirect_uri")
	var name string
	var raw []byte
	if e := s.db.QueryRow(`SELECT client_name,redirect_uris FROM phone_oauth_clients WHERE client_id=$1`, id).Scan(&name, &raw); e != nil {
		http.Error(w, "unknown OAuth client", 400)
		return
	}
	var redirects []string
	if json.Unmarshal(raw, &redirects) != nil || !contains(redirects, redirect) || v.Get("response_type") != "code" || v.Get("code_challenge_method") != "S256" || len(v.Get("code_challenge")) != 43 || v.Get("resource") != s.config.Resource {
		http.Error(w, "invalid authorization request", 400)
		return
	}
	scopes, e := normalizeScopes(v.Get("scope"))
	if e != nil || len(scopes) == 0 {
		http.Error(w, "invalid scope", 400)
		return
	}
	_, authenticated := s.sessionSubject(r)
	if !authenticated {
		http.Redirect(w, r, "/oauth/login?return_to="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
		return
	}
	csrf, e := randomToken(24)
	if e != nil {
		http.Error(w, "server error", 500)
		return
	}
	requestQuery := authorizationRequestValues(v).Encode()
	sessionCookie, cookieErr := r.Cookie(sessionCookieName)
	if cookieErr != nil || sessionCookie.Value == "" {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	if _, e = s.db.Exec(`INSERT INTO phone_oauth_csrf_tokens(token_hash,client_id,request_hash,request_query,session_hash,expires_at) VALUES($1,$2,$3,$4,$5,now()+interval '10 minutes')`, hashToken(csrf), id, authorizationRequestHash(v), requestQuery, hashToken(sessionCookie.Value)); e != nil {
		http.Error(w, "server error", 500)
		return
	}
	hidden := func(k, val string) string {
		return `<input type="hidden" name="` + k + `" value="` + html.EscapeString(val) + `">`
	}
	var list strings.Builder
	for _, scope := range scopes {
		fmt.Fprintf(&list, "<li>%s</li>", html.EscapeString(scope))
	}
	errHTML := ""
	if message != "" {
		errHTML = `<p style="color:#b42318">` + html.EscapeString(message) + `</p>`
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
	copy := authorizationPageCopy(r.Header.Get("Accept-Language"))
	w.Header().Set("Content-Language", copy.lang)
	_, _ = fmt.Fprintf(w, `<!doctype html><html lang="%s" dir="%s"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s · Momken</title><body style="font:16px system-ui;background:#f4f6fa;display:grid;min-height:100vh;place-items:center;color:#172033"><main style="background:white;padding:28px;border-radius:20px;width:min(440px,calc(100%% - 40px))"><h2>%s %s</h2><p>%s</p><ul>%s</ul>%s<form method="post" action="/oauth/authorize">%s<button name="decision" value="approve" style="width:100%%;padding:14px;margin-top:20px;background:#4f46e5;color:white;border:0;border-radius:10px;font-weight:700">%s</button> <button name="decision" value="deny" style="width:100%%;padding:12px;margin-top:8px;background:#fff;color:#344054;border:1px solid #d0d5dd;border-radius:10px">%s</button></form><p>%s</p><form method="post" action="/console/logout"><button style="background:none;border:0;color:#475467;text-decoration:underline;padding:8px">%s</button></form></main></body></html>`,
		copy.lang, copy.direction, html.EscapeString(copy.heading+" · Momken"), copy.heading, html.EscapeString(name), html.EscapeString(copy.description), list.String(), errHTML, hidden("csrf", csrf), html.EscapeString(copy.approve), html.EscapeString(copy.deny), html.EscapeString(copy.revoke), html.EscapeString(copy.signOut))
}
func (s *Service) token(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	if err := r.ParseForm(); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	grantType := r.Form.Get("grant_type")
	id, resource := r.Form.Get("client_id"), r.Form.Get("resource")
	if id == "" || resource != s.config.Resource {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	switch grantType {
	case "authorization_code":
		s.exchangeAuthorizationCode(w, r, id, resource)
	case "refresh_token":
		s.rotateRefreshToken(w, r, id, resource)
	default:
		writeJSON(w, 400, map[string]string{"error": "unsupported_grant_type"})
	}
}

func (s *Service) exchangeAuthorizationCode(w http.ResponseWriter, r *http.Request, id, resource string) {
	code, redirect, verifier := r.Form.Get("code"), r.Form.Get("redirect_uri"), r.Form.Get("code_verifier")
	if code == "" || !validRedirectURI(redirect) || !validVerifier(verifier) {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	access, err := randomToken(48)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	refresh, err := randomToken(48)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	family, err := randomToken(24)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	defer tx.Rollback()
	var challenge, scope, audience, subject string
	var expires time.Time
	err = tx.QueryRow(`SELECT code_challenge,scope,audience,subject,expires_at FROM phone_oauth_codes WHERE code_hash=$1 AND client_id=$2 AND redirect_uri=$3 AND consumed_at IS NULL FOR UPDATE`, hashToken(code), id, redirect).Scan(&challenge, &scope, &audience, &subject, &expires)
	if err != nil || audience != resource || !time.Now().Before(expires) || !verifyS256(verifier, challenge) {
		writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	result, err := tx.Exec(`UPDATE phone_oauth_codes SET consumed_at=now() WHERE code_hash=$1 AND consumed_at IS NULL`, hashToken(code))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	if _, err = tx.Exec(`INSERT INTO phone_oauth_refresh_families(family_id,client_id,subject,audience,scope,expires_at) VALUES($1,$2,$3,$4,$5,now()+interval '30 days')`, family, id, subject, audience, scope); err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	if _, err = tx.Exec(`INSERT INTO phone_oauth_access_tokens(token_hash,client_id,subject,audience,scope,expires_at,family_id) VALUES($1,$2,$3,$4,$5,now()+interval '10 minutes',$6)`, hashToken(access), id, subject, audience, scope, family); err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	if _, err = tx.Exec(`INSERT INTO phone_oauth_refresh_tokens(token_hash,family_id,expires_at) VALUES($1,$2,now()+interval '30 days')`, hashToken(refresh), family); err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	if err = tx.Commit(); err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	writeJSON(w, 200, map[string]any{"access_token": access, "token_type": "Bearer", "expires_in": 600, "refresh_token": refresh, "scope": scope, "resource": resource})
}

func (s *Service) rotateRefreshToken(w http.ResponseWriter, r *http.Request, clientID, resource string) {
	raw := r.Form.Get("refresh_token")
	if raw == "" {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	access, err := randomToken(48)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	refresh, err := randomToken(48)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	defer tx.Rollback()
	var family, subject, scope, audience string
	var expires time.Time
	var used sql.NullTime
	err = tx.QueryRow(`SELECT f.family_id,f.subject,f.scope,f.audience,f.expires_at,t.used_at FROM phone_oauth_refresh_tokens t JOIN phone_oauth_refresh_families f ON f.family_id=t.family_id WHERE t.token_hash=$1 AND f.client_id=$2 AND f.audience=$3 FOR UPDATE OF t,f`, hashToken(raw), clientID, resource).Scan(&family, &subject, &scope, &audience, &expires, &used)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	if used.Valid {
		_, _ = tx.Exec(`UPDATE phone_oauth_refresh_families SET revoked_at=now() WHERE family_id=$1 AND revoked_at IS NULL`, family)
		if err = tx.Commit(); err != nil {
			writeJSON(w, 500, map[string]string{"error": "server_error"})
			return
		}
		writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	if audience != resource || !time.Now().Before(expires) {
		writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	if _, err = tx.Exec(`UPDATE phone_oauth_refresh_tokens SET used_at=now() WHERE token_hash=$1 AND used_at IS NULL`, hashToken(raw)); err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	if _, err = tx.Exec(`INSERT INTO phone_oauth_access_tokens(token_hash,client_id,subject,audience,scope,expires_at,family_id) VALUES($1,$2,$3,$4,$5,now()+interval '10 minutes',$6)`, hashToken(access), clientID, subject, audience, scope, family); err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	if _, err = tx.Exec(`INSERT INTO phone_oauth_refresh_tokens(token_hash,family_id,expires_at) VALUES($1,$2,$3)`, hashToken(refresh), family, expires); err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	if err = tx.Commit(); err != nil {
		writeJSON(w, 500, map[string]string{"error": "server_error"})
		return
	}
	writeJSON(w, 200, map[string]any{"access_token": access, "token_type": "Bearer", "expires_in": 600, "refresh_token": refresh, "scope": scope, "resource": resource})
}

func (s *Service) ValidateAccessToken(token, audience string) ([]string, bool) {
	if s.db == nil || token == "" {
		return nil, false
	}
	var scope string
	var expires time.Time
	e := s.db.QueryRow(`SELECT a.scope,a.expires_at FROM phone_oauth_access_tokens a LEFT JOIN phone_oauth_refresh_families f ON f.family_id=a.family_id WHERE a.token_hash=$1 AND a.audience=$2 AND a.revoked_at IS NULL AND (a.family_id IS NULL OR (f.revoked_at IS NULL AND f.expires_at>now()))`, hashToken(token), audience).Scan(&scope, &expires)
	if e != nil || !time.Now().Before(expires) {
		return nil, false
	}
	scopes, e := normalizeScopes(scope)
	return scopes, e == nil
}
func (s *Service) revoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	_ = r.ParseForm()
	if token := r.Form.Get("token"); token != "" {
		digest := hashToken(token)
		_, _ = s.db.Exec(`UPDATE phone_oauth_access_tokens SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`, digest)
		_, _ = s.db.Exec(`UPDATE phone_oauth_refresh_families f SET revoked_at=now() WHERE f.family_id IN (SELECT family_id FROM phone_oauth_refresh_tokens WHERE token_hash=$1 UNION SELECT family_id FROM phone_oauth_access_tokens WHERE token_hash=$1 AND family_id IS NOT NULL) AND f.revoked_at IS NULL`, digest)
	}
	w.WriteHeader(200)
}
func (s *Service) loginAllowed(ip string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	kept := s.failed[ip][:0]
	for _, t := range s.failed[ip] {
		if now.Sub(t) < 5*time.Minute {
			kept = append(kept, t)
		}
	}
	s.failed[ip] = kept
	return len(kept) < 5
}
func (s *Service) recordFailed(ip string) {
	s.mu.Lock()
	s.failed[ip] = append(s.failed[ip], time.Now())
	s.mu.Unlock()
}
func (s *Service) clearFailed(ip string) { s.mu.Lock(); delete(s.failed, ip); s.mu.Unlock() }
func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	h, _, e := net.SplitHostPort(r.RemoteAddr)
	if e == nil {
		return h
	}
	return r.RemoteAddr
}
func contains(a []string, v string) bool {
	for _, x := range a {
		if x == v {
			return true
		}
	}
	return false
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

var _ AccessTokenValidator = (*Service)(nil)
