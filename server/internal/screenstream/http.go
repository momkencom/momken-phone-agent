package screenstream

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type TokenValidator interface {
	ValidateAccessToken(token, audience string) ([]string, bool)
}

type HTTPHandler struct {
	registry    *Registry
	signaling   *SignalingHandler
	validator   TokenValidator
	audience    string
	legacyToken string
}

func NewHTTPHandler(registry *Registry, hub *Hub, validator TokenValidator, audience, legacyToken string) *HTTPHandler {
	return &HTTPHandler{registry: registry, signaling: NewSignalingHandler(registry, hub), validator: validator, audience: audience, legacyToken: legacyToken}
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
	case r.URL.Path == "/screenstream/sessions" && r.Method == http.MethodPost:
		owner, ok := h.owner(r)
		if !ok {
			http.Error(w, "unauthorized or missing screen:capture scope", http.StatusUnauthorized)
			return
		}
		session, err := h.registry.Create(owner, time.Now().UTC())
		if err != nil {
			http.Error(w, "could not create screen session", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(session)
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
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}
