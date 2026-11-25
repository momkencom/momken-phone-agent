package mcp

import (
	"encoding/json"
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

func TestPersonalDataAndMediaToolsRequireTheirDedicatedScopes(t *testing.T) {
	scopes := []string{"contacts:read", "sms:read", "calls:read", "media:read", "files:read", "files:manage", "apps:export"}
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: scopes, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, name := range []string{"search_contacts", "get_contact", "search_sms", "list_call_logs", "list_media", "open_media", "browse_storage", "download_file", "move_file", "export_app_apk"} {
		if !strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Errorf("expected %s in scoped tools/list: %s", name, rec.Body.String())
		}
	}
	for _, name := range []string{"send_sms", "save_contact", "play_music", "upload_file"} {
		if strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Errorf("%s must be hidden without its write/play scope", name)
		}
	}
}

func TestNewPhoneFeatureToolsHaveDedicatedScopes(t *testing.T) {
	cases := map[string]string{
		"search_sms": "sms:read", "send_sms": "sms:send", "list_call_logs": "calls:read",
		"search_contacts": "contacts:read", "get_contact": "contacts:read", "save_contact": "contacts:write",
		"edit_contact": "contacts:write", "delete_contact": "contacts:write", "wait_for_notification": "notifications:read",
		"list_media": "media:read", "play_music": "media:play", "create_music_playlist": "media:manage", "browse_storage": "files:read",
		"upload_file": "files:write", "download_file": "files:read", "move_file": "files:manage", "export_app_apk": "apps:export",
	}
	for tool, scope := range cases {
		if got := requiredScope(tool); got != scope {
			t.Errorf("requiredScope(%q)=%q want %q", tool, got, scope)
		}
	}
}

func TestPhoneFeatureWriteToolsAppearOnlyWithTheirExplicitScopes(t *testing.T) {
	scopes := []string{"sms:send", "contacts:write", "media:manage", "files:write"}
	s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: scopes, valid: true}, "https://dev.phone.momken.com/mcp")
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, name := range []string{"send_sms", "save_contact", "edit_contact", "delete_contact", "create_music_playlist", "upload_file"} {
		if !strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Errorf("expected %s when its explicit write/play scope is granted", name)
		}
	}
}

func TestLegacyOwnerTokenCanDiscoverAll48Tools(t *testing.T) {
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
	if got := len(payload.Result.Tools); got != 48 {
		t.Fatalf("expected 48 tools, got %d", got)
	}
}

func TestMediaPlaylistWriteScopeIsSeparateFromPlaybackScope(t *testing.T) {
	makeList := func(scopes []string) string {
		s := NewServerWithOAuth("", nil, fakeTokenValidator{scopes: scopes, valid: true}, "https://dev.phone.momken.com/mcp")
		req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		req.Header.Set("Authorization", "Bearer scoped-token")
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		return rec.Body.String()
	}
	playback := makeList([]string{"media:play"})
	if !strings.Contains(playback, `"name":"play_music"`) || strings.Contains(playback, `"name":"create_music_playlist"`) {
		t.Fatalf("playback scope must not grant playlist mutation: %s", playback)
	}
	management := makeList([]string{"media:manage"})
	if !strings.Contains(management, `"name":"create_music_playlist"`) || strings.Contains(management, `"name":"play_music"`) {
		t.Fatalf("playlist management scope must not grant playback: %s", management)
	}
}
