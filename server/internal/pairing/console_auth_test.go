package pairing

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"momken-phone-agent/server/internal/identity"
)

func TestConsoleLoginUsesMomkenIdentityAndReturnsToWorkspace(t *testing.T) {
	provider := &fakeIdentityProvider{claims: identity.Claims{Subject: "subject-1", Email: "owner@example.test", EmailVerified: true, ExpiresAt: time.Now().Add(time.Hour)}}
	svc := New(nil, nil, AuthConfig{BaseURL: "https://dev.phone.momken.com", Identity: provider})
	login := httptest.NewRequest(http.MethodGet, "/console/login?return_to=%2Fdevices", nil)
	loginRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(loginRec, login)
	if loginRec.Code != http.StatusSeeOther {
		t.Fatalf("login status %d", loginRec.Code)
	}
	u, err := url.Parse(loginRec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	state := u.Query().Get("state")
	if u.Host != "account.example.test" || state == "" {
		t.Fatalf("not redirected to Momken Identity: %q", loginRec.Header().Get("Location"))
	}
	callback := httptest.NewRequest(http.MethodGet, "/identity/callback?code=identity-code&iss=https%3A%2F%2Faccount.example.test&state="+url.QueryEscape(state), nil)
	callbackRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(callbackRec, callback)
	if callbackRec.Code != http.StatusSeeOther || callbackRec.Header().Get("Location") != "/devices" {
		t.Fatalf("callback destination: %d %q", callbackRec.Code, callbackRec.Header().Get("Location"))
	}
	cookies := callbackRec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Path != "/" || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatalf("console SSO cookie must be root-scoped and secure: %#v", cookies)
	}
	sessionReq := httptest.NewRequest(http.MethodGet, "/console/session", nil)
	sessionReq.AddCookie(cookies[0])
	sessionRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(sessionRec, sessionReq)
	if sessionRec.Code != http.StatusOK {
		t.Fatalf("session status %d: %s", sessionRec.Code, sessionRec.Body.String())
	}
	var session struct {
		Authenticated bool `json:"authenticated"`
		User          struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	if err := json.Unmarshal(sessionRec.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if !session.Authenticated || session.User.Email != "owner@example.test" {
		t.Fatalf("unexpected session response: %s", sessionRec.Body.String())
	}
}

func TestSafeConsoleReturnToRejectsExternalRedirects(t *testing.T) {
	for _, bad := range []string{"https://evil.example", "//evil.example", "/\\\\evil.example", "/path#fragment"} {
		if got := safeConsoleReturnTo(bad); got != "/" {
			t.Errorf("safeConsoleReturnTo(%q)=%q, want /", bad, got)
		}
	}
	if got := safeConsoleReturnTo("/tools?tab=all"); got != "/tools?tab=all" {
		t.Fatalf("relative path was not preserved: %q", got)
	}
}

func TestConsoleLoginRequiresIdentityProvider(t *testing.T) {
	svc := New(nil, nil)
	rec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/console/login", nil))
	if rec.Code != http.StatusServiceUnavailable || strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("expected explicit identity configuration error, got %d %q", rec.Code, rec.Body.String())
	}
}

type fakeOAuthSessionIssuer struct {
	subject string
	email   string
	expires time.Time
	created int
	revoked string
}

func (f *fakeOAuthSessionIssuer) CreateBrowserSession(subject, email string, expires time.Time) (string, time.Time, error) {
	f.subject, f.email, f.expires = subject, email, expires
	f.created++
	return "oauth-browser-session", expires, nil
}
func (f *fakeOAuthSessionIssuer) RevokeBrowserSession(token string) error {
	f.revoked = token
	return nil
}
func (f *fakeOAuthSessionIssuer) LookupBrowserSession(token string) (string, string, time.Time, bool) {
	if token == "durable-oauth-session" {
		return "durable-identity-subject", "owner@example.test", time.Now().Add(time.Hour), true
	}
	return "", "", time.Time{}, false
}

func TestConsoleSessionSurvivesBackendMemoryRestartUsingOAuthCookie(t *testing.T) {
	issuer := &fakeOAuthSessionIssuer{}
	svc := New(nil, nil, AuthConfig{SessionIssuer: issuer})
	req := httptest.NewRequest(http.MethodGet, "/console/session", nil)
	req.AddCookie(&http.Cookie{Name: "momken_phone_session", Value: "durable-oauth-session"})
	rec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("durable OAuth session should restore console login after restart: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got struct {
		Authenticated bool `json:"authenticated"`
		User          struct {
			Subject string `json:"subject"`
			Email   string `json:"email"`
		} `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.Authenticated || got.User.Subject != "durable-identity-subject" || got.User.Email != "owner@example.test" {
		t.Fatalf("unexpected restored session: %s", rec.Body.String())
	}
}
func (f *fakeOAuthSessionIssuer) IdentityLoginFailure(returnTo, errorCode string) (string, bool) {
	return "https://chatgpt.com/connector_platform_oauth_redirect?error=" + errorCode + "&iss=https%3A%2F%2Fdev.phone.momken.com", true
}

func TestConsoleSSOAlsoIssuesOAuthBrowserSession(t *testing.T) {
	issuer := &fakeOAuthSessionIssuer{}
	svc := New(nil, nil, AuthConfig{SessionIssuer: issuer})
	svc.sessions["device-session"] = loginSession{expires: time.Now().Add(10 * time.Minute), subject: "identity-subject", email: "owner@example.test"}
	req := httptest.NewRequest(http.MethodGet, "/console/login?return_to=%2Fdevices", nil)
	req.AddCookie(&http.Cookie{Name: "momken_device_session", Value: "device-session"})
	rec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/devices" {
		t.Fatalf("console login status=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}
	if issuer.created != 1 || issuer.subject != "identity-subject" || issuer.email != "owner@example.test" {
		t.Fatalf("OAuth session was not issued for the Momken Identity subject: %#v", issuer)
	}
	found := false
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == "momken_phone_session" && cookie.Value == "oauth-browser-session" && cookie.Path == "/" && cookie.HttpOnly && cookie.Secure {
			found = true
		}
	}
	if !found {
		t.Fatalf("OAuth browser session cookie missing or insecure: %#v", rec.Result().Cookies())
	}
}

func TestIdentityProviderDenialReturnsOAuthErrorToRegisteredClient(t *testing.T) {
	issuer := &fakeOAuthSessionIssuer{}
	provider := &fakeIdentityProvider{}
	svc := New(nil, nil, AuthConfig{Identity: provider, SessionIssuer: issuer})
	state := "state-oauth-error"
	returnTo := "/oauth/authorize?client_id=registered&redirect_uri=https%3A%2F%2Fchatgpt.com%2Fconnector_platform_oauth_redirect&response_type=code&state=opaque"
	svc.pendingIdentity[state] = pendingIdentityLogin{returnTo: returnTo, expires: time.Now().Add(time.Minute)}
	request := httptest.NewRequest(http.MethodGet, "/identity/callback?state="+state+"&error=access_denied", nil)
	recorder := httptest.NewRecorder()
	svc.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusSeeOther || !strings.Contains(recorder.Header().Get("Location"), "error=access_denied") || !strings.Contains(recorder.Header().Get("Location"), "iss=") {
		t.Fatalf("OAuth error response must return to client with issuer: status=%d location=%q", recorder.Code, recorder.Header().Get("Location"))
	}
}

func TestConsoleLogoutRevokesSharedOAuthBrowserSession(t *testing.T) {
	issuer := &fakeOAuthSessionIssuer{}
	svc := New(nil, nil, AuthConfig{SessionIssuer: issuer})
	req := httptest.NewRequest(http.MethodPost, "/console/logout", nil)
	req.AddCookie(&http.Cookie{Name: "momken_phone_session", Value: "oauth-session-to-revoke"})
	rec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || issuer.revoked != "oauth-session-to-revoke" {
		t.Fatalf("logout did not revoke OAuth session: status=%d revoked=%q", rec.Code, issuer.revoked)
	}
	cleared := false
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == "momken_phone_session" && cookie.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("OAuth browser cookie was not cleared")
	}
}

func TestIdentityCallbackIssuesBothConsoleAndMcpSessions(t *testing.T) {
	provider := &fakeIdentityProvider{claims: identity.Claims{Subject: "stable-momken-subject", Email: "owner@example.test", EmailVerified: true, ExpiresAt: time.Now().Add(time.Hour)}}
	issuer := &fakeOAuthSessionIssuer{}
	svc := New(nil, nil, AuthConfig{Identity: provider, SessionIssuer: issuer})
	login := httptest.NewRequest(http.MethodGet, "/console/login?return_to=%2Fdevices", nil)
	loginRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(loginRec, login)
	identityURL, err := url.Parse(loginRec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	callback := httptest.NewRequest(http.MethodGet, "/identity/callback?code=identity-code&iss=https%3A%2F%2Faccount.example.test&state="+url.QueryEscape(identityURL.Query().Get("state")), nil)
	callbackRec := httptest.NewRecorder()
	svc.Handler().ServeHTTP(callbackRec, callback)
	if callbackRec.Code != http.StatusSeeOther || issuer.created != 1 || issuer.subject != "stable-momken-subject" {
		t.Fatalf("Identity callback did not create shared OAuth session: status=%d issuer=%#v", callbackRec.Code, issuer)
	}
	cookies := map[string]*http.Cookie{}
	for _, cookie := range callbackRec.Result().Cookies() {
		cookies[cookie.Name] = cookie
	}
	if cookies["momken_device_session"] == nil || cookies["momken_phone_session"] == nil {
		t.Fatalf("both SSO cookies are required: %#v", cookies)
	}
}
