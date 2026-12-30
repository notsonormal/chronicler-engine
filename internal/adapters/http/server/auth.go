package server

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/auth"
)

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (s *server) loginPage(w http.ResponseWriter, r *http.Request) {
	if !s.auth.Enabled() || s.auth.Authenticated(r) {
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.renderLogin(w, http.StatusOK, "")
}

func (s *server) loginSubmit(w http.ResponseWriter, r *http.Request) {
	if !s.auth.Enabled() {
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		s.renderLogin(w, http.StatusBadRequest, "Invalid login form submission.")
		return
	}
	outcome := s.auth.Authenticate(r, r.PostForm.Get("password"))
	if outcome.Blocked {
		secs := auth.RetryAfterHeader(outcome.RetryAfter)
		w.Header().Set("Retry-After", secs)
		s.renderLogin(w, http.StatusTooManyRequests, fmt.Sprintf("Too many failed login attempts. Try again in %s seconds.", secs))
		return
	}
	if !outcome.OK {
		s.renderLogin(w, http.StatusUnauthorized, "Incorrect password.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	auth.SetSessionCookie(w, r, outcome.Token, s.auth.SessionMaxAge())
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !s.auth.Enabled() {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.auth.Logout(r)
	auth.ClearSessionCookie(w, r)
	if strings.EqualFold(r.Header.Get("HX-Request"), "true") {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *server) renderLogin(w http.ResponseWriter, status int, errMsg string) {
	body, err := s.Renderer.LoginPage(errMsg)
	if err != nil {
		http.Error(w, "failed to render login page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
