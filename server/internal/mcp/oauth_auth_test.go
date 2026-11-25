package mcp

import (
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeTokenValidator struct {
	scopes []string
	valid  bool
}

func (f fakeTokenValidator) ValidateAccessToken(token, audience string) ([]string, bool) {
	return f.scopes, f.valid
}

func TestOAuthUnauthorizedResponseAdvertisesProtectedResourceMetadata(t *testing.T) {
	s := NewServerWithOAuth("", nil, fakeTokenValidator{}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 401 || !strings.Contains(rec.Header().Get("WWW-Authenticate"), "oauth-protected-resource/mcp") {
		t.Fatalf("status=%d header=%q", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}
}
func TestOAuthScopesHideAndRejectUnapprovedTools(t *testing.T) {
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: []string{"phone:read"}, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer oauth-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), `"name":"install_app"`) {
		t.Fatalf("install_app leaked to read-only client: %s", rec.Body.String())
	}
	call := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"install_app","arguments":{"apkUrl":"https://dev.phone.momken.com/apks/test.apk"}}}`))
	call.Header.Set("Authorization", "Bearer oauth-token")
	callRec := httptest.NewRecorder()
	s.Handler().ServeHTTP(callRec, call)
	if !strings.Contains(callRec.Body.String(), "insufficient_scope: apps:install") {
		t.Fatalf("expected scope denial: %s", callRec.Body.String())
	}
}
