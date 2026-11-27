package mcp

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestScopedClientCanDiscoverAppAndVisualTestingTools(t *testing.T) {
	scopes := []string{"apps:read", "ui:inspect", "screen:capture", "phone:read"}
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: scopes, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, name := range []string{"get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status", "get_app_info", "get_app_permissions", "get_device_display_info", "get_app_components", "get_app_launch_info", "wait_for_element", "wait_for_screen_change", "take_screenshot"} {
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

func TestPersonalDataAndMediaToolsAreNotExposedEvenWithLegacyScopes(t *testing.T) {
	scopes := []string{"contacts:read", "sms:read", "calls:read", "media:read", "files:read", "files:manage", "apps:export"}
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: scopes, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, name := range []string{"search_contacts", "get_contact", "search_sms", "send_sms", "list_call_logs", "list_media", "open_media", "play_music", "browse_storage", "download_file", "move_file", "export_app_apk", "upload_file", "get_notifications", "browser_task", "get_profile"} {
		if strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Errorf("non-development-lab tool %s must not be exposed: %s", name, rec.Body.String())
		}
	}
}

func TestRemovedPhoneFeatureToolsHaveNoScope(t *testing.T) {
	cases := map[string]string{
		"search_sms": "sms:read", "send_sms": "sms:send", "list_call_logs": "calls:read",
		"search_contacts": "contacts:read", "get_contact": "contacts:read", "save_contact": "contacts:write",
		"edit_contact": "contacts:write", "delete_contact": "contacts:write", "wait_for_notification": "notifications:read",
		"list_media": "media:read", "play_music": "media:play", "create_music_playlist": "media:manage", "browse_storage": "files:read",
		"upload_file": "files:write", "download_file": "files:read", "move_file": "files:manage", "export_app_apk": "apps:export",
	}
	for tool := range cases {
		if got := requiredScope(tool); got != "" {
			t.Errorf("requiredScope(%q)=%q want unavailable", tool, got)
		}
	}
}

func TestRemovedPhoneFeatureWriteToolsStayHidden(t *testing.T) {
	scopes := []string{"sms:send", "contacts:write", "media:manage", "files:write"}
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: scopes, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, name := range []string{"send_sms", "save_contact", "edit_contact", "delete_contact", "create_music_playlist", "upload_file"} {
		if strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Errorf("removed tool %s must stay hidden", name)
		}
	}
}

func TestLegacyOwnerTokenCannotDiscoverNonLabTools(t *testing.T) {
	s := NewServer("legacy-token", nil)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer legacy-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	var payload struct {
		Result struct {
			Tools []map[string]any `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	if got := len(payload.Result.Tools); got != len(developmentLabTools) {
		t.Fatalf("expected %d development-lab tools, got %d", len(developmentLabTools), got)
	}
}

func TestMediaPlaylistAndPlaybackToolsAreUnavailable(t *testing.T) {
	makeList := func(scopes []string) string {
		s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: scopes, valid: true}, "https://dev.phone.momken.com/mcp")
		req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		req.Header.Set("Authorization", "Bearer scoped-token")
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		return rec.Body.String()
	}
	for _, scopes := range [][]string{{"media:play"}, {"media:manage"}} {
		listed := makeList(scopes)
		if strings.Contains(listed, `"name":"play_music"`) || strings.Contains(listed, `"name":"create_music_playlist"`) {
			t.Fatalf("media tools must remain unavailable: %s", listed)
		}
	}
}

func TestOpenChromeRequiresBrowserControlAndIsDiscoverable(t *testing.T) {
	if got := requiredScope("open_chrome"); got != "browser:control" {
		t.Fatalf("requiredScope(open_chrome)=%q want browser:control", got)
	}
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: []string{"browser:control"}, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"name":"open_chrome"`) {
		t.Fatalf("expected open_chrome with browser:control: %s", rec.Body.String())
	}
}

func TestLegacyOwnerTokenOnlySeesDevelopmentLabTools(t *testing.T) {
	s := NewServer("legacy-token", nil)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer legacy-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	var payload struct {
		Result struct {
			Tools []map[string]any `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	allowed := map[string]bool{"android_dev_workflow": true, "get_device_info": true, "get_agent_diagnostics": true, "get_agent_process_info": true, "get_app_storage_info": true, "get_network_status": true, "get_agent_connection_status": true, "get_app_state": true, "assert_app_state": true, "get_device_metrics": true, "get_device_display_info": true, "list_apps": true, "get_app_info": true, "get_app_build_info": true, "get_app_permissions": true, "get_app_components": true, "get_app_launch_info": true, "open_app": true, "open_chrome": true, "install_app": true, "read_page": true, "get_screen_state": true, "wait_for_element": true, "click_element": true, "focus_element": true, "set_element_text": true, "scroll": true, "tap": true, "type_text": true, "swipe": true, "long_press": true, "press_back": true, "press_home": true, "take_screenshot": true, "wait_for_screen_change": true}
	if len(payload.Result.Tools) != len(allowed) {
		t.Fatalf("expected %d development-lab tools, got %d", len(allowed), len(payload.Result.Tools))
	}
	for _, tool := range payload.Result.Tools {
		name, _ := tool["name"].(string)
		if !allowed[name] {
			t.Errorf("unexpected non-lab tool exposed: %s", name)
		}
	}
}

func TestRemovedPersonalDataToolsCannotBeCalled(t *testing.T) {
	for _, name := range []string{"search_contacts", "send_sms", "list_call_logs", "list_media", "browse_storage", "get_notifications", "browser_task", "get_profile"} {
		s := NewServer("legacy-token", nil)
		body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `","arguments":{}}}`
		req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer legacy-token")
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if !strings.Contains(rec.Body.String(), "unknown tool") {
			t.Errorf("%s should be rejected before dispatch, got %s", name, rec.Body.String())
		}
	}
}

func TestAgentDiagnosticsToolIsReadOnlyAndDiscoverable(t *testing.T) {
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: []string{"phone:read"}, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"name":"get_agent_diagnostics"`) {
		t.Fatalf("expected get_agent_diagnostics for phone:read scope: %s", rec.Body.String())
	}
	if got := requiredScope("get_agent_diagnostics"); got != "phone:read" {
		t.Fatalf("requiredScope(get_agent_diagnostics)=%q want phone:read", got)
	}
}

func TestDeviceMetricsAndAppStateToolsAreReadOnlyAndDiscoverable(t *testing.T) {
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: []string{"phone:read"}, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, name := range []string{"get_app_state", "get_device_metrics", "get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status"} {
		if !strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Fatalf("expected %s for phone:read scope: %s", name, rec.Body.String())
		}
		if got := requiredScope(name); got != "phone:read" {
			t.Fatalf("requiredScope(%s)=%q want phone:read", name, got)
		}
	}
}

func TestAssertAppStateIsReadOnlyAndDiscoverable(t *testing.T) {
	if got := requiredScope("assert_app_state"); got != "phone:read" {
		t.Fatalf("requiredScope(assert_app_state)=%q want phone:read", got)
	}
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: []string{"phone:read"}, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"name":"assert_app_state"`) {
		t.Fatalf("expected assert_app_state with phone:read: %s", rec.Body.String())
	}
}

func TestNewReadOnlyDeveloperToolsHaveLeastPrivilegeScopes(t *testing.T) {
	cases := map[string]string{"get_app_storage_info": "phone:read", "get_network_status": "phone:read", "get_agent_connection_status": "phone:read", "get_app_build_info": "apps:read", "get_app_permissions": "apps:read", "get_app_components": "apps:read", "get_app_launch_info": "apps:read", "get_device_display_info": "phone:read"}
	for name, want := range cases {
		if got := requiredScope(name); got != want {
			t.Errorf("requiredScope(%q)=%q want %q", name, got, want)
		}
	}
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: []string{"apps:read"}, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"name":"get_app_permissions"`) {
		t.Fatalf("apps:read should discover get_app_permissions: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"name":"get_device_display_info"`) {
		t.Fatalf("phone:read tool must not leak into apps:read scope: %s", rec.Body.String())
	}
}

func TestToolsExposeAccurateReadOnlyAndMutatingAnnotations(t *testing.T) {
	s := NewServer("legacy-token", nil)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer legacy-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	var payload struct {
		Result struct { Tools []map[string]any `json:"tools"` } `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil { t.Fatal(err) }
	byName := map[string]map[string]any{}
	for _, tool := range payload.Result.Tools { name, _ := tool["name"].(string); byName[name] = tool }
	for _, name := range []string{"get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status", "get_app_info", "get_device_info", "read_page", "get_screen_state", "wait_for_element", "take_screenshot"} {
		annotations, _ := byName[name]["annotations"].(map[string]any)
		if annotations["readOnlyHint"] != true { t.Errorf("%s must declare readOnlyHint=true, got %#v", name, annotations) }
		if annotations["destructiveHint"] != false { t.Errorf("%s must declare destructiveHint=false, got %#v", name, annotations) }
	}
	for _, name := range []string{"tap", "type_text", "click_element", "set_element_text", "scroll", "swipe", "long_press", "press_back", "press_home", "open_app", "install_app", "open_chrome"} {
		annotations, _ := byName[name]["annotations"].(map[string]any)
		if annotations["readOnlyHint"] != false { t.Errorf("%s must declare readOnlyHint=false, got %#v", name, annotations) }
	}
}
