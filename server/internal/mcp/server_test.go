package mcp

import (
	"context"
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
	serverInfo, ok := result["serverInfo"].(map[string]any)
	if !ok || serverInfo["version"] != "0.4.4" {
		t.Fatalf("MCP server version should match the current dev release 0.4.4, got %#v", result["serverInfo"])
	}
}

func TestToolsListContainsPhoneTools(t *testing.T) {
	s := NewServer("mcp-secret", nil)
	body := `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer mcp-secret")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), "get_notifications") || strings.Contains(rec.Body.String(), "open_url") || !strings.Contains(rec.Body.String(), "open_chrome") {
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
	for _, name := range []string{"list_apps", "open_app", "install_app"} {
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
	for _, name := range []string{"get_screen_state", "swipe", "long_press", "press_back", "press_home", "click_element", "focus_element", "set_element_text", "scroll", "tap", "type_text"} {
		if !strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Errorf("expected %s tool, got %s", name, rec.Body.String())
		}
	}
}

func TestInitializeExplainsBrowserAgentWorkflow(t *testing.T) {
	s := NewServer("mcp-secret", nil)
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":9,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`))
	req.Header.Set("Authorization", "Bearer mcp-secret")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	for _, term := range []string{"open_chrome", "get_screen_state", "click_element", "scroll", "take_screenshot"} {
		if !strings.Contains(rec.Body.String(), term) {
			t.Errorf("MCP instructions should describe %s workflow: %s", term, rec.Body.String())
		}
	}
}

type screenshotWorkflowFake struct{}

func (screenshotWorkflowFake) Dispatch(_ context.Context, name string, _ map[string]any) (any, error) {
	if name == "take_screenshot" {
		return "aGVsbG8=", nil
	}
	return "done", nil
}

func TestAndroidDevWorkflowReturnsScreenshotAsMCPImageContent(t *testing.T) {
	server := NewServer("mcp-secret", screenshotWorkflowFake{})
	body := "{\"jsonrpc\":\"2.0\",\"id\":22,\"method\":\"tools/call\",\"params\":{\"name\":\"android_dev_workflow\",\"arguments\":{\"steps\":[{\"tool\":\"take_screenshot\"}]}}}"
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer mcp-secret")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "\"type\":\"image\"") || !strings.Contains(rec.Body.String(), "\"mimeType\":\"image/jpeg\"") {
		t.Fatalf("workflow screenshot must be returned as MCP image content: %s", rec.Body.String())
	}
}

func TestAndroidDevWorkflowRequiresOnlyScopesUsedByItsSteps(t *testing.T) {
	server := NewServerWithOAuth("", screenshotWorkflowFake{}, fakeTokenValidator{scopes: []string{"phone:read"}, valid: true}, "https://dev.phone.momken.com/mcp")
	body := "{\"jsonrpc\":\"2.0\",\"id\":23,\"method\":\"tools/call\",\"params\":{\"name\":\"android_dev_workflow\",\"arguments\":{\"steps\":[{\"tool\":\"take_screenshot\"}]}}}"
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer scoped-token")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), "Additional permission required: screen:capture") {
		t.Fatalf("missing step scope should be challenged: %s", rec.Body.String())
	}
}

func TestMCPAppsScreenshotResourceIsDiscoverableAndReadable(t *testing.T) {
	server := NewServer("mcp-secret", nil)
	listReq := httptest.NewRequest("POST", "/mcp", strings.NewReader("{\"jsonrpc\":\"2.0\",\"id\":30,\"method\":\"resources/list\"}"))
	listReq.Header.Set("Authorization", "Bearer mcp-secret")
	listRec := httptest.NewRecorder()
	server.Handler().ServeHTTP(listRec, listReq)
	if !strings.Contains(listRec.Body.String(), "ui://momken-phone-agent/android-screen-viewer") {
		t.Fatalf("screenshot MCP App resource not listed: %s", listRec.Body.String())
	}
	readBody := "{\"jsonrpc\":\"2.0\",\"id\":31,\"method\":\"resources/read\",\"params\":{\"uri\":\"ui://momken-phone-agent/android-screen-viewer\"}}"
	readReq := httptest.NewRequest("POST", "/mcp", strings.NewReader(readBody))
	readReq.Header.Set("Authorization", "Bearer mcp-secret")
	readRec := httptest.NewRecorder()
	server.Handler().ServeHTTP(readRec, readReq)
	if !strings.Contains(readRec.Body.String(), "text/html;profile=mcp-app") || !strings.Contains(readRec.Body.String(), "ui/message") || !strings.Contains(readRec.Body.String(), "ui/notifications/tool-result") || !strings.Contains(readRec.Body.String(), "uploadFile") || !strings.Contains(readRec.Body.String(), "imageIds") {
		t.Fatalf("screenshot resource missing ChatGPT image handoff: %s", readRec.Body.String())
	}
}

func TestScreenshotToolsDeclareMCPAppResource(t *testing.T) {
	encoded, err := json.Marshal(tools())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"take_screenshot", "wait_for_screen_change", "android_dev_workflow"} {
		if !strings.Contains(string(encoded), "\"name\":\""+name+"\"") || !strings.Contains(string(encoded), "ui://momken-phone-agent/android-screen-viewer") {
			t.Fatalf("screenshot app metadata missing for %s: %s", name, string(encoded))
		}
	}
}

func TestTakeScreenshotReturnsHiddenImageForChatGPTViewer(t *testing.T) {
	server := NewServer("mcp-secret", screenshotWorkflowFake{})
	body := `{"jsonrpc":"2.0","id":32,"method":"tools/call","params":{"name":"take_screenshot","arguments":{}}}`
	req := httptest.NewRequest("POST", "/mcp", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer mcp-secret")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"momken/screenshotImages":["aGVsbG8="]`) || !strings.Contains(rec.Body.String(), `"structuredContent":{"captured":true`) {
		t.Fatalf("screenshot must provide hidden image payload and model-readable summary: %s", rec.Body.String())
	}
}
