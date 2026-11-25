package mcp

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInitializeReturnsProtocolCapabilities(t *testing.T) {
	s := NewServer("mcp-secret", nil)
	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer mcp-secret")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	result := got["result"].(map[string]any)
	if result["protocolVersion"] == nil || result["serverInfo"] == nil {
		t.Fatalf("missing MCP initialize fields: %#v", result)
	}
}

func TestToolsListContainsPhoneTools(t *testing.T) {
	s := NewServer("mcp-secret", nil)
	body := `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer mcp-secret")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), "get_notifications") || !strings.Contains(rec.Body.String(), "open_url") {
		t.Fatalf("expected phone tools, got %s", rec.Body.String())
	}
}

func TestToolsListIncludesDeviceInfo(t *testing.T) {
	s := NewServer("mcp-secret", nil)
	body := `{"jsonrpc":"2.0","id":3,"method":"tools/list"}`
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer mcp-secret")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"name":"get_device_info"`) {
		t.Fatalf("expected get_device_info tool, got %s", rec.Body.String())
	}
}

func TestToolsListIncludesAppManagementTools(t *testing.T) {
	s := NewServer("mcp-secret", nil)
	body := `{"jsonrpc":"2.0","id":4,"method":"tools/list"}`
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer mcp-secret")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, name := range []string{"list_apps", "open_app", "install_app", "uninstall_app"} {
		if !strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Errorf("expected %s tool, got %s", name, rec.Body.String())
		}
	}
}

func TestToolsListIncludesExpandedScreenAndGestureTools(t *testing.T) {
	s := NewServer("mcp-secret", nil)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":5,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer mcp-secret")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, name := range []string{"get_screen_state", "swipe", "long_press", "press_back", "press_home", "click_element", "focus_element", "set_element_text", "scroll", "create_file", "write_file", "delete_file", "rename_file", "create_directory"} {
		if !strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Errorf("expected %s tool, got %s", name, rec.Body.String())
		}
	}
}
