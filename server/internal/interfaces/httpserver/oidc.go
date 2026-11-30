package httpserver

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

func (s *Server) oidcConfigured() bool {
	return s.OIDC != nil && strings.TrimSpace(s.OIDC.Issuer) != "" && strings.TrimSpace(s.OIDC.ClientID) != ""
}

func (s *Server) SetOIDC(o *conf.OIDC) { s.OIDC = o }

func (s *Server) mountOIDC() {
	s.Mux.HandleFunc("GET /api/auth/oidc/start", s.handleOIDCStart)
	s.Mux.HandleFunc("GET /api/auth/oidc/callback", s.handleOIDCCallback)
	s.Mux.HandleFunc("GET /api/auth/verify", s.handleEmailVerify)
}

func (s *Server) handleOIDCStart(w http.ResponseWriter, r *http.Request) {
	if !s.oidcConfigured() {
		writeErr(w, http.StatusNotFound, "oidc_disabled", "OIDC not configured")
		return
	}
	state := randomState()
	http.SetCookie(w, &http.Cookie{Name: "oidc_state", Value: state, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	authURL := strings.TrimRight(s.OIDC.Issuer, "/") + "/authorize"
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", s.OIDC.ClientID)
	q.Set("redirect_uri", s.OIDC.RedirectURL)
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	http.Redirect(w, r, authURL+"?"+q.Encode(), http.StatusFound)
}

func (s *Server) handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	if !s.oidcConfigured() {
		writeErr(w, http.StatusNotFound, "oidc_disabled", "OIDC not configured")
		return
	}
	if r.URL.Query().Get("error") != "" {
		writeErr(w, http.StatusBadRequest, "oidc_error", r.URL.Query().Get("error"))
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		writeErr(w, http.StatusBadRequest, "invalid_request", "missing code")
		return
	}
	// Full token exchange needs a live IdP; surface clear error for MVP wiring.
	writeErr(w, http.StatusNotImplemented, "oidc_exchange_pending",
		"OIDC authorize redirect is enabled; token exchange against the issuer is deferred to a live IdP deployment")
}

func (s *Server) handleEmailVerify(w http.ResponseWriter, r *http.Request) {
	if s.Ctrl == nil || s.Ctrl.Users == nil {
		writeErr(w, http.StatusServiceUnavailable, "users_disabled", "users unavailable")
		return
	}
	token := r.URL.Query().Get("token")
	u, err := s.Ctrl.Users.VerifyEmail(token)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_token", "invalid verification token")
		return
	}
	s.audit(u.Username, "auth.verify_email", u.ID, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": u})
}

func randomState() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
