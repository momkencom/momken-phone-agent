package pairing

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
	"momken-phone-agent/server/internal/identity"
	"momken-phone-agent/server/internal/relay"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPairingVerificationURIUsesConfiguredEnvironment(t *testing.T) {
	svc := New(nil, nil, AuthConfig{BaseURL: "https://phone.momken.com"})
	got := svc.verificationURI("ABCD-EFGH")
	want := "https://phone.momken.com/device/authorize?user_code=ABCD-EFGH"
	if got != want {
		t.Fatalf("verification URI = %q, want %q", got, want)
	}
}

func TestPKCEVerifierMustMatchS256Challenge(t *testing.T) {
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	challenge := "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	if !VerifyPKCE(verifier, challenge) {
		t.Fatal("valid S256 verifier should match challenge")
	}
	if VerifyPKCE(verifier+"x", challenge) {
		t.Fatal("modified verifier must not match challenge")
	}
}

func TestPKCERejectsMalformedValues(t *testing.T) {
	for _, pair := range [][2]string{{"", "challenge"}, {"short", "challenge"}, {"valid-verifier-value-123456789012345678901234567890", ""}} {
		if VerifyPKCE(pair[0], pair[1]) {
			t.Fatalf("expected malformed PKCE values to be rejected: %#v", pair)
		}
	}
}

func TestPairingLifecycleWithPostgres(t *testing.T) {
	// Set MOMKEN_TEST_DATABASE_URL to a dedicated local PostgreSQL test database.
	dsn := os.Getenv("MOMKEN_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MOMKEN_TEST_DATABASE_URL is not configured")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	r := relay.New("legacy-test-token")
	hash, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(db, r, AuthConfig{Email: "owner@example.com", PasswordHash: string(hash)})
	if err := svc.Migrate(); err != nil {
		t.Fatal(err)
	}
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	challenge := "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	startBody, _ := json.Marshal(map[string]string{"device_id": "pairing-test-" + time.Now().Format("150405.000000000"), "device_name": "Test Android", "code_challenge": challenge, "code_challenge_method": "S256"})
	startReq := httptest.NewRequest(http.MethodPost, "/device/pair/start", bytes.NewReader(startBody))
	startRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(startRec, startReq)
	if startRec.Code != 200 {
		t.Fatalf("start status %d: %s", startRec.Code, startRec.Body.String())
	}
	var started struct {
		DeviceCode string `json:"device_code"`
		UserCode   string `json:"user_code"`
	}
	if err := json.Unmarshal(startRec.Body.Bytes(), &started); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(`DELETE FROM phone_device_pair_requests WHERE user_code=$1`, started.UserCode)
	pendingBody, _ := json.Marshal(map[string]string{"device_code": started.DeviceCode, "code_verifier": verifier})
	pendingReq := httptest.NewRequest(http.MethodPost, "/device/pair/token", bytes.NewReader(pendingBody))
	pendingRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(pendingRec, pendingReq)
	if pendingRec.Code != 428 {
		t.Fatalf("expected pending status 428, got %d", pendingRec.Code)
	}
	loginForm := url.Values{"email": {"owner@example.com"}, "password": {"test-password"}, "user_code": {started.UserCode}}
	loginReq := httptest.NewRequest(http.MethodPost, "/device/login", strings.NewReader(loginForm.Encode()))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loginRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusSeeOther || len(loginRec.Result().Cookies()) == 0 {
		t.Fatalf("login failed: %d %s", loginRec.Code, loginRec.Body.String())
	}
	cookie := loginRec.Result().Cookies()[0]
	csrf := svc.sessions[cookie.Value].csrf
	authorizeReq := httptest.NewRequest(http.MethodGet, "/device/authorize?user_code="+started.UserCode, nil)
	authorizeReq.AddCookie(cookie)
	authorizeRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(authorizeRec, authorizeReq)
	if authorizeRec.Code != 200 {
		t.Fatalf("authorize page failed: %d %s", authorizeRec.Code, authorizeRec.Body.String())
	}
	var nonce string
	if err := db.QueryRow(`SELECT approval_nonce FROM phone_device_pair_requests WHERE user_code=$1`, started.UserCode).Scan(&nonce); err != nil {
		t.Fatal(err)
	}
	form := url.Values{"user_code": {started.UserCode}, "approval_nonce": {nonce}, "csrf": {csrf}}
	approveReq := httptest.NewRequest(http.MethodPost, "/device/approve", strings.NewReader(form.Encode()))
	approveReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	approveReq.Header.Set("Origin", "https://dev.phone.momken.com/device/approve")
	approveReq.AddCookie(cookie)
	approveRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(approveRec, approveReq)
	if approveRec.Code != 200 {
		t.Fatalf("approve status %d: %s", approveRec.Code, approveRec.Body.String())
	}
	tokenReq := httptest.NewRequest(http.MethodPost, "/device/pair/token", bytes.NewReader(pendingBody))
	tokenRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(tokenRec, tokenReq)
	if tokenRec.Code != 200 {
		t.Fatalf("exchange status %d: %s", tokenRec.Code, tokenRec.Body.String())
	}
	var issued struct {
		DeviceToken string `json:"device_token"`
		DeviceID    string `json:"device_id"`
	}
	if err := json.Unmarshal(tokenRec.Body.Bytes(), &issued); err != nil {
		t.Fatal(err)
	}
	if len(issued.DeviceToken) < 32 {
		t.Fatal("issued token is too short")
	}
	defer db.Exec(`DELETE FROM phone_device_credentials WHERE device_id=$1`, issued.DeviceID)
	statusReq := httptest.NewRequest(http.MethodGet, "/agent/status", nil)
	statusReq.Header.Set("Authorization", "Bearer "+issued.DeviceToken)
	statusRec := httptest.NewRecorder()
	r.Handler().ServeHTTP(statusRec, statusReq)
	if statusRec.Code != 200 {
		t.Fatalf("issued token was not accepted by relay: %d", statusRec.Code)
	}
	restartedRelay := relay.New("legacy-test-token")
	restartedService := New(db, restartedRelay)
	if err := restartedService.LoadActiveTokens(); err != nil {
		t.Fatal(err)
	}
	restartedReq := httptest.NewRequest(http.MethodGet, "/agent/status", nil)
	restartedReq.Header.Set("Authorization", "Bearer "+issued.DeviceToken)
	restartedRec := httptest.NewRecorder()
	restartedRelay.Handler().ServeHTTP(restartedRec, restartedReq)
	if restartedRec.Code != 200 {
		t.Fatalf("persisted device token was not loaded after backend restart: %d", restartedRec.Code)
	}
	secondReq := httptest.NewRequest(http.MethodPost, "/device/pair/token", bytes.NewReader(pendingBody))
	secondRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(secondRec, secondReq)
	if secondRec.Code != 410 {
		t.Fatalf("expected one-time code to be consumed, got %d", secondRec.Code)
	}
	revokeReq := httptest.NewRequest(http.MethodDelete, "/device/pair/revoke", nil)
	revokeReq.Header.Set("Authorization", "Bearer "+issued.DeviceToken)
	revokeRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(revokeRec, revokeReq)
	if revokeRec.Code != 204 {
		t.Fatalf("revoke status %d: %s", revokeRec.Code, revokeRec.Body.String())
	}
	statusReq = httptest.NewRequest(http.MethodGet, "/agent/status", nil)
	statusReq.Header.Set("Authorization", "Bearer "+issued.DeviceToken)
	statusRec = httptest.NewRecorder()
	r.Handler().ServeHTTP(statusRec, statusReq)
	if statusRec.Code != 401 {
		t.Fatalf("revoked token must be rejected, got %d", statusRec.Code)
	}
}

func TestLoginRejectsWrongPasswordWithoutCreatingSession(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	svc := New(nil, nil, AuthConfig{Email: "owner@example.com", PasswordHash: string(hash)})
	form := url.Values{"email": {"owner@example.com"}, "password": {"wrong-password"}, "user_code": {"ABCD-EFGH"}}
	req := httptest.NewRequest(http.MethodPost, "/device/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected login form with error, got %d", rec.Code)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatal("wrong password must not create a session cookie")
	}
	if len(svc.sessions) != 0 {
		t.Fatal("wrong password must not create a server session")
	}
	if !strings.Contains(rec.Body.String(), `name="user_code" value="ABCD-EFGH"`) {
		t.Fatal("failed sign-in must preserve the device pairing code for retry")
	}
}

func TestDeviceAuthorizationRequiresAccountSession(t *testing.T) {
	svc := New(nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/device/authorize?user_code=ABCD-EFGH", nil)
	rec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/device/login?user_code=ABCD-EFGH" {
		t.Fatalf("expected sign-in redirect, got %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestAllowedApprovalOriginAcceptsProductionHostOnlyForProductionBase(t *testing.T) {
	if !isAllowedApprovalOriginForBase("https://phone.momken.com/device/approve", "https://phone.momken.com") {
		t.Fatal("production same-origin HTTPS must be accepted")
	}
	if isAllowedApprovalOriginForBase("https://dev.phone.momken.com", "https://phone.momken.com") {
		t.Fatal("development origin must not be accepted by production service")
	}
}

func TestAllowedApprovalOriginAcceptsSameOriginWithEndpointPath(t *testing.T) {
	if !isAllowedApprovalOriginForBase("https://dev.phone.momken.com", "https://dev.phone.momken.com") {
		t.Fatal("same-site HTTPS approval URL must be accepted when Origin contains the endpoint path")
	}
}

func TestAllowedApprovalOriginAcceptsOpaqueAndroidWebViewOrigin(t *testing.T) {
	if !isAllowedApprovalOrigin("null") {
		t.Fatal("opaque Origin from Android WebView must be accepted behind session and CSRF validation")
	}
}

func TestAllowedApprovalOriginRejectsForeignAndInsecureOrigins(t *testing.T) {
	for _, origin := range []string{"https://evil.example/device/approve", "http://dev.phone.momken.com/device/approve", "https://dev.phone.momken.com.evil.example", "javascript://dev.phone.momken.com"} {
		if isAllowedApprovalOrigin(origin) {
			t.Fatalf("must reject untrusted origin %q", origin)
		}
	}
}

type fakeIdentityProvider struct {
	lastNonce string
	claims    identity.Claims
}

func (f *fakeIdentityProvider) Issuer() string { return "https://account.example.test" }

func (f *fakeIdentityProvider) AuthorizationURL(state, nonce, challenge string) (string, error) {
	f.lastNonce = nonce
	return "https://account.example.test/authorize?state=" + url.QueryEscape(state) + "&nonce=" + url.QueryEscape(nonce) + "&code_challenge=" + url.QueryEscape(challenge), nil
}
func (f *fakeIdentityProvider) Exchange(_ context.Context, code, verifier, nonce string) (identity.Claims, error) {
	if code == "" || len(verifier) < 43 || nonce != f.lastNonce {
		return identity.Claims{}, fmt.Errorf("invalid test exchange")
	}
	return f.claims, nil
}

func TestDeviceLoginRedirectsToMomkenIdentityAndCreatesVerifiedSession(t *testing.T) {
	provider := &fakeIdentityProvider{claims: identity.Claims{Subject: "identity-user-1", Email: "owner@example.test", EmailVerified: true, ExpiresAt: time.Now().Add(time.Hour)}}
	svc := New(nil, nil, AuthConfig{BaseURL: "https://dev.phone.momken.com", Identity: provider})
	login := httptest.NewRequest(http.MethodGet, "/device/login?user_code=ABCD-EFGH", nil)
	loginRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(loginRec, login)
	if loginRec.Code != http.StatusSeeOther {
		t.Fatalf("expected identity redirect, got %d", loginRec.Code)
	}
	u, err := url.Parse(loginRec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "account.example.test" || u.Query().Get("state") == "" || u.Query().Get("nonce") == "" || len(u.Query().Get("code_challenge")) != 43 {
		t.Fatalf("identity authorization URL missing security params: %s", u)
	}
	callback := httptest.NewRequest(http.MethodGet, "/identity/callback?code=one-time-code&iss=https%3A%2F%2Faccount.example.test&state="+url.QueryEscape(u.Query().Get("state")), nil)
	callbackRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(callbackRec, callback)
	if callbackRec.Code != http.StatusSeeOther || callbackRec.Header().Get("Location") != "/device/authorize?user_code=ABCD-EFGH" {
		t.Fatalf("callback did not return to device approval: %d %q", callbackRec.Code, callbackRec.Header().Get("Location"))
	}
	cookies := callbackRec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "momken_device_session" || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatalf("expected secure account session cookie, got %#v", cookies)
	}
	request := httptest.NewRequest(http.MethodGet, "/device/authorize", nil)
	request.AddCookie(cookies[0])
	if _, _, ok := svc.currentSession(request); !ok {
		t.Fatal("verified identity callback did not create a session")
	}
}

func TestIdentityCallbackRejectsUnknownOrReplayedState(t *testing.T) {
	provider := &fakeIdentityProvider{claims: identity.Claims{Subject: "user", Email: "owner@example.test", EmailVerified: true, ExpiresAt: time.Now().Add(time.Hour)}}
	svc := New(nil, nil, AuthConfig{Identity: provider})
	for _, path := range []string{"/identity/callback?code=x&state=unknown", "/identity/callback?code=x&state="} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		svc.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected unknown state rejection, got %d", rec.Code)
		}
	}
}
