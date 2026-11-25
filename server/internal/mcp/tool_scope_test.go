package mcp

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestScopedClientCanDiscoverAppAndVisualTestingTools(t *testing.T) {
	scopes := []string{"apps:read", "ui:inspect", "screen:capture"}
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: scopes, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, name := range []string{"get_app_info", "wait_for_element", "wait_for_screen_change", "take_screenshot"} {
		if !strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Errorf("expected %s in tools/list: %s", name, rec.Body.String())
		}
	}
	if strings.Contains(rec.Body.String(), `"name":"tap"`) {
		t.Fatalf("tap must remain hidden without ui:control: %s", rec.Body.String())
	}
}

func TestUnknownToolIsRejectedBeforeDispatch(t *testing.T) {
	s := NewServer("legacy-token", nil)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"unknown_shell_command","arguments":{}}}`))
	req.Header.Set("Authorization", "Bearer legacy-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), "unknown tool") {
		t.Fatalf("expected unknown tool rejection: %s", rec.Body.String())
	}
}
