package screenstream

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
	req := httptest.NewRequest(http.MethodPost, "/screenstream/sessions", nil)
	req.Header.Set("Authorization", "Bearer valid-oauth")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", res.Code, res.Body.String())
	}
	var session Session
	if err := json.Unmarshal(res.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if session.ID == "" || session.DeviceTicket == "" || session.ViewerTicket == "" || session.DeviceTicket == session.ViewerTicket {
		t.Fatal("expected distinct session tickets")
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
