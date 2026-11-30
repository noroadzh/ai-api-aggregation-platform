package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"golang.org/x/oauth2"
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

func (s *Server) oauth2Config() *oauth2.Config {
	issuer := strings.TrimRight(s.OIDC.Issuer, "/")
	return &oauth2.Config{
		ClientID:     s.OIDC.ClientID,
		ClientSecret: s.OIDC.ClientSecret,
		RedirectURL:  s.OIDC.RedirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  issuer + "/authorize",
			TokenURL: issuer + "/token",
		},
	}
}

func (s *Server) handleOIDCStart(w http.ResponseWriter, r *http.Request) {
	if !s.oidcConfigured() {
		writeErr(w, http.StatusNotFound, "oidc_disabled", "OIDC not configured")
		return
	}
	state := randomState()
	http.SetCookie(w, &http.Cookie{Name: "oidc_state", Value: state, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	http.Redirect(w, r, s.oauth2Config().AuthCodeURL(state), http.StatusFound)
}

func (s *Server) handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	if !s.oidcConfigured() {
		writeErr(w, http.StatusNotFound, "oidc_disabled", "OIDC not configured")
		return
	}
	if errMsg := r.URL.Query().Get("error"); errMsg != "" {
		writeErr(w, http.StatusBadRequest, "oidc_error", errMsg)
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		writeErr(w, http.StatusBadRequest, "invalid_request", "missing code")
		return
	}
	if c, err := r.Cookie("oidc_state"); err == nil && c.Value != "" {
		if r.URL.Query().Get("state") != c.Value {
			writeErr(w, http.StatusBadRequest, "invalid_state", "state mismatch")
			return
		}
	}

	email := ""
	display := ""
	if s.OIDC.AllowDevBypass && code == "dev" {
		email = strings.TrimSpace(r.URL.Query().Get("email"))
		display = strings.TrimSpace(r.URL.Query().Get("name"))
	} else {
		if s.OIDC.ClientSecret == "" {
			writeErr(w, http.StatusNotImplemented, "oidc_secret_required", "client_secret required for token exchange (or enable allow_dev_bypass for local)")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		tok, err := s.oauth2Config().Exchange(ctx, code)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "oidc_exchange_failed", err.Error())
			return
		}
		email, display = emailFromToken(tok)
		if email == "" {
			email, display = s.fetchUserInfo(ctx, tok)
		}
	}
	if email == "" {
		writeErr(w, http.StatusBadRequest, "oidc_no_email", "could not resolve email from IdP")
		return
	}
	if s.Ctrl == nil || s.Ctrl.Users == nil {
		writeErr(w, http.StatusServiceUnavailable, "users_disabled", "users unavailable")
		return
	}
	u, err := s.Ctrl.Users.EnsureOIDCUser(email, display)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "oidc_user_failed", err.Error())
		return
	}
	sess, err := s.Ctrl.Users.IssueSession(u)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "session_failed", err.Error())
		return
	}
	s.audit(u.Username, "login.oidc", u.ID, "")
	// Prefer JSON for API clients; browsers can follow with SPA later.
	writeJSON(w, http.StatusOK, map[string]any{
		"token":        sess.Token,
		"role":         sess.Role,
		"tenant_id":    sess.TenantID,
		"username":     sess.Username,
		"display_name": u.DisplayName,
		"user":         u,
	})
}

func emailFromToken(tok *oauth2.Token) (email, name string) {
	raw, _ := tok.Extra("id_token").(string)
	if raw == "" {
		return "", ""
	}
	parts := strings.Split(raw, ".")
	if len(parts) < 2 {
		return "", ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ""
	}
	var claims map[string]any
	if json.Unmarshal(payload, &claims) != nil {
		return "", ""
	}
	if e, ok := claims["email"].(string); ok {
		email = e
	}
	if n, ok := claims["name"].(string); ok {
		name = n
	}
	return email, name
}

func (s *Server) fetchUserInfo(ctx context.Context, tok *oauth2.Token) (email, name string) {
	endpoint := strings.TrimRight(s.OIDC.Issuer, "/") + "/userinfo"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", ""
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", ""
	}
	defer res.Body.Close()
	var body map[string]any
	if json.NewDecoder(res.Body).Decode(&body) != nil {
		return "", ""
	}
	if e, ok := body["email"].(string); ok {
		email = e
	}
	if n, ok := body["name"].(string); ok {
		name = n
	}
	return email, name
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
