package screenstream

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

type TokenValidator interface {
	ValidateAccessToken(token, audience string) ([]string, bool)
}

type DeviceAuthenticator interface {
	DeviceIDForToken(token string) (string, bool)
	SingleActiveDeviceID() (string, bool)
}

type HTTPHandler struct {
	registry          *Registry
	signaling         *SignalingHandler
	validator         TokenValidator
	audience          string
	legacyToken       string
	legacyDeviceToken string
	turnSecret        string
	devices           DeviceAuthenticator
}

func NewHTTPHandler(registry *Registry, hub *Hub, validator TokenValidator, audience, legacyToken string) *HTTPHandler {
	return &HTTPHandler{registry: registry, signaling: NewSignalingHandler(registry, hub), validator: validator, audience: audience, legacyToken: legacyToken}
}

func (h *HTTPHandler) SetDeviceAuthenticator(auth DeviceAuthenticator) { h.devices = auth }
func (h *HTTPHandler) SetTURNSecret(secret string)                     { h.turnSecret = secret }
func (h *HTTPHandler) SetLegacyDeviceToken(token string)               { h.legacyDeviceToken = token }

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}

func (h *HTTPHandler) owner(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return "", false
	}
	token := strings.TrimPrefix(header, "Bearer ")
	if token == "" {
		return "", false
	}
	if h.legacyToken != "" && len(token) == len(h.legacyToken) && subtle.ConstantTimeCompare([]byte(token), []byte(h.legacyToken)) == 1 {
		sum := sha256.Sum256([]byte(token))
		return hex.EncodeToString(sum[:]), true
	}
	if h.validator == nil {
		return "", false
	}
	scopes, ok := h.validator.ValidateAccessToken(token, h.audience)
	if !ok {
		return "", false
	}
	for _, scope := range scopes {
		if scope == "screen:capture" {
			sum := sha256.Sum256([]byte(token))
			return hex.EncodeToString(sum[:]), true
		}
	}
	return "", false
}

func (h *HTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/screenstream/signal":
		h.signaling.ServeHTTP(w, r)
	case r.URL.Path == "/screenstream/device" && r.Method == http.MethodGet:
		if h.devices == nil {
			http.Error(w, "device authentication unavailable", http.StatusUnauthorized)
			return
		}
		token := bearerToken(r)
		deviceID, ok := h.devices.DeviceIDForToken(token)
		if !ok && h.legacyDeviceToken != "" && len(token) == len(h.legacyDeviceToken) && subtle.ConstantTimeCompare([]byte(token), []byte(h.legacyDeviceToken)) == 1 {
			deviceID, ok = h.devices.SingleActiveDeviceID()
		}
		if !ok || deviceID == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"deviceId": deviceID})
	case r.URL.Path == "/screenstream/device-ticket" && r.Method == http.MethodGet:
		if h.devices == nil {
			http.Error(w, "device authentication unavailable", http.StatusUnauthorized)
			return
		}
		token := bearerToken(r)
		deviceID, ok := h.devices.DeviceIDForToken(token)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		id, ticket, ok := h.registry.TakeDeviceTicket(deviceID, time.Now().UTC())
		if !ok {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"sessionId": id, "deviceTicket": ticket, "iceServers": makeTURNCredentials(h.turnSecret, id, time.Now().UTC())})
	case r.URL.Path == "/screenstream/sessions" && r.Method == http.MethodPost:
		owner, ok := h.owner(r)
		if !ok {
			http.Error(w, "unauthorized or missing screen:capture scope", http.StatusUnauthorized)
			return
		}
		var body struct {
			DeviceID string `json:"device_id"`
		}
		if r.Body != nil {
			err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body)
			if err != nil && err != io.EOF {
				http.Error(w, "invalid session request", http.StatusBadRequest)
				return
			}
		}
		if len(body.DeviceID) > 128 {
			http.Error(w, "invalid device id", http.StatusBadRequest)
			return
		}
		session, err := h.registry.CreateForDevice(owner, body.DeviceID, time.Now().UTC())
		if err != nil {
			http.Error(w, "could not create screen session", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"sessionId": session.ID, "viewerTicket": session.ViewerTicket, "expiresAt": session.ExpiresAt, "iceServers": makeTURNCredentials(h.turnSecret, session.ID, time.Now().UTC())})
	case strings.HasPrefix(r.URL.Path, "/screenstream/sessions/") && r.Method == http.MethodDelete:
		owner, ok := h.owner(r)
		if !ok {
			http.Error(w, "unauthorized or missing screen:capture scope", http.StatusUnauthorized)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/screenstream/sessions/")
		if id == "" || strings.Contains(id, "/") {
			http.Error(w, "invalid session", http.StatusBadRequest)
			return
		}
		if !h.registry.Revoke(id, owner) {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}
		h.signaling.CloseSession(id)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}
