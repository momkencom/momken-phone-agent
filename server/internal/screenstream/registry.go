package screenstream

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"sync"
	"time"
)

const SessionTTL = 2 * time.Minute

type Role string

const (
	RoleDevice Role = "device"
	RoleViewer Role = "viewer"
)

var ErrInvalidTicket = errors.New("invalid, expired, or already used screen session ticket")

type Session struct {
	ID           string    `json:"sessionId"`
	DeviceTicket string    `json:"deviceTicket"`
	ViewerTicket string    `json:"viewerTicket"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

type ticket struct {
	role Role
	hash [32]byte
	used bool
}

type sessionState struct {
	owner     string
	expiresAt time.Time
	tickets   map[Role]ticket
}

type Registry struct {
	mu       sync.Mutex
	sessions map[string]*sessionState
}

func NewRegistry() *Registry { return &Registry{sessions: make(map[string]*sessionState)} }

func randomToken(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func digest(value string) [32]byte { return sha256.Sum256([]byte(value)) }

func (r *Registry) Create(owner string, now time.Time) (Session, error) {
	if owner == "" {
		return Session{}, errors.New("session owner is required")
	}
	id, err := randomToken(24)
	if err != nil {
		return Session{}, err
	}
	device, err := randomToken(32)
	if err != nil {
		return Session{}, err
	}
	viewer, err := randomToken(32)
	if err != nil {
		return Session{}, err
	}
	expires := now.Add(SessionTTL)
	state := &sessionState{owner: owner, expiresAt: expires, tickets: map[Role]ticket{
		RoleDevice: {role: RoleDevice, hash: digest(device)},
		RoleViewer: {role: RoleViewer, hash: digest(viewer)},
	}}
	r.mu.Lock()
	for key, current := range r.sessions {
		if !now.Before(current.expiresAt) {
			delete(r.sessions, key)
		}
	}
	r.sessions[id] = state
	r.mu.Unlock()
	return Session{ID: id, DeviceTicket: device, ViewerTicket: viewer, ExpiresAt: expires}, nil
}

// Claim validates a role-bound, short-lived ticket and atomically consumes it.
func (r *Registry) Claim(id string, role Role, value string, now time.Time) error {
	if id == "" || value == "" || (role != RoleDevice && role != RoleViewer) {
		return ErrInvalidTicket
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	state := r.sessions[id]
	if state == nil {
		return ErrInvalidTicket
	}
	if !now.Before(state.expiresAt) {
		delete(r.sessions, id)
		return ErrInvalidTicket
	}
	issued, ok := state.tickets[role]
	provided := digest(value)
	if !ok || issued.used || subtle.ConstantTimeCompare(issued.hash[:], provided[:]) != 1 {
		return ErrInvalidTicket
	}
	issued.used = true
	state.tickets[role] = issued
	return nil
}

func (r *Registry) Revoke(id, owner string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	state := r.sessions[id]
	if state == nil || owner == "" || state.owner != owner {
		return false
	}
	delete(r.sessions, id)
	return true
}
