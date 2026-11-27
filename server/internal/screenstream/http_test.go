package screenstream

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type ambiguousDeviceAuthenticator struct{}

func (ambiguousDeviceAuthenticator) DeviceIDForToken(string) (string, bool) { return "", false }
func (ambiguousDeviceAuthenticator) LatestActiveDeviceID() (string, bool)   { return "device-new", true }

type fakeDeviceAuthenticator struct{}

func (fakeDeviceAuthenticator) DeviceIDForToken(token string) (string, bool) {
	return "device-1", token == "device-token"
}
func (fakeDeviceAuthenticator) LatestActiveDeviceID() (string, bool) { return "device-1", true }

type fakeValidator struct {
	scopes []string
	valid  bool
}

func (f fakeValidator) ValidateAccessToken(token, audience string) ([]string, bool) {
	return f.scopes, f.valid && token == "valid-oauth" && audience == "https://example.test/mcp"
}

func TestCreateScreenSessionRequiresCaptureScope(t *testing.T) {
	registry := NewRegistry()
	handler := NewHTTPHandler(registry, NewHub(), fakeValidator{scopes: []string{"phone:read"}, valid: true}, "https://example.test/mcp", "legacy")
	req := httptest.NewRequest(http.MethodPost, "/screenstream/sessions", nil)
	req.Header.Set("Authorization", "Bearer valid-oauth")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", res.Code)
	}
}

func TestCreateScreenSessionReturnsDistinctShortLivedTickets(t *testing.T) {
	registry := NewRegistry()
	handler := NewHTTPHandler(registry, NewHub(), fakeValidator{scopes: []string{"screen:capture"}, valid: true}, "https://example.test/mcp", "legacy")
	handler.SetTURNSecret("turn-test-shared-secret")
	req := httptest.NewRequest(http.MethodPost, "/screenstream/sessions", nil)
	req.Header.Set("Authorization", "Bearer valid-oauth")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", res.Code, res.Body.String())
	}
	var session struct {
		ID           string      `json:"sessionId"`
		ViewerTicket string      `json:"viewerTicket"`
		DeviceTicket string      `json:"deviceTicket"`
		ICEServers   []ICEServer `json:"iceServers"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if session.ID == "" || session.ViewerTicket == "" || session.DeviceTicket != "" {
		t.Fatal("browser response must contain only the viewer ticket, never the device ticket")
	}
	if len(session.ICEServers) != 1 || session.ICEServers[0].Username == "" || session.ICEServers[0].Credential == "" {
		t.Fatal("browser response must include signed short-lived TURN credentials")
	}
}

func TestCreateScreenSessionRejectsMalformedJSON(t *testing.T) {
	handler := NewHTTPHandler(NewRegistry(), NewHub(), fakeValidator{scopes: []string{"screen:capture"}, valid: true}, "https://example.test/mcp", "")
	request := httptest.NewRequest(http.MethodPost, "/screenstream/sessions", strings.NewReader(`{"device_id":`))
	request.Header.Set("Authorization", "Bearer valid-oauth")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON should return 400, got %d", result.Code)
	}
}

func TestPairedDeviceCanResolveItsOwnDeviceID(t *testing.T) {
	handler := NewHTTPHandler(NewRegistry(), NewHub(), nil, "", "")
	handler.SetDeviceAuthenticator(fakeDeviceAuthenticator{})
	request := httptest.NewRequest(http.MethodGet, "/screenstream/device", nil)
	request.Header.Set("Authorization", "Bearer device-token")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", result.Code)
	}
	var payload struct {
		DeviceID string `json:"deviceId"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.DeviceID != "device-1" {
		t.Fatalf("unexpected device ID %q", payload.DeviceID)
	}
}

func TestLegacyRelayCredentialResolvesOnlyActivePairedDevice(t *testing.T) {
	handler := NewHTTPHandler(NewRegistry(), NewHub(), nil, "", "")
	handler.SetDeviceAuthenticator(fakeDeviceAuthenticator{})
	handler.SetLegacyDeviceToken("relay-legacy")
	request := httptest.NewRequest(http.MethodGet, "/screenstream/device", nil)
	request.Header.Set("Authorization", "Bearer relay-legacy")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", result.Code)
	}
	var payload struct {
		DeviceID string `json:"deviceId"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.DeviceID != "device-1" {
		t.Fatalf("unexpected device ID %q", payload.DeviceID)
	}
}

func TestLegacyRelayCredentialResolvesMostRecentlyPairedDeviceWhenMultipleDevicesAreActive(t *testing.T) {
	handler := NewHTTPHandler(NewRegistry(), NewHub(), nil, "", "")
	handler.SetDeviceAuthenticator(ambiguousDeviceAuthenticator{})
	handler.SetLegacyDeviceToken("relay-legacy")
	request := httptest.NewRequest(http.MethodGet, "/screenstream/device", nil)
	request.Header.Set("Authorization", "Bearer relay-legacy")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusOK {
		t.Fatalf("expected most recently paired device to resolve, got %d", result.Code)
	}
	var payload struct {
		DeviceID string `json:"deviceId"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.DeviceID != "device-new" {
		t.Fatalf("expected latest device-new, got %q", payload.DeviceID)
	}
}

func TestDeviceIDLookupRejectsInvalidCredential(t *testing.T) {
	handler := NewHTTPHandler(NewRegistry(), NewHub(), nil, "", "")
	handler.SetDeviceAuthenticator(fakeDeviceAuthenticator{})
	request := httptest.NewRequest(http.MethodGet, "/screenstream/device", nil)
	request.Header.Set("Authorization", "Bearer invalid")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", result.Code)
	}
}

func TestPairedDeviceCanFetchItsTicketOnlyOnce(t *testing.T) {
	registry := NewRegistry()
	handler := NewHTTPHandler(registry, NewHub(), fakeValidator{scopes: []string{"screen:capture"}, valid: true}, "https://example.test/mcp", "")
	handler.SetDeviceAuthenticator(fakeDeviceAuthenticator{})
	create := httptest.NewRequest(http.MethodPost, "/screenstream/sessions", strings.NewReader(`{"device_id":"device-1"}`))
	create.Header.Set("Authorization", "Bearer valid-oauth")
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, create)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status %d: %s", created.Code, created.Body.String())
	}
	var response struct {
		ID string `json:"sessionId"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/screenstream/device-ticket", nil)
	request.Header.Set("Authorization", "Bearer device-token")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusOK {
		t.Fatalf("ticket fetch status %d", result.Code)
	}
	var ticket struct {
		ID           string `json:"sessionId"`
		DeviceTicket string `json:"deviceTicket"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &ticket); err != nil {
		t.Fatal(err)
	}
	if ticket.ID != response.ID || ticket.DeviceTicket == "" {
		t.Fatal("expected ticket for the paired device's session")
	}
	again := httptest.NewRecorder()
	handler.ServeHTTP(again, request)
	if again.Code != http.StatusNoContent {
		t.Fatalf("ticket replay should return 204, got %d", again.Code)
	}
}

func TestLegacyTokenCanCreateAndRevokeOnlyItsOwnSession(t *testing.T) {
	registry := NewRegistry()
	handler := NewHTTPHandler(registry, NewHub(), nil, "", "legacy")
	create := httptest.NewRequest(http.MethodPost, "/screenstream/sessions", nil)
	create.Header.Set("Authorization", "Bearer legacy")
	created := httptest.NewRecorder()
	handler.ServeHTTP(created, create)
	if created.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", created.Code)
	}
	var session Session
	if err := json.Unmarshal(created.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	wrong := httptest.NewRequest(http.MethodDelete, "/screenstream/sessions/"+session.ID, nil)
	wrong.Header.Set("Authorization", "Bearer other")
	wrongResult := httptest.NewRecorder()
	handler.ServeHTTP(wrongResult, wrong)
	if wrongResult.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", wrongResult.Code)
	}
	remove := httptest.NewRequest(http.MethodDelete, "/screenstream/sessions/"+session.ID, nil)
	remove.Header.Set("Authorization", "Bearer legacy")
	removed := httptest.NewRecorder()
	handler.ServeHTTP(removed, remove)
	if removed.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", removed.Code, strings.TrimSpace(removed.Body.String()))
	}
}

func TestDeviceTicketIncludesSignedTURNCredentials(t *testing.T) {
	registry := NewRegistry()
	session, err := registry.CreateForDevice("owner", "device-1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHTTPHandler(registry, NewHub(), nil, "", "")
	handler.SetDeviceAuthenticator(fakeDeviceAuthenticator{})
	handler.SetTURNSecret("turn-test-shared-secret")
	request := httptest.NewRequest(http.MethodGet, "/screenstream/device-ticket", nil)
	request.Header.Set("Authorization", "Bearer device-token")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", result.Code, result.Body.String())
	}
	var payload struct {
		SessionID    string      `json:"sessionId"`
		DeviceTicket string      `json:"deviceTicket"`
		ICEServers   []ICEServer `json:"iceServers"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.SessionID != session.ID || payload.DeviceTicket != session.DeviceTicket || len(payload.ICEServers) != 1 || payload.ICEServers[0].Credential == "" {
		t.Fatal("device ticket response must include its own signed TURN credentials")
	}
}
