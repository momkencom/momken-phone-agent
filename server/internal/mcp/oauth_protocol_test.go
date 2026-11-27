package mcp

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUnauthenticatedMCPRequestsReturnHTTP401WithOAuthChallenge(t *testing.T) {
	server := NewServerWithOAuth("", nil, fakeTokenValidator{}, "https://dev.phone.momken.com/mcp")
	requests := []struct {
		name string
		body string
	}{
		{"initialize", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`},
		{"tools/list", `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`},
		{"tools/call", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_device_info","arguments":{}}}`},
	}
	for _, test := range requests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			server.Handler().ServeHTTP(recorder, httptest.NewRequest("POST", "/mcp", strings.NewReader(test.body)))
			if recorder.Code != 401 {
				t.Fatalf("unauthenticated %s returned HTTP %d, want 401: %s", test.name, recorder.Code, recorder.Body.String())
			}
			if !strings.Contains(recorder.Header().Get("WWW-Authenticate"), "resource_metadata=\"https://dev.phone.momken.com/.well-known/oauth-protected-resource/mcp\"") {
				t.Fatalf("OAuth protected-resource challenge missing for %s: %q", test.name, recorder.Header().Get("WWW-Authenticate"))
			}
		})
	}
}
