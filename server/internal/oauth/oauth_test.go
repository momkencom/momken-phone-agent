package oauth

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestValidRedirectURIRequiresExactSafeURI(t *testing.T) {
	tests := []struct {
		name string
		uri  string
		want bool
	}{
		{"https callback", "https://agent.example/callback", true},
		{"native loopback", "http://127.0.0.1:43123/callback", true},
		{"localhost", "http://localhost:43123/callback", true},
		{"plain remote http", "http://agent.example/callback", false},
		{"wildcard", "https://agent.example/*", false},
		{"userinfo", "https://evil.example@agent.example/callback", false},
		{"fragment", "https://agent.example/callback#token", false},
		{"javascript", "javascript:alert(1)", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validRedirectURI(tt.uri); got != tt.want {
				t.Fatalf("validRedirectURI(%q)=%v want %v", tt.uri, got, tt.want)
			}
		})
	}
}

func TestNormalizeScopesRejectsUnknownAndDeduplicates(t *testing.T) {
	got, err := normalizeScopes("phone:read screen:capture phone:read")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, " ") != "phone:read screen:capture" {
		t.Fatalf("unexpected scopes: %#v", got)
	}
	if _, err := normalizeScopes("phone:read root:admin"); err == nil {
		t.Fatal("unknown scope must be rejected")
	}
}

func TestNormalizeScopesDropsLegacyPhoneScopesWithoutRejectingReconnect(t *testing.T) {
	legacy := "calls:read contacts:write notifications:read sms:send files:manage apps:export files:write contacts:read sms:read media:manage files:read apps:manage media:play media:read"
	got, err := normalizeScopes("phone:read apps:read ui:control " + legacy)
	if err != nil {
		t.Fatalf("legacy scopes from a cached ChatGPT connection must not block reconnect: %v", err)
	}
	if strings.Join(got, " ") != "apps:read phone:read ui:control" {
		t.Fatalf("legacy scopes must be stripped before consent and token issuance, got %#v", got)
	}
	if got, err := normalizeScopes(legacy); err != nil || len(got) != 0 {
		t.Fatalf("legacy-only request must normalize to no grants, got scopes=%#v err=%v", got, err)
	}
}

func TestProtectedResourceMetadataAdvertisesAuthorizationServer(t *testing.T) {
	s := New(nil, Config{Issuer: "https://dev.phone.momken.com", Resource: "https://dev.phone.momken.com/mcp"})
	req := httptest.NewRequest("GET", "/.well-known/oauth-protected-resource", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	for _, value := range []string{"authorization_servers", "https://dev.phone.momken.com", "phone:read", "apps:read", "apps:install", "browser:control", "https://dev.phone.momken.com/mcp"} {
		if !strings.Contains(rec.Body.String(), value) {
			t.Fatalf("metadata missing %q: %s", value, rec.Body.String())
		}
	}
}

func TestAuthorizationServerMetadataAdvertisesPKCES256(t *testing.T) {
	s := New(nil, Config{Issuer: "https://dev.phone.momken.com", Resource: "https://dev.phone.momken.com/mcp"})
	req := httptest.NewRequest("GET", "/.well-known/oauth-authorization-server", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	for _, value := range []string{"authorization_endpoint", "token_endpoint", "code_challenge_methods_supported", "S256", "registration_endpoint"} {
		if !strings.Contains(rec.Body.String(), value) {
			t.Fatalf("metadata missing %q: %s", value, rec.Body.String())
		}
	}
}

func TestAuthorizationRequestHashBindsOAuthParameters(t *testing.T) {
	first := url.Values{"client_id": {"client-a"}, "redirect_uri": {"https://client.example/cb"}, "response_type": {"code"}, "code_challenge": {"challenge-a"}, "code_challenge_method": {"S256"}, "resource": {"https://api.example/mcp"}, "scope": {"phone:read"}, "state": {"state-a"}}
	if authorizationRequestHash(first) == authorizationRequestHash(url.Values{"client_id": {"client-b"}, "redirect_uri": {"https://client.example/cb"}, "response_type": {"code"}, "code_challenge": {"challenge-a"}, "code_challenge_method": {"S256"}, "resource": {"https://api.example/mcp"}, "scope": {"phone:read"}, "state": {"state-a"}}) {
		t.Fatal("CSRF request hash must be bound to the OAuth client")
	}
	changedState := url.Values{"client_id": {"client-a"}, "redirect_uri": {"https://client.example/cb"}, "response_type": {"code"}, "code_challenge": {"challenge-a"}, "code_challenge_method": {"S256"}, "resource": {"https://api.example/mcp"}, "scope": {"phone:read"}, "state": {"state-b"}}
	if authorizationRequestHash(first) == authorizationRequestHash(changedState) {
		t.Fatal("CSRF request hash must be bound to OAuth state")
	}
}

func TestAuthorizationRequestHashCanonicalizesScopeOrder(t *testing.T) {
	chatGPTScopes := "phone:read apps:read apps:control apps:install screen:read screen:capture ui:inspect ui:control browser:control"
	canonicalScopes := "apps:control apps:install apps:read browser:control phone:read screen:capture screen:read ui:control ui:inspect"
	base := url.Values{"client_id": {"client-a"}, "redirect_uri": {"https://client.example/cb"}, "response_type": {"code"}, "code_challenge": {"challenge-a"}, "code_challenge_method": {"S256"}, "resource": {"https://api.example/mcp"}, "scope": {chatGPTScopes}, "state": {"state-a"}}
	posted := url.Values{"client_id": {"client-a"}, "redirect_uri": {"https://client.example/cb"}, "response_type": {"code"}, "code_challenge": {"challenge-a"}, "code_challenge_method": {"S256"}, "resource": {"https://api.example/mcp"}, "scope": {canonicalScopes}, "state": {"state-a"}}
	if authorizationRequestHash(base) != authorizationRequestHash(posted) {
		t.Fatal("same OAuth scopes in a different order must produce the same CSRF request hash")
	}
}

func TestProtectedResourceMetadataSupportsMCPPathDiscovery(t *testing.T) {
	s := New(nil, Config{Issuer: "https://dev.phone.momken.com", Resource: "https://dev.phone.momken.com/mcp"})
	for _, path := range []string{"/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		req := httptest.NewRequest("GET", path, nil)
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"resource":"https://dev.phone.momken.com/mcp"`) {
			t.Fatalf("metadata path %s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestOAuthLoginDelegatesToMomkenIdentitySSO(t *testing.T) {
	s := New(nil, Config{Issuer: "https://dev.phone.momken.com", Resource: "https://dev.phone.momken.com/mcp"})
	request := httptest.NewRequest("GET", "/oauth/login?return_to=%2Foauth%2Fauthorize%3Fclient_id%3Dclient-a", nil)
	recorder := httptest.NewRecorder()
	s.Handler().ServeHTTP(recorder, request)
	if recorder.Code != 303 || recorder.Header().Get("Location") != "/console/login?return_to=%2Foauth%2Fauthorize%3Fclient_id%3Dclient-a" {
		t.Fatalf("OAuth login must delegate to the shared Momken Identity session: status=%d location=%q", recorder.Code, recorder.Header().Get("Location"))
	}
}

func TestAuthorizationPageCopySupportsArabicAndEnglish(t *testing.T) {
	ar := authorizationPageCopy("ar-YE,ar;q=0.9,en;q=0.8")
	if ar.lang != "ar" || ar.direction != "rtl" || ar.approve != "الموافقة على الوصول" || ar.deny != "رفض" {
		t.Fatalf("unexpected Arabic authorization copy: %#v", ar)
	}
	en := authorizationPageCopy("en-US,en;q=0.9")
	if en.lang != "en" || en.direction != "ltr" || en.approve != "Approve access" || en.deny != "Deny" {
		t.Fatalf("unexpected English authorization copy: %#v", en)
	}
}
