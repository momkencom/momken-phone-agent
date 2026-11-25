package relay

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDevicePollReceivesQueuedCommandAndResultReturnsToMCP(t *testing.T) {
	r := New("device-secret")
	done := make(chan error, 1)
	go func() {
		value, err := r.Dispatch(context.Background(), "open_url", map[string]any{"url": "https://example.com"})
		if err == nil && value != "opened" {
			done <- errUnexpected(value)
		} else {
			done <- err
		}
	}()
	var task Task
	select {
	case task = <-r.queue:
	case <-time.After(time.Second):
		t.Fatal("no task queued")
	}
	req := httptest.NewRequest("POST", "/agent/result", strings.NewReader(`{"id":"`+task.ID+`","result":"opened"}`))
	req.Header.Set("Authorization", "Bearer device-secret")
	rec := httptest.NewRecorder()
	r.Handler().ServeHTTP(rec, req)
	if rec.Code != 204 {
		t.Fatalf("result status=%d", rec.Code)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("dispatch did not receive result")
	}
}
func errUnexpected(v any) error { return &unexpectedValue{value: v} }

type unexpectedValue struct{ value any }

func (e *unexpectedValue) Error() string { return "unexpected result" }

func TestDevicePollUpdatesLastSeenBeforeWaitingForCommand(t *testing.T) {
	r := New("device-secret")
	r.lastSeen = time.Now().Add(-time.Minute)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	poll := httptest.NewRequest("GET", "/agent/next", nil).WithContext(ctx)
	poll.Header.Set("Authorization", "Bearer device-secret")
	pollResponse := httptest.NewRecorder()
	r.Handler().ServeHTTP(pollResponse, poll)

	status := httptest.NewRequest("GET", "/agent/status", nil)
	status.Header.Set("Authorization", "Bearer device-secret")
	statusResponse := httptest.NewRecorder()
	r.Handler().ServeHTTP(statusResponse, status)
	if statusResponse.Code != 200 {
		t.Fatalf("status code=%d", statusResponse.Code)
	}
	var got struct {
		Connected bool      `json:"connected"`
		LastSeen  time.Time `json:"lastSeen"`
	}
	if err := json.NewDecoder(statusResponse.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if !got.Connected {
		t.Fatalf("expected active poll to mark device connected, got lastSeen=%s", got.LastSeen)
	}
	if time.Since(got.LastSeen) > 2*time.Second {
		t.Fatalf("expected fresh lastSeen, got %s", got.LastSeen)
	}
}

func TestDeviceTokensCanBeAddedAndRevokedIndependently(t *testing.T) {
	r := New("legacy-secret")
	token := "device-specific-secret-with-more-than-32-characters"
	r.AddDeviceToken(token)
	handler := r.Handler()
	req := httptest.NewRequest("GET", "/agent/status", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected device token to authenticate, got %d", rec.Code)
	}
	r.RemoveDeviceToken(token)
	req = httptest.NewRequest("GET", "/agent/status", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected revoked token to be rejected, got %d", rec.Code)
	}
}
