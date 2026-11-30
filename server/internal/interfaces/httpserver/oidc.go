package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"golang.org/x/oauth2"
)

type oidcRuntime struct {
	provider *oidc.Provider
	oauth2   oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func (s *Server) oidcConfigured() bool {
	return s.OIDC != nil && strings.TrimSpace(s.OIDC.Issuer) != "" && strings.TrimSpace(s.OIDC.ClientID) != ""
}

func (s *Server) SetOIDC(o *conf.OIDC) {
	s.OIDC = o
	s.oidcMu.Lock()
	s.oidcRT = nil
	s.oidcMu.Unlock()
}

func (s *Server) mountOIDC() {
	s.Mux.HandleFunc("GET /api/auth/oidc/start", s.handleOIDCStart)
	s.Mux.HandleFunc("GET /api/auth/oidc/callback", s.handleOIDCCallback)
	s.Mux.HandleFunc("GET /api/auth/verify", s.handleEmailVerify)
}

func (s *Server) ensureOIDCRuntime(ctx context.Context) (*oidcRuntime, error) {
	s.oidcMu.RLock()
	rt := s.oidcRT
	s.oidcMu.RUnlock()
	if rt != nil {
		return rt, nil
	}
	s.oidcMu.Lock()
	defer s.oidcMu.Unlock()
	if s.oidcRT != nil {
		return s.oidcRT, nil
	}
	provider, err := oidc.NewProvider(ctx, strings.TrimRight(s.OIDC.Issuer, "/"))
	if err != nil {
		return nil, err
	}
	oauthCfg := oauth2.Config{
		ClientID:     s.OIDC.ClientID,
		ClientSecret: s.OIDC.ClientSecret,
		RedirectURL:  s.OIDC.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}
	verifier := provider.Verifier(&oidc.Config{ClientID: s.OIDC.ClientID})
	s.oidcRT = &oidcRuntime{provider: provider, oauth2: oauthCfg, verifier: verifier}
	return s.oidcRT, nil
}

func (s *Server) handleOIDCStart(w http.ResponseWriter, r *http.Request) {
	if !s.oidcConfigured() {
		writeErr(w, http.StatusNotFound, "oidc_disabled", "OIDC not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	rt, err := s.ensureOIDCRuntime(ctx)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "oidc_discovery_failed", err.Error())
		return
	}
	state := randomState()
	http.SetCookie(w, &http.Cookie{Name: "oidc_state", Value: state, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	http.Redirect(w, r, rt.oauth2.AuthCodeURL(state), http.StatusFound)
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
		rt, err := s.ensureOIDCRuntime(ctx)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "oidc_discovery_failed", err.Error())
			return
		}
		tok, err := rt.oauth2.Exchange(ctx, code)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "oidc_exchange_failed", err.Error())
			return
		}
		rawID, _ := tok.Extra("id_token").(string)
		if rawID == "" {
			writeErr(w, http.StatusBadGateway, "oidc_no_id_token", "IdP did not return id_token")
			return
		}
		idTok, err := rt.verifier.Verify(ctx, rawID)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "oidc_invalid_token", err.Error())
			return
		}
		var claims struct {
			Email string `json:"email"`
			Name  string `json:"name"`
		}
		if err := idTok.Claims(&claims); err != nil {
			writeErr(w, http.StatusBadGateway, "oidc_claims_failed", err.Error())
			return
		}
		email, display = claims.Email, claims.Name
		if email == "" {
			email, display = s.fetchUserInfo(ctx, tok.AccessToken)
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
	writeJSON(w, http.StatusOK, map[string]any{
		"token":        sess.Token,
		"role":         sess.Role,
		"tenant_id":    sess.TenantID,
		"username":     sess.Username,
		"display_name": u.DisplayName,
		"user":         u,
	})
}

func (s *Server) fetchUserInfo(ctx context.Context, accessToken string) (email, name string) {
	rt, err := s.ensureOIDCRuntime(ctx)
	if err != nil {
		return "", ""
	}
	userInfo, err := rt.provider.UserInfo(ctx, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken}))
	if err != nil {
		return "", ""
	}
	var body struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if userInfo.Claims(&body) != nil {
		return "", ""
	}
	return body.Email, body.Name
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