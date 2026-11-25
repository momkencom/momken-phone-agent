package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Dispatcher interface {
	Dispatch(context.Context, string, map[string]any) (any, error)
}
type TokenValidator interface {
	ValidateAccessToken(token, audience string) ([]string, bool)
}
type Server struct {
	token       string
	dispatcher  Dispatcher
	validator   TokenValidator
	audience    string
	metadataURL string
}
type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  map[string]any  `json:"params"`
}

func NewServer(token string, d Dispatcher) *Server { return &Server{token: token, dispatcher: d} }
func NewServerWithOAuth(legacyToken string, d Dispatcher, validator TokenValidator, audience string) *Server {
	metadataURL := ""
	if u, err := url.Parse(audience); err == nil && u.Scheme != "" && u.Host != "" {
		metadataURL = u.Scheme + "://" + u.Host + "/.well-known/oauth-protected-resource" + strings.TrimRight(u.EscapedPath(), "/")
	}
	return &Server{token: legacyToken, dispatcher: d, validator: validator, audience: audience, metadataURL: metadataURL}
}
func (s *Server) authorizeRequest(r *http.Request) ([]string, bool) {
	if authorized(r, s.token) {
		return allScopes(), true
	}
	header := r.Header.Get("Authorization")
	if s.validator == nil || !strings.HasPrefix(header, "Bearer ") {
		return nil, false
	}
	return s.validator.ValidateAccessToken(strings.TrimPrefix(header, "Bearer "), s.audience)
}
func allScopes() []string {
	return []string{"phone:read", "apps:read", "apps:control", "apps:install", "apps:manage", "apps:export", "screen:read", "screen:capture", "ui:inspect", "ui:control", "notifications:read", "files:read", "files:write", "files:manage", "media:read", "media:play", "media:manage", "sms:read", "sms:send", "calls:read", "contacts:read", "contacts:write", "browser:control"}
}
func requiredScope(tool string) string {
	switch tool {
	case "get_device_info":
		return "phone:read"
	case "list_apps", "get_app_info":
		return "apps:read"
	case "export_app_apk":
		return "apps:export"
	case "open_app":
		return "apps:control"
	case "install_app":
		return "apps:install"
	case "uninstall_app":
		return "apps:manage"
	case "read_page":
		return "screen:read"
	case "get_screen_state", "wait_for_element":
		return "ui:inspect"
	case "take_screenshot", "wait_for_screen_change":
		return "screen:capture"
	case "get_notifications", "wait_for_notification":
		return "notifications:read"
	case "list_files", "read_file", "browse_storage", "download_file":
		return "files:read"
	case "upload_file":
		return "files:write"
	case "move_file":
		return "files:manage"
	case "list_media", "open_media":
		return "media:read"
	case "play_music":
		return "media:play"
	case "create_music_playlist":
		return "media:manage"
	case "search_sms":
		return "sms:read"
	case "send_sms":
		return "sms:send"
	case "list_call_logs":
		return "calls:read"
	case "search_contacts", "get_contact":
		return "contacts:read"
	case "save_contact", "edit_contact", "delete_contact":
		return "contacts:write"
	case "open_url":
		return "browser:control"
	case "tap", "type_text", "swipe", "long_press", "press_back", "press_home", "click_element", "focus_element", "set_element_text", "scroll":
		return "ui:control"
	case "create_file", "write_file", "delete_file", "rename_file", "create_directory":
		return "files:write"
	default:
		return ""
	}
}
func hasScope(scopes []string, required string) bool {
	if required == "" {
		return false
	}
	for _, scope := range scopes {
		if scope == required {
			return true
		}
	}
	return false
}
func toolsForScopes(scopes []string) []map[string]any {
	all := tools()
	visible := make([]map[string]any, 0, len(all))
	for _, tool := range all {
		name, _ := tool["name"].(string)
		if hasScope(scopes, requiredScope(name)) {
			visible = append(visible, tool)
		}
	}
	return visible
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("/mcp", s.handleMCP)
	return mux
}
func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	scopes, authenticated := s.authorizeRequest(r)
	if !authenticated {
		w.Header().Set("WWW-Authenticate", "Bearer resource_metadata=\""+s.metadataURL+"\", scope=\"phone:read apps:read apps:control apps:install apps:manage apps:export screen:read screen:capture ui:inspect ui:control notifications:read files:read files:write files:manage media:read media:play media:manage sms:read sms:send calls:read contacts:read contacts:write browser:control\"")
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req rpcRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeRPC(w, nil, nil, -32700, "parse error")
		return
	}
	if req.JSONRPC != "2.0" {
		writeRPC(w, req.ID, nil, -32600, "invalid request")
		return
	}
	if len(req.ID) == 0 || string(req.ID) == "null" {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	switch req.Method {
	case "initialize":
		protocolVersion := "2025-03-26"
		if requested, ok := req.Params["protocolVersion"].(string); ok && (requested == "2025-11-25" || requested == "2025-06-18" || requested == "2025-03-26") {
			protocolVersion = requested
		}
		writeRPC(w, req.ID, map[string]any{"protocolVersion": protocolVersion, "capabilities": map[string]any{"tools": map[string]any{"listChanged": false}}, "serverInfo": map[string]any{"name": "momken-phone-agent", "version": "0.2.0"}, "instructions": "Android phone agent. Use OAuth scopes granted by the owner. Device owner selects persistent read_only or full_control mode in the companion app. Full control enables supported interactions; Android system consent dialogs (for example MediaProjection and package installer) remain mandatory."}, 0, "")
	case "ping":
		writeRPC(w, req.ID, map[string]any{}, 0, "")
	case "tools/list":
		writeRPC(w, req.ID, map[string]any{"tools": toolsForScopes(scopes)}, 0, "")
	case "tools/call":
		name, _ := req.Params["name"].(string)
		args, _ := req.Params["arguments"].(map[string]any)
		required := requiredScope(name)
		if required == "" {
			writeRPC(w, req.ID, nil, -32602, "unknown tool")
			return
		}
		if !hasScope(scopes, required) {
			writeRPC(w, req.ID, nil, -32003, "insufficient_scope: "+required)
			return
		}
		if name == "" || s.dispatcher == nil {
			writeRPC(w, req.ID, nil, -32602, "phone agent unavailable")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 28*time.Second)
		defer cancel()
		result, err := s.dispatcher.Dispatch(ctx, name, args)
		if err != nil {
			writeRPC(w, req.ID, nil, -32000, err.Error())
			return
		}
		if name == "take_screenshot" || name == "wait_for_screen_change" {
			encoded, _ := result.(string)
			if raw, decodeErr := base64.StdEncoding.DecodeString(encoded); decodeErr == nil {
				writeRPC(w, req.ID, map[string]any{"content": []any{map[string]any{"type": "image", "data": base64.StdEncoding.EncodeToString(raw), "mimeType": "image/jpeg"}}, "isError": false}, 0, "")
				return
			}
		}
		writeRPC(w, req.ID, map[string]any{"content": []any{map[string]any{"type": "text", "text": fmt.Sprint(result)}}, "isError": false}, 0, "")
	default:
		writeRPC(w, req.ID, nil, -32601, "method not found")
	}
}
func authorized(r *http.Request, token string) bool {
	if token == "" {
		return false
	}
	return r.Header.Get("Authorization") == "Bearer "+token
}
func writeRPC(w http.ResponseWriter, id json.RawMessage, result any, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]any{"jsonrpc": "2.0", "id": id}
	if code != 0 {
		response["error"] = map[string]any{"code": code, "message": message}
	} else {
		response["result"] = result
	}
	_ = json.NewEncoder(w).Encode(response)
}
func tools() []map[string]any {
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	return []map[string]any{
		{"name": "open_url", "description": "Open a URL in the Android default browser.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"url": str("HTTPS URL to open")}, "required": []string{"url"}}},
		{"name": "read_page", "description": "Read visible text from the active Android screen using Accessibility permission.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}},
		{"name": "get_screen_state", "description": "Read a structured snapshot of the active screen: visible labels, node classes, bounds, and interaction flags. May contain private on-screen data; available in read_only or full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}},
		{"name": "swipe", "description": "Perform a swipe gesture between screen coordinates. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"x1": map[string]any{"type": "integer", "minimum": 0}, "y1": map[string]any{"type": "integer", "minimum": 0}, "x2": map[string]any{"type": "integer", "minimum": 0}, "y2": map[string]any{"type": "integer", "minimum": 0}, "durationMs": map[string]any{"type": "integer", "minimum": 100, "maximum": 2000}}, "required": []string{"x1", "y1", "x2", "y2"}, "additionalProperties": false}},
		{"name": "long_press", "description": "Long-press a screen coordinate. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "integer", "minimum": 0}, "y": map[string]any{"type": "integer", "minimum": 0}, "durationMs": map[string]any{"type": "integer", "minimum": 500, "maximum": 3000}}, "required": []string{"x", "y"}, "additionalProperties": false}},
		{"name": "press_back", "description": "Invoke Android's system Back action. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}},
		{"name": "press_home", "description": "Invoke Android's system Home action. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}},
		{"name": "take_screenshot", "description": "Capture the current phone screen. Requires an active Android MediaProjection session, approved once by the device owner.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}},
		{"name": "get_notifications", "description": "Read recent notifications after the user grants notification access.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}},
		{"name": "get_device_info", "description": "Read basic Android device model and OS version. Does not access personal data.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}},
		{"name": "get_app_info", "description": "Read an installed app's label, package, version, install/update timestamps, enabled/system status and launch availability.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"packageName": str("Installed Android package name")}, "required": []string{"packageName"}, "additionalProperties": false}},
		{"name": "wait_for_element", "description": "Wait up to 20 seconds for a visible UI element to appear, then return its text, resource ID, interaction flags and screen bounds. Requires Accessibility; read-only.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"selector": map[string]any{"type": "string", "enum": []string{"text", "description", "view_id"}}, "value": str("Visible text, content description or resource ID"), "timeoutMs": map[string]any{"type": "integer", "minimum": 250, "maximum": 20000}}, "required": []string{"selector", "value"}, "additionalProperties": false}},
		{"name": "wait_for_screen_change", "description": "Wait for a visual change in the MediaProjection screenshot stream and return the changed frame as JPEG. Requires an active, owner-approved screen capture session.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"timeoutMs": map[string]any{"type": "integer", "minimum": 500, "maximum": 20000}}, "additionalProperties": false}},
		{"name": "list_files", "description": "List files in the folder the phone owner explicitly selected in the Android app.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}},
		{"name": "read_file", "description": "Read a named file inside the folder the phone owner selected in the Android app.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("Exact file name in the selected folder")}, "required": []string{"name"}}},
		{"name": "tap", "description": "Tap a screen coordinate. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "integer"}, "y": map[string]any{"type": "integer"}}, "required": []string{"x", "y"}}},
		{"name": "type_text", "description": "Type text into the focused field. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"text": str("Text to type")}, "required": []string{"text"}}},
		{"name": "list_apps", "description": "List installed Android apps and package names.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}},
		{"name": "open_app", "description": "Launch an installed Android app by package name.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"packageName": str("Android package name")}, "required": []string{"packageName"}, "additionalProperties": false}},
		{"name": "install_app", "description": "Download an APK from the Momken test domain and post a notification that opens the Android system installer. Android user confirmation is required.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"apkUrl": str("HTTPS APK URL hosted on dev.phone.momken.com")}, "required": []string{"apkUrl"}, "additionalProperties": false}},
		{"name": "uninstall_app", "description": "Open the Android system uninstall confirmation for a non-system app. Android user confirmation is required.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"packageName": str("Installed app package name")}, "required": []string{"packageName"}, "additionalProperties": false}},
		{"name": "click_element", "description": "Click a visible UI element by text, content description, or Android view ID using Accessibility. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"selector": map[string]any{"type": "string", "enum": []string{"text", "description", "view_id"}}, "value": str("Text, description, or resource ID to match")}, "required": []string{"selector", "value"}, "additionalProperties": false}},
		{"name": "focus_element", "description": "Focus a visible UI element by text, description, or view ID. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"selector": map[string]any{"type": "string", "enum": []string{"text", "description", "view_id"}}, "value": str("Element selector value")}, "required": []string{"selector", "value"}, "additionalProperties": false}},
		{"name": "set_element_text", "description": "Set text on a matched editable UI element. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"selector": map[string]any{"type": "string", "enum": []string{"text", "description", "view_id"}}, "value": str("Element selector value"), "text": str("Text to enter")}, "required": []string{"selector", "value", "text"}, "additionalProperties": false}},
		{"name": "scroll", "description": "Scroll the first visible scrollable container up or down. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"direction": map[string]any{"type": "string", "enum": []string{"up", "down"}}}, "required": []string{"direction"}, "additionalProperties": false}},
		{"name": "create_file", "description": "Create a file inside the folder selected by the phone owner. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("File name without path separators"), "mimeType": str("MIME type, defaults to text/plain")}, "required": []string{"name"}, "additionalProperties": false}},
		{"name": "write_file", "description": "Write up to 1 MB of text to an existing file in the selected folder. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("File name in selected folder"), "content": str("UTF-8 file content, up to 1 MB")}, "required": []string{"name", "content"}, "additionalProperties": false}},
		{"name": "delete_file", "description": "Delete a file (not a directory) from the selected folder. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("File name in selected folder")}, "required": []string{"name"}, "additionalProperties": false}},
		{"name": "rename_file", "description": "Rename a file inside the selected folder. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("Existing file name"), "newName": str("New file name")}, "required": []string{"name", "newName"}, "additionalProperties": false}},
		{"name": "create_directory", "description": "Create a subdirectory inside the selected folder. Requires full_control mode.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("Directory name without path separators")}, "required": []string{"name"}, "additionalProperties": false}},
		{"name": "browse_storage", "description": "Browse a folder below the storage root explicitly selected by the phone owner, including an SD card or USB drive selected through Android's folder picker.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"path": str("Relative folder path; empty for the selected root")}, "additionalProperties": false}},
		{"name": "upload_file", "description": "Upload a Base64 file up to 640 KB into the owner-selected folder. Existing files are never overwritten.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("File name without path separators"), "contentBase64": str("Base64-encoded file content, maximum 640 KB")}, "required": []string{"name", "contentBase64"}, "additionalProperties": false}},
		{"name": "download_file", "description": "Download a file from the selected folder as Base64, up to 640 KB.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("Exact file name in selected folder")}, "required": []string{"name"}, "additionalProperties": false}},
		{"name": "move_file", "description": "Move a file from the selected root into a relative destination folder. Directories are not moved.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("File name in selected root"), "destinationPath": str("Relative destination folder")}, "required": []string{"name", "destinationPath"}, "additionalProperties": false}},
		{"name": "list_media", "description": "Search photos, videos or music indexed by Android MediaStore. Requires the corresponding Android media permission.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"mediaType": map[string]any{"type": "string", "enum": []string{"photos", "videos", "music"}}, "query": str("Optional name search"), "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 100}}, "required": []string{"mediaType"}, "additionalProperties": false}},
		{"name": "open_media", "description": "Open a photo or video in an Android viewer by MediaStore ID.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"mediaType": map[string]any{"type": "string", "enum": []string{"photos", "videos"}}, "id": map[string]any{"type": "integer", "minimum": 1}}, "required": []string{"mediaType", "id"}, "additionalProperties": false}},
		{"name": "play_music", "description": "Open an audio track in the Android music player by MediaStore ID; the owner controls playback.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"id": map[string]any{"type": "integer", "minimum": 1}}, "required": []string{"id"}, "additionalProperties": false}},
		{"name": "search_sms", "description": "Search recent SMS messages by sender or message text. Requires Android READ_SMS permission.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"query": str("Search text; empty returns recent messages"), "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 100}}, "additionalProperties": false}},
		{"name": "send_sms", "description": "Open the Android SMS composer with recipient and draft text. The phone owner must review and tap Send; this tool never sends silently.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"phoneNumber": str("Recipient phone number"), "message": str("SMS body")}, "required": []string{"phoneNumber", "message"}, "additionalProperties": false}},
		{"name": "list_call_logs", "description": "Search recent call history by phone number or contact name. Requires Android READ_CALL_LOG permission.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"query": str("Search text; empty returns recent calls"), "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 100}}, "additionalProperties": false}},
		{"name": "search_contacts", "description": "Search contacts by display name or phone number. Requires Android READ_CONTACTS permission.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"query": str("Name or phone number"), "limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 100}}, "additionalProperties": false}},
		{"name": "get_contact", "description": "Read phone numbers and email addresses for one contact. Requires Android READ_CONTACTS permission.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"contactId": map[string]any{"type": "integer", "minimum": 1}}, "required": []string{"contactId"}, "additionalProperties": false}},
		{"name": "save_contact", "description": "Open the Android Contacts editor prefilled with a new contact. The phone owner must review and tap Save.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"displayName": str("Contact display name"), "phoneNumber": str("Phone number"), "email": str("Email address")}, "required": []string{"displayName"}, "additionalProperties": false}},
		{"name": "export_app_apk", "description": "Copy an installed app's APK into the folder selected by the phone owner for backup. System APK export depends on Android storage restrictions.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"packageName": str("Installed Android package name")}, "required": []string{"packageName"}, "additionalProperties": false}},
		{"name": "wait_for_notification", "description": "Wait for a new phone notification and return it immediately when posted, up to 20 seconds. Requires Notification Access.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"since": map[string]any{"type": "integer", "minimum": 0}, "timeoutMs": map[string]any{"type": "integer", "minimum": 500, "maximum": 20000}}, "additionalProperties": false}},
		{"name": "create_music_playlist", "description": "Create an Android MediaStore playlist from selected audio IDs and open it in a compatible music player.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"name": str("Playlist name"), "trackIds": map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 1}, "minItems": 1, "maxItems": 100}}, "required": []string{"name", "trackIds"}, "additionalProperties": false}},
		{"name": "edit_contact", "description": "Open the Android Contacts editor for an existing contact; the owner must review and save changes.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"contactId": map[string]any{"type": "integer", "minimum": 1}}, "required": []string{"contactId"}, "additionalProperties": false}},
		{"name": "delete_contact", "description": "Open Android's contact deletion confirmation; the owner must confirm the deletion.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"contactId": map[string]any{"type": "integer", "minimum": 1}}, "required": []string{"contactId"}, "additionalProperties": false}},
	}
}

var ErrUnavailable = errors.New("phone agent is not connected")
var _ = strings.TrimSpace
