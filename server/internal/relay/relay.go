package relay

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"
)

type Task struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}
type outcome struct {
	value any
	err   error
}
type Relay struct {
	deviceToken  string
	deviceTokens map[string]struct{}
	queue        chan Task
	mu           sync.Mutex
	pending      map[string]chan outcome
	lastSeen     time.Time
}

func New(deviceToken string) *Relay {
	return &Relay{deviceToken: deviceToken, deviceTokens: map[string]struct{}{}, queue: make(chan Task, 32), pending: map[string]chan outcome{}}
}
func (r *Relay) Dispatch(ctx context.Context, name string, args map[string]any) (any, error) {
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, err
	}
	id := hex.EncodeToString(idBytes)
	ch := make(chan outcome, 1)
	r.mu.Lock()
	r.pending[id] = ch
	r.mu.Unlock()
	task := Task{ID: id, Name: name, Arguments: args}
	select {
	case r.queue <- task:
	case <-ctx.Done():
		r.remove(id)
		return nil, ctx.Err()
	}
	select {
	case result := <-ch:
		return result.value, result.err
	case <-ctx.Done():
		r.remove(id)
		return nil, ctx.Err()
	}
}
func (r *Relay) remove(id string) { r.mu.Lock(); delete(r.pending, id); r.mu.Unlock() }

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (r *Relay) AddDeviceToken(token string) {
	if token != "" {
		r.AddDeviceTokenHash(tokenHash(token))
	}
}

func (r *Relay) AddDeviceTokenHash(hash string) {
	if hash == "" {
		return
	}
	r.mu.Lock()
	r.deviceTokens[hash] = struct{}{}
	r.mu.Unlock()
}

func (r *Relay) RemoveDeviceToken(token string) {
	r.mu.Lock()
	delete(r.deviceTokens, tokenHash(token))
	r.mu.Unlock()
}
func (r *Relay) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/agent/next", r.next)
	mux.HandleFunc("/agent/result", r.result)
	mux.HandleFunc("/agent/status", r.status)
	return mux
}
func (r *Relay) auth(w http.ResponseWriter, req *http.Request) bool {
	provided := req.Header.Get("Authorization")
	legacy := "Bearer " + r.deviceToken
	if r.deviceToken != "" && len(provided) == len(legacy) && subtle.ConstantTimeCompare([]byte(provided), []byte(legacy)) == 1 {
		return true
	}
	if len(provided) > 7 && provided[:7] == "Bearer " {
		r.mu.Lock()
		_, ok := r.deviceTokens[tokenHash(provided[7:])]
		r.mu.Unlock()
		if ok {
			return true
		}
	}
	http.Error(w, "unauthorized", 401)
	return false
}
func (r *Relay) next(w http.ResponseWriter, req *http.Request) {
	if req.Method != "GET" {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !r.auth(w, req) {
		return
	}
	r.mu.Lock()
	r.lastSeen = time.Now()
	r.mu.Unlock()
	select {
	case task := <-r.queue:
		r.mu.Lock()
		r.lastSeen = time.Now()
		r.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(task)
	case <-req.Context().Done():
		return
	case <-time.After(20 * time.Second):
		w.WriteHeader(http.StatusNoContent)
	}
}
func (r *Relay) result(w http.ResponseWriter, req *http.Request) {
	if req.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !r.auth(w, req) {
		return
	}
	var body struct {
		ID     string `json:"id"`
		Result any    `json:"result"`
		Error  string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(req.Body, 1<<20)).Decode(&body); err != nil {
		http.Error(w, "bad request", 400)
		return
	}
	r.mu.Lock()
	ch, ok := r.pending[body.ID]
	delete(r.pending, body.ID)
	r.lastSeen = time.Now()
	r.mu.Unlock()
	if !ok {
		http.Error(w, "task expired", 404)
		return
	}
	if body.Error != "" {
		ch <- outcome{err: errors.New(body.Error)}
	} else {
		ch <- outcome{value: body.Result}
	}
	w.WriteHeader(204)
}
func (r *Relay) status(w http.ResponseWriter, req *http.Request) {
	if !r.auth(w, req) {
		return
	}
	r.mu.Lock()
	seen := r.lastSeen
	r.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"connected": time.Since(seen) < 45*time.Second, "lastSeen": seen})
}
