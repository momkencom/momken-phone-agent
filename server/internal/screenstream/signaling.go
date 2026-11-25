package screenstream

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const maxSignalMessage = 256 << 10
const maxFrameMessage = 2 << 20

var ErrInvalidSignal = errors.New("unsupported or invalid signaling message")

type SignalMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

func ValidateSignalMessage(message SignalMessage) error {
	switch message.Type {
	case "offer", "answer", "ice-candidate":
	default:
		return ErrInvalidSignal
	}
	if len(message.Data) == 0 || len(message.Data) > maxSignalMessage || !json.Valid(message.Data) || message.Data[0] != '{' {
		return ErrInvalidSignal
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(message.Data, &object); err != nil || len(object) == 0 {
		return ErrInvalidSignal
	}
	return nil
}

type peer struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (p *peer) write(message SignalMessage) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.conn.WriteJSON(message)
}

func (p *peer) writeFrame(frame []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.conn.WriteMessage(websocket.BinaryMessage, frame)
}

type Hub struct {
	mu    sync.RWMutex
	peers map[string]map[Role]*peer
}

func NewHub() *Hub { return &Hub{peers: make(map[string]map[Role]*peer)} }

func (h *Hub) register(sessionID string, role Role, conn *websocket.Conn) *peer {
	p := &peer{conn: conn}
	h.mu.Lock()
	if h.peers[sessionID] == nil {
		h.peers[sessionID] = make(map[Role]*peer)
	}
	previous := h.peers[sessionID][role]
	h.peers[sessionID][role] = p
	h.mu.Unlock()
	if previous != nil {
		_ = previous.conn.Close()
	}
	return p
}

func (h *Hub) closeSession(sessionID string) {
	h.mu.Lock()
	room := h.peers[sessionID]
	delete(h.peers, sessionID)
	h.mu.Unlock()
	for _, connected := range room {
		_ = connected.conn.Close()
	}
}

func (h *Hub) notifyViewerReady(sessionID string) {
	h.mu.RLock()
	room := h.peers[sessionID]
	var viewer, device *peer
	if room != nil {
		viewer = room[RoleViewer]
		device = room[RoleDevice]
	}
	h.mu.RUnlock()
	if viewer != nil && device != nil {
		_ = viewer.write(SignalMessage{Type: "peer-ready", Data: json.RawMessage(`{}`)})
	}
}

func (h *Hub) unregister(sessionID string, role Role, current *peer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	room := h.peers[sessionID]
	if room == nil || room[role] != current {
		return
	}
	delete(room, role)
	if len(room) == 0 {
		delete(h.peers, sessionID)
	}
}

func (h *Hub) forwardFrame(sessionID string, sender Role, frame []byte) error {
	if sender != RoleDevice || len(frame) == 0 || len(frame) > maxFrameMessage {
		return ErrInvalidSignal
	}
	h.mu.RLock()
	room := h.peers[sessionID]
	var recipient *peer
	if room != nil {
		recipient = room[RoleViewer]
	}
	h.mu.RUnlock()
	if recipient == nil {
		return nil
	}
	return recipient.writeFrame(frame)
}

func (h *Hub) forward(sessionID string, sender Role, message SignalMessage) error {
	h.mu.RLock()
	room := h.peers[sessionID]
	var recipient *peer
	if room != nil {
		if sender == RoleDevice {
			recipient = room[RoleViewer]
		} else {
			recipient = room[RoleDevice]
		}
	}
	h.mu.RUnlock()
	if recipient == nil {
		return nil
	}
	return recipient.write(message)
}

type SignalingHandler struct {
	registry *Registry
	hub      *Hub
	upgrader websocket.Upgrader
}

func NewSignalingHandler(registry *Registry, hub *Hub) *SignalingHandler {
	return &SignalingHandler{registry: registry, hub: hub, upgrader: websocket.Upgrader{
		ReadBufferSize: 4096, WriteBufferSize: 4096,
		CheckOrigin: sameOrigin,
	}}
}

func sameOrigin(r *http.Request) bool {
	raw := r.Header.Get("Origin")
	if raw == "" {
		return false
	}
	origin, err := url.Parse(raw)
	return err == nil && origin.Host != "" && strings.EqualFold(origin.Host, r.Host) && (origin.Scheme == "https" || origin.Scheme == "http")
}

func (s *SignalingHandler) CloseSession(sessionID string) { s.hub.closeSession(sessionID) }

func (s *SignalingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session"))
	ticket := r.URL.Query().Get("ticket")
	role := Role(r.URL.Query().Get("role"))
	if !sameOrigin(r) {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return
	}
	if sessionID == "" || ticket == "" || (role != RoleDevice && role != RoleViewer) {
		http.Error(w, "invalid session credentials", http.StatusUnauthorized)
		return
	}
	if err := s.registry.Claim(sessionID, role, ticket, time.Now().UTC()); err != nil {
		http.Error(w, "invalid session credentials", http.StatusUnauthorized)
		return
	}
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	current := s.hub.register(sessionID, role, conn)
	s.hub.notifyViewerReady(sessionID)
	pingDone := make(chan struct{})
	go func() {
		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-pingDone:
				return
			case <-ticker.C:
				if err := conn.WriteControl(websocket.PingMessage, []byte("keepalive"), time.Now().Add(5*time.Second)); err != nil {
					return
				}
			}
		}
	}()
	defer func() { close(pingDone); s.hub.unregister(sessionID, role, current); _ = conn.Close() }()
	conn.SetReadLimit(maxFrameMessage)
	_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(90 * time.Second)) })
	conn.SetPingHandler(func(data string) error {
		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		return conn.WriteControl(websocket.PongMessage, []byte(data), time.Now().Add(time.Second))
	})
	for {
		messageType, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}
		switch messageType {
		case websocket.TextMessage:
			var message SignalMessage
			if err := json.Unmarshal(payload, &message); err != nil || ValidateSignalMessage(message) != nil {
				_ = conn.WriteJSON(map[string]string{"type": "error", "message": "invalid signaling message"})
				continue
			}
			if err := s.hub.forward(sessionID, role, message); err != nil {
				return
			}
		case websocket.BinaryMessage:
			if err := s.hub.forwardFrame(sessionID, role, payload); err != nil {
				_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "invalid frame"), time.Now().Add(time.Second))
				return
			}
		default:
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	}
}
