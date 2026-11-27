package mcp

import (
	"net/http"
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
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"resources/list"}`))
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
	if !strings.Contains(callRec.Body.String(), "Additional permission required: apps:install") || !strings.Contains(callRec.Body.String(), "mcp/www_authenticate") {
		t.Fatalf("expected OpenAI-compatible scope challenge: %s", callRec.Body.String())
	}
}

func TestToolsDeclarePerToolOAuthSecuritySchemes(t *testing.T) {
	listed := toolsForScopes([]string{"phone:read", "apps:read"})
	if len(listed) == 0 {
		t.Fatal("expected scoped tools")
	}
	for _, tool := range listed {
		name := tool["name"].(string)
		check := func(where string, raw any) {
			schemes, ok := raw.([]map[string]any)
			if !ok || len(schemes) != 1 || schemes[0]["type"] != "oauth2" {
				t.Fatalf("tool %s lacks OAuth securitySchemes at %s: %#v", name, where, raw)
			}
			if _, ok := schemes[0]["scopes"].([]string); !ok {
				t.Fatalf("tool %s has invalid OAuth scopes declaration at %s: %#v", name, where, schemes[0])
			}
		}
		check("tool descriptor", tool["securitySchemes"])
		meta, ok := tool["_meta"].(map[string]any)
		if !ok {
			t.Fatalf("tool %s lacks OpenAI _meta: %#v", name, tool)
		}
		check("_meta compatibility mirror", meta["securitySchemes"])
	}
}

func TestUnauthenticatedToolCallReturnsOpenAIOAuthChallengeMetadata(t *testing.T) {
	s := NewServerWithOAuth("", nil, fakeTokenValidator{}, "https://dev.phone.momken.com/mcp")
	request := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_device_info","arguments":{}}}`))
	recorder := httptest.NewRecorder()
	s.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized || !strings.Contains(recorder.Header().Get("WWW-Authenticate"), "resource_metadata=") {
		t.Fatalf("expected HTTP OAuth challenge: status=%d header=%q body=%s", recorder.Code, recorder.Header().Get("WWW-Authenticate"), recorder.Body.String())
	}
}

func TestProfileToolIsExcludedFromDevelopmentLab(t *testing.T) {
	s := NewServer("legacy-token", nil)
	request := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"get_profile","arguments":{}}}`))
	request.Header.Set("Authorization", "Bearer legacy-token")
	recorder := httptest.NewRecorder()
	s.Handler().ServeHTTP(recorder, request)
	if !strings.Contains(recorder.Body.String(), "unknown tool") {
		t.Fatalf("profile tool should be unavailable: %s", recorder.Body.String())
	}
}

func TestEveryAdvertisedToolHasARequiredOAuthScope(t *testing.T) {
	for _, tool := range toolsForScopes(allScopes()) {
		name := tool["name"].(string)
		if requiredScope(name) == "" {
			t.Errorf("advertised tool %s has no required OAuth scope", name)
		}
	}
}

func TestUnauthenticatedMCPNotificationsAcceptedDuringMixedAuthHandshake(t *testing.T) {
	s := NewServerWithOAuth("", nil, fakeTokenValidator{}, "https://dev.phone.momken.com/mcp")
	request := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	recorder := httptest.NewRecorder()
	s.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("unauthenticated MCP notification must be accepted without challenge: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestUnauthenticatedInitializeRequiresOAuthBeforeProtocolNegotiation(t *testing.T) {
	s := NewServerWithOAuth("", nil, fakeTokenValidator{}, "https://dev.phone.momken.com/mcp")
	request := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`))
	recorder := httptest.NewRecorder()
	s.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized || !strings.Contains(recorder.Header().Get("WWW-Authenticate"), "resource_metadata=") {
		t.Fatalf("unauthenticated initialize must receive OAuth challenge: status=%d header=%q", recorder.Code, recorder.Header().Get("WWW-Authenticate"))
	}
}
