package pairing

import (
	"net/http"
	"net/url"
	"strings"
	"time"
)

// safeConsoleReturnTo only permits a relative path on this console origin.
func safeConsoleReturnTo(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "/"
	}
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.Contains(raw, "\\") {
		return "/"
	}
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" || u.User != nil || u.Fragment != "" {
		return "/"
	}
	if u.Path == "" {
		return "/"
	}
	return u.RequestURI()
}

func (s *Service) consoleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	target := safeConsoleReturnTo(r.URL.Query().Get("return_to"))
	if _, session, ok := s.currentSession(r); ok {
		if s.auth.SessionIssuer != nil {
			token, expires, err := s.auth.SessionIssuer.CreateBrowserSession(session.subject, session.email, session.expires)
			if err != nil {
				http.Error(w, "Could not establish the shared Momken session", http.StatusInternalServerError)
				return
			}
			maxAge := int(time.Until(expires).Seconds())
			http.SetCookie(w, &http.Cookie{Name: "momken_phone_session", Value: token, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: maxAge})
		}
		http.Redirect(w, r, target, http.StatusSeeOther)
		return
	}
	if s.auth.Identity == nil {
		http.Error(w, "Momken Identity is not configured", http.StatusServiceUnavailable)
		return
	}
	r.URL.RawQuery = url.Values{"return_to": {target}}.Encode()
	s.startIdentityLogin(w, r)
}

func (s *Service) consoleSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, session, ok := s.currentSession(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"user":          map[string]string{"subject": session.subject, "email": session.email},
		"expires_at":    session.expires.UTC().Format(time.RFC3339),
	})
}

func (s *Service) consoleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if c, err := r.Cookie("momken_phone_session"); err == nil && s.auth.SessionIssuer != nil {
		_ = s.auth.SessionIssuer.RevokeBrowserSession(c.Value)
	}
	if id, _, ok := s.currentSession(r); ok {
		s.sessionMu.Lock()
		delete(s.sessions, id)
		s.sessionMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "momken_device_session", Value: "", Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	http.SetCookie(w, &http.Cookie{Name: "momken_phone_session", Value: "", Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}
