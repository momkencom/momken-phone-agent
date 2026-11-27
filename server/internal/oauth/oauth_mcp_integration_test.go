package oauth

import (
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"momken-phone-agent/server/internal/mcp"
)

func TestOAuthIdentitySessionCanCallMCPProfileEndToEnd(t *testing.T) {
	dsn := os.Getenv("MOMKEN_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MOMKEN_TEST_DATABASE_URL is not configured")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}

	issuer := "https://phone-agent-e2e.invalid"
	resource := issuer + "/mcp"
	service := New(db, Config{Issuer: issuer, Resource: resource})
	if err := service.Migrate(); err != nil {
		t.Fatal(err)
	}

	redirect := "http://127.0.0.1:43221/callback"
	registration := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(`{"client_name":"MCP E2E integration test","redirect_uris":["http://127.0.0.1:43221/callback"],"grant_types":["authorization_code","refresh_token"],"response_types":["code"],"token_endpoint_auth_method":"none","scope":"phone:read offline_access"}`))
	registration.Header.Set("Content-Type", "application/json")
	registrationResponse := httptest.NewRecorder()
	service.Handler().ServeHTTP(registrationResponse, registration)
	if registrationResponse.Code != http.StatusCreated {
		t.Fatalf("DCR failed: status=%d body=%s", registrationResponse.Code, registrationResponse.Body.String())
	}
	var client struct {
		ClientID string `json:"client_id"`
	}
	if err := json.Unmarshal(registrationResponse.Body.Bytes(), &client); err != nil || client.ClientID == "" {
		t.Fatalf("invalid DCR response: %v %s", err, registrationResponse.Body.String())
	}
	defer db.Exec(`DELETE FROM phone_oauth_clients WHERE client_id=$1`, client.ClientID)

	identitySubject := "e2e-momken-identity-subject"
	sessionValue := "e2e-browser-session-" + client.ClientID
	if _, err := db.Exec(`INSERT INTO phone_oauth_sessions(session_hash,subject,expires_at) VALUES($1,$2,now()+interval '1 hour')`, hashToken(sessionValue), identitySubject); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(`DELETE FROM phone_oauth_sessions WHERE session_hash=$1`, hashToken(sessionValue))

	verifier := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFG"
	digest := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(digest[:])
	query := url.Values{
		"response_type": {"code"}, "client_id": {client.ClientID}, "redirect_uri": {redirect},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "resource": {resource},
		"scope": {"phone:read offline_access"}, "state": {"e2e-state"},
	}
	authorize := httptest.NewRequest(http.MethodGet, "/oauth/authorize?"+query.Encode(), nil)
	authorize.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sessionValue})
	authorizeResponse := httptest.NewRecorder()
	service.Handler().ServeHTTP(authorizeResponse, authorize)
	if authorizeResponse.Code != http.StatusOK {
		t.Fatalf("authorize page failed: status=%d body=%s", authorizeResponse.Code, authorizeResponse.Body.String())
	}
	csrf := extractHiddenValue(authorizeResponse.Body.String(), "csrf")
	if csrf == "" {
		t.Fatal("authorization consent did not provide CSRF token")
	}
	consent := httptest.NewRequest(http.MethodPost, "/oauth/authorize", strings.NewReader(url.Values{"csrf": {csrf}, "decision": {"approve"}}.Encode()))
	consent.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	consentResponse := httptest.NewRecorder()
	service.Handler().ServeHTTP(consentResponse, consent)
	if consentResponse.Code != http.StatusSeeOther {
		t.Fatalf("consent failed: status=%d body=%s", consentResponse.Code, consentResponse.Body.String())
	}
	callback, err := url.Parse(consentResponse.Header().Get("Location"))
	if err != nil || callback.Query().Get("iss") != issuer || callback.Query().Get("state") != "e2e-state" {
		t.Fatalf("invalid authorization callback: %v %q", err, consentResponse.Header().Get("Location"))
	}
	code := callback.Query().Get("code")
	if code == "" {
		t.Fatal("authorization callback did not include a code")
	}

	tokenRequest := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(url.Values{
		"grant_type": {"authorization_code"}, "client_id": {client.ClientID}, "redirect_uri": {redirect},
		"code": {code}, "code_verifier": {verifier}, "resource": {resource},
	}.Encode()))
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokenResponse := httptest.NewRecorder()
	service.Handler().ServeHTTP(tokenResponse, tokenRequest)
	if tokenResponse.Code != http.StatusOK {
		t.Fatalf("token exchange failed: status=%d body=%s", tokenResponse.Code, tokenResponse.Body.String())
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(tokenResponse.Body.Bytes(), &tokens); err != nil || tokens.AccessToken == "" {
		t.Fatalf("invalid token response: %v %s", err, tokenResponse.Body.String())
	}

	mcpServer := mcp.NewServerWithOAuth("", nil, service, resource)
	toolCall := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_profile","arguments":{}}}`))
	toolCall.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	toolCallResponse := httptest.NewRecorder()
	mcpServer.Handler().ServeHTTP(toolCallResponse, toolCall)
	var result struct {
		Result struct {
			StructuredContent map[string]any `json:"structuredContent"`
			IsError           bool           `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal(toolCallResponse.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode MCP tool result: %v %s", err, toolCallResponse.Body.String())
	}
	if toolCallResponse.Code != http.StatusOK || result.Result.IsError || result.Result.StructuredContent["id"] != identitySubject {
		t.Fatalf("MCP profile call did not preserve Momken Identity subject: status=%d body=%s", toolCallResponse.Code, toolCallResponse.Body.String())
	}
}
