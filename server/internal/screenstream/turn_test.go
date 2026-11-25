package screenstream

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"testing"
	"time"
)

func TestMakeTURNCredentialsUsesCoturnRESTHMACAndOneHourExpiry(t *testing.T) {
	now := time.Unix(1_800_000_000, 0).UTC()
	servers := makeTURNCredentials("shared-secret", "session-123", now)
	if len(servers) != 1 {
		t.Fatalf("expected one TURN server, got %d", len(servers))
	}
	server := servers[0]
	wantUser := fmt.Sprintf("%d:%s", now.Add(time.Hour).Unix(), "session-123")
	if server.Username != wantUser {
		t.Fatalf("username = %q, want %q", server.Username, wantUser)
	}
	mac := hmac.New(sha1.New, []byte("shared-secret"))
	_, _ = mac.Write([]byte(wantUser))
	if server.Credential != base64.StdEncoding.EncodeToString(mac.Sum(nil)) {
		t.Fatal("TURN credential does not match coturn REST HMAC")
	}
	if len(server.URLs) != 3 {
		t.Fatalf("expected UDP/TCP/TLS TURN URLs, got %v", server.URLs)
	}
}

func TestMakeTURNCredentialsDisabledWithoutSecret(t *testing.T) {
	if got := makeTURNCredentials("", "session-123", time.Now()); got != nil {
		t.Fatalf("expected no TURN servers without secret, got %#v", got)
	}
}
