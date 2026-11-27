package oauth

import (
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
	"momken-phone-agent/server/internal/mcp"
)

func TestOAuthAuthorizationCodeLifecycle(t *testing.T) {
	dsn := os.Getenv("MOMKEN_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MOMKEN_TEST_DATABASE_URL is not configured")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("oauth-integration-test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	issuer := "https://oauth-test.invalid"
	resource := issuer + "/mcp"
	service := New(db, Config{Issuer: issuer, Resource: resource, Email: "owner@example.invalid", PasswordHash: string(hash)})
	if err = service.Migrate(); err != nil {
		t.Fatal(err)
	}
	handler := service.Handler()
	redirect := "http://127.0.0.1:43219/callback"
	regBody := `{"client_name":"OAuth lifecycle test","redirect_uris":["http://127.0.0.1:43219/callback"]}`
	reg := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(regBody))
	reg.Header.Set("Content-Type", "application/json")
	regRec := httptest.NewRecorder()
	handler.ServeHTTP(regRec, reg)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("registration status=%d body=%s", regRec.Code, regRec.Body.String())
	}
	var client struct {
		ClientID string `json:"client_id"`
	}
	if err = json.Unmarshal(regRec.Body.Bytes(), &client); err != nil || client.ClientID == "" {
		t.Fatalf("bad client registration: %v %s", err, regRec.Body.String())
	}
	if !strings.Contains(regRec.Body.String(), `"refresh_token"`) {
		t.Fatalf("DCR response must advertise refresh_token: %s", regRec.Body.String())
	}
	defer db.Exec(`DELETE FROM phone_oauth_clients WHERE client_id=$1`, client.ClientID)
	deniedQuery := url.Values{"response_type": {"code"}, "client_id": {client.ClientID}, "redirect_uri": {redirect}, "code_challenge": {strings.Repeat("a", 43)}, "code_challenge_method": {"S256"}, "resource": {resource}, "scope": {"phone:read"}, "state": {"denied-state"}}
	deniedURL, denied := service.IdentityLoginFailure("/oauth/authorize?"+deniedQuery.Encode(), "access_denied")
	if !denied {
		t.Fatal("Momken Identity denial should return a validated OAuth error callback")
	}
	deniedCallback, parseErr := url.Parse(deniedURL)
	if parseErr != nil || deniedCallback.Query().Get("error") != "access_denied" || deniedCallback.Query().Get("state") != "denied-state" || deniedCallback.Query().Get("iss") != issuer {
		t.Fatalf("invalid issuer-bound OAuth denial: %q %v", deniedURL, parseErr)
	}
	sessionValue := "lifecycle-test-session"
	if _, err = db.Exec(`INSERT INTO phone_oauth_sessions(session_hash,subject,expires_at) VALUES($1,$2,now()+interval '1 hour') ON CONFLICT(session_hash) DO UPDATE SET revoked_at=NULL,expires_at=now()+interval '1 hour'`, hashToken(sessionValue), "oidc-subject-owner-001"); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(`DELETE FROM phone_oauth_sessions WHERE session_hash=$1`, hashToken(sessionValue))

	verifier := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFG"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	query := url.Values{"response_type": {"code"}, "client_id": {client.ClientID}, "redirect_uri": {redirect}, "code_challenge": {challenge}, "code_challenge_method": {"S256"}, "resource": {resource}, "scope": {"phone:read apps:read apps:control apps:install screen:read screen:capture ui:inspect ui:control browser:control"}, "state": {"state-123"}}
	get := httptest.NewRequest(http.MethodGet, "/oauth/authorize?"+query.Encode(), nil)
	get.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sessionValue})
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, get)
	if getRec.Code != http.StatusOK {
		t.Fatalf("authorization page status=%d body=%s", getRec.Code, getRec.Body.String())
	}
	// The approval form redirects to the registered OAuth callback. CSP form-action
	// is enforced across the redirect chain, so restricting it to 'self' blocks
	// ChatGPT's callback navigation even after the server issues the code.
	if policy := getRec.Header().Get("Content-Security-Policy"); strings.Contains(policy, "form-action") {
		t.Fatalf("consent CSP must not restrict the OAuth callback redirect chain: %q", policy)
	}
	csrf := ""
	const marker = `name="csrf" value="`
	if i := strings.Index(getRec.Body.String(), marker); i >= 0 {
		value := getRec.Body.String()[i+len(marker):]
		if j := strings.IndexByte(value, '"'); j >= 0 {
			csrf = value[:j]
		}
	}
	if csrf == "" {
		t.Fatal("authorization page did not include a CSRF form token")
	}
	form := url.Values{"csrf": {csrf}, "decision": {"approve"}} // OAuth parameters must come from the server-stored consent transaction, not client-echoed hidden fields.
	post := httptest.NewRequest(http.MethodPost, "/oauth/authorize", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// Embedded OAuth browsers may suppress SameSite cookies on a form POST.
	// The server-side, one-time consent transaction must still complete safely.
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, post)
	if postRec.Code != http.StatusSeeOther {
		t.Fatalf("consent status=%d body=%s", postRec.Code, postRec.Body.String())
	}
	replayApproval := httptest.NewRequest(http.MethodPost, "/oauth/authorize", strings.NewReader(form.Encode()))
	replayApproval.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	replayApproval.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sessionValue})
	replayApprovalRec := httptest.NewRecorder()
	handler.ServeHTTP(replayApprovalRec, replayApproval)
	if replayApprovalRec.Code != http.StatusSeeOther {
		t.Fatalf("idempotent consent retry status=%d body=%s", replayApprovalRec.Code, replayApprovalRec.Body.String())
	}
	if replayApprovalRec.Header().Get("Location") != postRec.Header().Get("Location") {
		t.Fatalf("consent retry redirected to a different callback: first=%q retry=%q", postRec.Header().Get("Location"), replayApprovalRec.Header().Get("Location"))
	}
	callback, err := url.Parse(postRec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	code := callback.Query().Get("code")
	if code == "" || callback.Query().Get("state") != "state-123" {
		t.Fatalf("invalid authorization redirect: %s", postRec.Header().Get("Location"))
	}

	// A pending approval must stop working if the user logs out after opening
	// the consent page, even though the final embedded POST has no cookie.
	secondConsent := httptest.NewRequest(http.MethodGet, "/oauth/authorize?"+query.Encode(), nil)
	secondConsent.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sessionValue})
	secondConsentRec := httptest.NewRecorder()
	handler.ServeHTTP(secondConsentRec, secondConsent)
	secondCSRF := extractHiddenValue(secondConsentRec.Body.String(), "csrf")
	if secondCSRF == "" {
		t.Fatal("second consent page missing CSRF nonce")
	}
	logout := httptest.NewRequest(http.MethodPost, "/oauth/logout", nil)
	logout.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sessionValue})
	logoutRec := httptest.NewRecorder()
	handler.ServeHTTP(logoutRec, logout)
	if logoutRec.Code != http.StatusSeeOther {
		t.Fatalf("logout status=%d", logoutRec.Code)
	}
	revokedApproval := httptest.NewRequest(http.MethodPost, "/oauth/authorize", strings.NewReader(url.Values{"csrf": {secondCSRF}, "decision": {"approve"}}.Encode()))
	revokedApproval.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	revokedApprovalRec := httptest.NewRecorder()
	handler.ServeHTTP(revokedApprovalRec, revokedApproval)
	if revokedApprovalRec.Code != http.StatusForbidden {
		t.Fatalf("revoked session approval status=%d body=%s", revokedApprovalRec.Code, revokedApprovalRec.Body.String())
	}

	exchange := func() *httptest.ResponseRecorder {
		values := url.Values{"grant_type": {"authorization_code"}, "client_id": {client.ClientID}, "redirect_uri": {redirect}, "code": {code}, "code_verifier": {verifier}, "resource": {resource}}
		req := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(values.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	tokenRec := exchange()
	if tokenRec.Code != http.StatusOK {
		t.Fatalf("token exchange status=%d body=%s", tokenRec.Code, tokenRec.Body.String())
	}
	var tokenBody struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err = json.Unmarshal(tokenRec.Body.Bytes(), &tokenBody); err != nil || tokenBody.AccessToken == "" || tokenBody.RefreshToken == "" {
		t.Fatalf("bad token response: %v", err)
	}
	scopes, valid := service.ValidateAccessToken(tokenBody.AccessToken, resource)
	if !valid || len(scopes) != 9 {
		t.Fatalf("token validation failed: valid=%v scopes=%v", valid, scopes)
	}
	mcpServer := mcp.NewServerWithOAuth("", nil, service, resource)
	listCall := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":44,"method":"tools/list"}`))
	listCall.Header.Set("Authorization", "Bearer "+tokenBody.AccessToken)
	listCallRec := httptest.NewRecorder()
	mcpServer.Handler().ServeHTTP(listCallRec, listCall)
	var mcpResult struct {
		Result struct {
			Tools []map[string]any `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(listCallRec.Body.Bytes(), &mcpResult); err != nil || listCallRec.Code != http.StatusOK {
		t.Fatalf("authenticated MCP tool discovery failed: status=%d err=%v body=%s", listCallRec.Code, err, listCallRec.Body.String())
	}
	if len(mcpResult.Result.Tools) != 22 {
		t.Fatalf("expected 22 dev-lab tools, got %d", len(mcpResult.Result.Tools))
	}

	refreshValues := url.Values{"grant_type": {"refresh_token"}, "client_id": {client.ClientID}, "refresh_token": {tokenBody.RefreshToken}, "resource": {resource}}
	refreshReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(refreshValues.Encode()))
	refreshReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	refreshRec := httptest.NewRecorder()
	handler.ServeHTTP(refreshRec, refreshReq)
	if refreshRec.Code != http.StatusOK {
		t.Fatalf("refresh rotation status=%d body=%s", refreshRec.Code, refreshRec.Body.String())
	}
	var rotated struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err = json.Unmarshal(refreshRec.Body.Bytes(), &rotated); err != nil || rotated.AccessToken == "" || rotated.RefreshToken == "" || rotated.RefreshToken == tokenBody.RefreshToken {
		t.Fatalf("invalid rotated token response: %v %s", err, refreshRec.Body.String())
	}
	if _, valid = service.ValidateAccessToken(rotated.AccessToken, resource); !valid {
		t.Fatal("rotated access token should be valid before reuse detection")
	}

	reuseReq := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(refreshValues.Encode()))
	reuseReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reuseRec := httptest.NewRecorder()
	handler.ServeHTTP(reuseRec, reuseReq)
	if reuseRec.Code != http.StatusBadRequest {
		t.Fatalf("reused refresh token status=%d body=%s", reuseRec.Code, reuseRec.Body.String())
	}
	if _, valid = service.ValidateAccessToken(rotated.AccessToken, resource); valid {
		t.Fatal("refresh-token reuse must revoke the entire token family")
	}
	replay := exchange()
	if replay.Code != http.StatusBadRequest {
		t.Fatalf("authorization code replay status=%d", replay.Code)
	}
	revoke := httptest.NewRequest(http.MethodPost, "/oauth/revoke", strings.NewReader(url.Values{"token": {tokenBody.AccessToken}}.Encode()))
	revoke.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	revokeRec := httptest.NewRecorder()
	handler.ServeHTTP(revokeRec, revoke)
	if revokeRec.Code != http.StatusOK {
		t.Fatalf("revoke status=%d", revokeRec.Code)
	}
	if _, valid = service.ValidateAccessToken(tokenBody.AccessToken, resource); valid {
		t.Fatal("revoked token still validates")
	}
}

func TestOAuthLoginResumeAndSessionBasedConsent(t *testing.T) {
	dsn := os.Getenv("MOMKEN_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MOMKEN_TEST_DATABASE_URL is not configured")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		t.Fatal(err)
	}
	issuer := "https://oauth-login-test.invalid"
	resource := issuer + "/mcp"
	s := New(db, Config{Issuer: issuer, Resource: resource})
	if err = s.Migrate(); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	redirect := "http://127.0.0.1:43220/callback"
	reg := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(`{"client_name":"Session test agent","redirect_uris":["http://127.0.0.1:43220/callback"]}`))
	reg.Header.Set("Content-Type", "application/json")
	regRec := httptest.NewRecorder()
	h.ServeHTTP(regRec, reg)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", regRec.Code, regRec.Body.String())
	}
	var client struct {
		ClientID string `json:"client_id"`
	}
	if err = json.Unmarshal(regRec.Body.Bytes(), &client); err != nil || client.ClientID == "" {
		t.Fatalf("client registration: %v", err)
	}
	defer db.Exec(`DELETE FROM phone_oauth_clients WHERE client_id=$1`, client.ClientID)
	verifier := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFG"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	q := url.Values{"response_type": {"code"}, "client_id": {client.ClientID}, "redirect_uri": {redirect}, "code_challenge": {challenge}, "code_challenge_method": {"S256"}, "resource": {resource}, "scope": {"phone:read apps:read"}, "state": {"resume-state"}}
	authorizeURL := "/oauth/authorize?" + q.Encode()
	first := httptest.NewRequest(http.MethodGet, authorizeURL, nil)
	firstRec := httptest.NewRecorder()
	h.ServeHTTP(firstRec, first)
	if firstRec.Code != http.StatusSeeOther || !strings.HasPrefix(firstRec.Header().Get("Location"), "/oauth/login?return_to=") {
		t.Fatalf("unauthenticated authorize did not resume through login: %d %s", firstRec.Code, firstRec.Header().Get("Location"))
	}
	loginURL, err := url.Parse(firstRec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	loginRec := httptest.NewRecorder()
	h.ServeHTTP(loginRec, httptest.NewRequest(http.MethodGet, loginURL.String(), nil))
	if loginRec.Code != http.StatusSeeOther {
		t.Fatalf("OAuth login did not delegate to Momken Identity: %d %s", loginRec.Code, loginRec.Body.String())
	}
	identityLogin, err := url.Parse(loginRec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if identityLogin.Path != "/console/login" || identityLogin.Query().Get("return_to") != authorizeURL {
		t.Fatalf("OAuth login did not preserve the original authorization request: %q", loginRec.Header().Get("Location"))
	}

	// Pairing's verified Momken Identity callback creates this DB-backed session.
	sessionValue := "identity-sso-session-for-oauth-test"
	if _, err = db.Exec(`INSERT INTO phone_oauth_sessions(session_hash,subject,expires_at) VALUES($1,$2,now()+interval '1 hour') ON CONFLICT(session_hash) DO UPDATE SET revoked_at=NULL,expires_at=now()+interval '1 hour'`, hashToken(sessionValue), "stable-identity-subject"); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(`DELETE FROM phone_oauth_sessions WHERE session_hash=$1`, hashToken(sessionValue))
	authorizeAgain := httptest.NewRequest(http.MethodGet, authorizeURL, nil)
	authorizeAgain.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sessionValue})
	consentRec := httptest.NewRecorder()
	h.ServeHTTP(consentRec, authorizeAgain)
	if consentRec.Code != http.StatusOK || strings.Contains(consentRec.Body.String(), `name="password"`) {
		t.Fatalf("consent should use shared Identity session, not collect password: %d %s", consentRec.Code, consentRec.Body.String())
	}
	consentCSRF := extractHiddenValue(consentRec.Body.String(), "csrf")
	if consentCSRF == "" {
		t.Fatal("consent page missing CSRF nonce")
	}
	consentPost := httptest.NewRequest(http.MethodPost, "/oauth/authorize", strings.NewReader(url.Values{"csrf": {consentCSRF}, "decision": {"approve"}}.Encode()))
	consentPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	consentPostRec := httptest.NewRecorder()
	h.ServeHTTP(consentPostRec, consentPost)
	if consentPostRec.Code != http.StatusSeeOther {
		t.Fatalf("session consent failed: %d %s", consentPostRec.Code, consentPostRec.Body.String())
	}
	callback, err := url.Parse(consentPostRec.Header().Get("Location"))
	if err != nil || callback.Query().Get("code") == "" || callback.Query().Get("state") != "resume-state" || callback.Query().Get("iss") != issuer {
		t.Fatalf("invalid OAuth callback: %s %v", consentPostRec.Header().Get("Location"), err)
	}
}

func extractHiddenValue(body, name string) string {
	marker := `name="` + name + `" value="`
	i := strings.Index(body, marker)
	if i < 0 {
		return ""
	}
	v := body[i+len(marker):]
	j := strings.IndexByte(v, '"')
	if j < 0 {
		return ""
	}
	return v[:j]
}

func TestOAuthLogoutRevokesSession(t *testing.T) {
	dsn := os.Getenv("MOMKEN_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MOMKEN_TEST_DATABASE_URL is not configured")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := New(db, Config{Issuer: "https://oauth-logout-test.invalid", Resource: "https://oauth-logout-test.invalid/mcp"})
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	raw := "logout-session-test-token"
	if _, err := db.Exec(`INSERT INTO phone_oauth_sessions(session_hash,subject,expires_at) VALUES($1,$2,now()+interval '1 hour') ON CONFLICT(session_hash) DO UPDATE SET revoked_at=NULL,expires_at=now()+interval '1 hour'`, hashToken(raw), "owner@example.invalid"); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(`DELETE FROM phone_oauth_sessions WHERE session_hash=$1`, hashToken(raw))
	before := httptest.NewRequest(http.MethodGet, "/", nil)
	before.AddCookie(&http.Cookie{Name: sessionCookieName, Value: raw})
	if _, ok := s.sessionSubject(before); !ok {
		t.Fatal("test session should initially be valid")
	}
	logout := httptest.NewRequest(http.MethodPost, "/oauth/logout", nil)
	logout.AddCookie(&http.Cookie{Name: sessionCookieName, Value: raw})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, logout)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("logout status=%d body=%s", rec.Code, rec.Body.String())
	}
	after := httptest.NewRequest(http.MethodGet, "/", nil)
	after.AddCookie(&http.Cookie{Name: sessionCookieName, Value: raw})
	if _, ok := s.sessionSubject(after); ok {
		t.Fatal("logout must revoke the server-side session")
	}
	cleared := false
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookieName && c.MaxAge < 0 && c.Value == "" {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("logout must clear the browser session cookie")
	}
}
