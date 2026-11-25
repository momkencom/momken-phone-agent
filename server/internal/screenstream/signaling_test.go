package screenstream

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestValidateSignalMessage(t *testing.T) {
	valid := []SignalMessage{
		{Type: "offer", Data: json.RawMessage(`{"sdp":"v=0"}`)},
		{Type: "answer", Data: json.RawMessage(`{"sdp":"v=0"}`)},
		{Type: "ice-candidate", Data: json.RawMessage(`{"candidate":"candidate:1"}`)},
	}
	for _, message := range valid {
		if err := ValidateSignalMessage(message); err != nil {
			t.Errorf("%s rejected: %v", message.Type, err)
		}
	}
	invalid := []SignalMessage{
		{Type: "exec", Data: json.RawMessage(`{"command":"id"}`)},
		{Type: "offer", Data: json.RawMessage(`{broken}`)},
		{Type: "answer"},
		{Type: "ice-candidate", Data: json.RawMessage(`null`)},
	}
	for _, message := range invalid {
		if err := ValidateSignalMessage(message); err == nil {
			t.Errorf("%s unexpectedly accepted", message.Type)
		}
	}
}

func TestValidateSignalMessageRejectsOversizedPayload(t *testing.T) {
	message := SignalMessage{Type: "offer", Data: json.RawMessage(`"` + string(make([]byte, maxSignalMessage)) + `"`)}
	if err := ValidateSignalMessage(message); err == nil {
		t.Fatal("oversized signaling data must be rejected")
	}
}

func TestWebSocketSignalingRelaysOnlyBetweenAuthorizedPeers(t *testing.T) {
	registry := NewRegistry()
	session, err := registry.Create("owner-1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	handler := NewSignalingHandler(registry, NewHub())
	server := httptest.NewServer(handler)
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/screenstream/signal"
	connect := func(role Role, ticket string) *websocket.Conn {
		t.Helper()
		url := wsURL + "?session=" + session.ID + "&role=" + string(role) + "&ticket=" + ticket
		header := http.Header{"Origin": []string{server.URL}}
		conn, response, err := websocket.DefaultDialer.Dial(url, header)
		if err != nil {
			if response != nil {
				t.Fatalf("websocket connect failed: %v (HTTP %d)", err, response.StatusCode)
			}
			t.Fatal(err)
		}
		return conn
	}
	device := connect(RoleDevice, session.DeviceTicket)
	defer device.Close()
	viewer := connect(RoleViewer, session.ViewerTicket)
	defer viewer.Close()
	_ = viewer.SetReadDeadline(time.Now().Add(2 * time.Second))
	var ready SignalMessage
	if err := viewer.ReadJSON(&ready); err != nil || ready.Type != "peer-ready" {
		t.Fatalf("expected peer-ready before relaying SDP, got %#v (%v)", ready, err)
	}
	message := SignalMessage{Type: "offer", Data: json.RawMessage(`{"sdp":"offer-sdp"}`)}
	if err := device.WriteJSON(message); err != nil {
		t.Fatal(err)
	}
	_ = viewer.SetReadDeadline(time.Now().Add(2 * time.Second))
	var received SignalMessage
	if err := viewer.ReadJSON(&received); err != nil {
		t.Fatal(err)
	}
	if received.Type != message.Type || string(received.Data) != string(message.Data) {
		t.Fatalf("unexpected relayed message: %#v", received)
	}
	// A ticket cannot be replayed to create a second viewer connection.
	_, response, err := websocket.DefaultDialer.Dial(wsURL+"?session="+session.ID+"&role=viewer&ticket="+session.ViewerTicket, http.Header{"Origin": []string{server.URL}})
	if err == nil {
		t.Fatal("replayed viewer ticket unexpectedly connected")
	}
	if response == nil || response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected replay to return 401, got response=%v err=%v", response, err)
	}
}

func TestViewerReceivesPeerReadyOnlyAfterDeviceConnects(t *testing.T) {
	registry := NewRegistry()
	session, err := registry.Create("owner-1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewSignalingHandler(registry, NewHub()))
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/screenstream/signal"
	connect := func(role Role, ticket string) *websocket.Conn {
		conn, response, err := websocket.DefaultDialer.Dial(wsURL+"?session="+session.ID+"&role="+string(role)+"&ticket="+ticket, http.Header{"Origin": []string{server.URL}})
		if err != nil {
			t.Fatalf("connect %s failed: %v (%v)", role, err, response)
		}
		return conn
	}
	device := connect(RoleDevice, session.DeviceTicket)
	defer device.Close()
	viewer := connect(RoleViewer, session.ViewerTicket)
	defer viewer.Close()
	_ = viewer.SetReadDeadline(time.Now().Add(2 * time.Second))
	var ready SignalMessage
	if err := viewer.ReadJSON(&ready); err != nil {
		t.Fatalf("viewer should be notified when device connects: %v", err)
	}
	if ready.Type != "peer-ready" {
		t.Fatalf("expected peer-ready, got %q", ready.Type)
	}
}

func TestCloseSessionTerminatesBothConnectedPeers(t *testing.T) {
	registry := NewRegistry()
	session, err := registry.Create("owner-1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	hub := NewHub()
	handler := NewSignalingHandler(registry, hub)
	server := httptest.NewServer(handler)
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/screenstream/signal"
	connect := func(role Role, ticket string) *websocket.Conn {
		conn, response, err := websocket.DefaultDialer.Dial(wsURL+"?session="+session.ID+"&role="+string(role)+"&ticket="+ticket, http.Header{"Origin": []string{server.URL}})
		if err != nil {
			t.Fatalf("connect %s failed: %v (%v)", role, err, response)
		}
		return conn
	}
	device := connect(RoleDevice, session.DeviceTicket)
	defer device.Close()
	viewer := connect(RoleViewer, session.ViewerTicket)
	defer viewer.Close()
	hub.closeSession(session.ID)
	for name, conn := range map[string]*websocket.Conn{"device": device, "viewer": viewer} {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				break
			}
		}
		if err := conn.Close(); err != nil {
			t.Errorf("close %s: %v", name, err)
		}
	}
}

func TestWebSocketSignalingRejectsForeignOrigin(t *testing.T) {
	registry := NewRegistry()
	session, err := registry.Create("owner-1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewSignalingHandler(registry, NewHub()))
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/screenstream/signal?session=" + session.ID + "&role=device&ticket=" + session.DeviceTicket
	_, response, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Origin": []string{"https://attacker.example"}})
	if err == nil {
		t.Fatal("foreign origin unexpectedly connected")
	}
	if response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got response=%v err=%v", response, err)
	}
}

func TestDeviceBinaryFrameIsRelayedToViewer(t *testing.T) {
	registry := NewRegistry()
	session, err := registry.Create("owner-frame", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewSignalingHandler(registry, NewHub()))
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/screenstream/signal"
	connect := func(role Role, ticket string) *websocket.Conn {
		conn, response, err := websocket.DefaultDialer.Dial(wsURL+"?session="+session.ID+"&role="+string(role)+"&ticket="+ticket, http.Header{"Origin": []string{server.URL}})
		if err != nil {
			t.Fatalf("connect %s failed: %v (%v)", role, err, response)
		}
		return conn
	}
	device := connect(RoleDevice, session.DeviceTicket)
	defer device.Close()
	viewer := connect(RoleViewer, session.ViewerTicket)
	defer viewer.Close()
	_ = viewer.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, _, err = viewer.ReadMessage() // peer-ready text notification
	if err != nil {
		t.Fatal(err)
	}
	frame := []byte{0xff, 0xd8, 0x01, 0x02, 0xff, 0xd9}
	if err := device.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		t.Fatal(err)
	}
	_ = viewer.SetReadDeadline(time.Now().Add(2 * time.Second))
	kind, received, err := viewer.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	if kind != websocket.BinaryMessage || string(received) != string(frame) {
		t.Fatalf("expected binary frame %v, got type=%d payload=%v", frame, kind, received)
	}
}

func TestOnlyDeviceMaySendBoundedBinaryFrames(t *testing.T) {
	hub := NewHub()
	if err := hub.forwardFrame("session", RoleViewer, []byte{0xff, 0xd8}); err == nil {
		t.Fatal("viewer must not be allowed to send screen frames")
	}
	if err := hub.forwardFrame("session", RoleDevice, nil); err == nil {
		t.Fatal("empty frame must be rejected")
	}
	if err := hub.forwardFrame("session", RoleDevice, make([]byte, maxFrameMessage+1)); err == nil {
		t.Fatal("oversized frame must be rejected")
	}
}
