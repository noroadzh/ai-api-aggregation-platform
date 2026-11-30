package httpserver

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
)

func (s *Server) mountAuth() {
	s.Mux.HandleFunc("GET /api/auth/config", s.handleAuthConfig)
	s.Mux.HandleFunc("POST /api/auth/login", s.handleAuthLogin)
	s.Mux.HandleFunc("POST /api/auth/register", s.handleAuthRegister)
	s.Mux.HandleFunc("GET /api/auth/me", s.withAnySession(s.handleAuthMe))
	s.Mux.HandleFunc("PATCH /api/auth/me", s.withAnySession(s.handleAuthPatchMe))
	s.Mux.HandleFunc("GET /api/admin/users", s.withSession(entity.RoleAdmin, s.handleListUsers))
	s.Mux.HandleFunc("POST /api/admin/users", s.withSession(entity.RoleAdmin, s.handleCreateUser))
	s.Mux.HandleFunc("PATCH /api/admin/users/{id}", s.withSession(entity.RoleAdmin, s.handlePatchUser))
}

func (s *Server) withAnySession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok := bearerToken(r.Header.Get("Authorization"))
		if tok == "" || s.Ctrl == nil {
			writeErr(w, http.StatusUnauthorized, "invalid_session", "missing session")
			return
		}
		sess, ok := s.Ctrl.Session(tok)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "invalid_session", "invalid session")
			return
		}
		ctx := context.WithValue(r.Context(), sessionCtxKey, sess)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) handleAuthConfig(w http.ResponseWriter, _ *http.Request) {
	view := entity.AuthConfigView{}
	if s.Ctrl != nil && s.Ctrl.Users != nil {
		view.AllowRegister = s.Ctrl.Users.AllowRegister()
		view.RequireEmailVerify = s.Ctrl.Users.RequireEmailVerify()
	}
	if s.oidcConfigured() {
		view.OIDCEnabled = true
		view.OIDCLoginURL = "/api/auth/oidc/start"
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	sess, u, err := s.Ctrl.LoginUnified(body.Username, body.Password)
	if err != nil {
		if err.Error() == "email_unverified" {
			writeErr(w, http.StatusForbidden, "email_unverified", "email not verified")
			return
		}
		writeErr(w, http.StatusUnauthorized, "invalid_credentials", "invalid credentials")
		return
	}
	s.audit(u.Username, "login", string(u.Role), "")
	writeJSON(w, http.StatusOK, map[string]any{
		"token":         sess.Token,
		"role":          sess.Role,
		"tenant_id":     sess.TenantID,
		"username":      sess.Username,
		"display_name":  u.DisplayName,
		"project_id":    sess.ProjectID,
		"department_id": sess.DepartmentID,
		"user":          u,
	})
}

func (s *Server) handleAuthRegister(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	sess, u, err := s.Ctrl.Register(body.Username, body.Password, body.DisplayName)
	if err != nil {
		switch err.Error() {
		case "register_disabled":
			writeErr(w, http.StatusForbidden, "register_disabled", "registration disabled")
		case "username_taken":
			writeErr(w, http.StatusConflict, "username_taken", "username taken")
		default:
			writeErr(w, http.StatusBadRequest, "invalid_request", err.Error())
		}
		return
	}
	s.audit(u.Username, "register", u.ID, "")
	if u.Status == "pending" {
		out := map[string]any{
			"pending_verification": true,
			"user":                 u,
		}
		// Only expose token when explicitly enabled (local/dev). Production should email the link.
		if s.ExposeVerifyToken && s.Ctrl.Users != nil {
			out["verify_token"] = s.Ctrl.Users.PeekVerifyToken(u.Username)
		}
		writeJSON(w, http.StatusCreated, out)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token":        sess.Token,
		"role":         sess.Role,
		"tenant_id":    sess.TenantID,
		"username":     sess.Username,
		"display_name": u.DisplayName,
		"user":         u,
	})
}

func (s *Server) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	u, ok := s.Ctrl.Me(sess.Username)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "user not found")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleAuthPatchMe(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	var body struct {
		DisplayName *string `json:"display_name"`
		Password    *string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	if s.Ctrl.Users == nil {
		writeErr(w, http.StatusNotFound, "not_found", "user store unavailable")
		return
	}
	u, err := s.Ctrl.Users.UpdateSelf(sess.Username, body.DisplayName, body.Password)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "user not found")
		return
	}
	s.audit(sess.Username, "profile.update", u.ID, "")
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleListUsers(w http.ResponseWriter, _ *http.Request) {
	if s.Ctrl.Users == nil {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	writeJSON(w, http.StatusOK, s.Ctrl.Users.List())
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username     string          `json:"username"`
		Password     string          `json:"password"`
		DisplayName  string          `json:"display_name"`
		Role         entity.UserRole `json:"role"`
		TenantID     string          `json:"tenant_id"`
		ProjectID    string          `json:"project_id"`
		BalanceMicro int64           `json:"balance_micro"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Username == "" || body.Password == "" {
		writeErr(w, http.StatusBadRequest, "invalid_request", "username and password required")
		return
	}
	if s.Ctrl.Users == nil {
		writeErr(w, http.StatusInternalServerError, "internal_error", "user store unavailable")
		return
	}
	u, err := s.Ctrl.Users.CreateAdmin(body.Username, body.Password, body.DisplayName, body.Role, body.TenantID, body.ProjectID, body.BalanceMicro)
	if err != nil {
		if err.Error() == "username_taken" {
			writeErr(w, http.StatusConflict, "username_taken", "username taken")
			return
		}
		writeErr(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "user.create", u.ID, u.Username)
	writeJSON(w, http.StatusCreated, u)
}

func (s *Server) handlePatchUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		DisplayName  *string          `json:"display_name"`
		Status       *string          `json:"status"`
		Role         *entity.UserRole `json:"role"`
		ProjectID    *string          `json:"project_id"`
		BalanceMicro *int64           `json:"balance_micro"`
		Password     *string          `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	if s.Ctrl.Users == nil {
		writeErr(w, http.StatusInternalServerError, "internal_error", "user store unavailable")
		return
	}
	u, err := s.Ctrl.Users.Patch(id, userstore.PatchUser{
		DisplayName: body.DisplayName, Status: body.Status, Role: body.Role,
		ProjectID: body.ProjectID, BalanceMicro: body.BalanceMicro, Password: body.Password,
	})
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "user not found")
		return
	}
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "user.patch", u.ID, "")
	writeJSON(w, http.StatusOK, u)
}
