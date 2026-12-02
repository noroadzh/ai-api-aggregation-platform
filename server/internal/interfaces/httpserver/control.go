package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/control"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/policy"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
)

func (s *Server) mountControl(ctrl *control.Service) {
	if ctrl == nil {
		return
	}
	s.Ctrl = ctrl
	s.mountAuth()
	s.Mux.HandleFunc("POST /api/admin/login", s.handleAdminLogin)
	s.Mux.HandleFunc("POST /api/tenant/login", s.handleTenantLogin)
	s.Mux.HandleFunc("GET /api/admin/channels", s.withRoles(staffRead, s.handleListChannels))
	s.Mux.HandleFunc("POST /api/admin/channels", s.withRoles(staffWrite, s.handleUpsertChannel))
	s.Mux.HandleFunc("PUT /api/admin/channels/{id}", s.withRoles(staffWrite, s.handlePutChannel))
	s.Mux.HandleFunc("PATCH /api/admin/channels/{id}", s.withRoles(staffWrite, s.handlePatchChannel))
	s.Mux.HandleFunc("DELETE /api/admin/channels/{id}", s.withRoles(staffWrite, s.handleDeleteChannel))
	s.Mux.HandleFunc("GET /api/admin/model-aliases", s.withRoles(staffRead, s.handleListAliases))
	s.Mux.HandleFunc("POST /api/admin/model-aliases", s.withRoles(staffWrite, s.handleUpsertAlias))
	s.Mux.HandleFunc("PUT /api/admin/model-aliases/{alias}", s.withRoles(staffWrite, s.handlePutAlias))
	s.Mux.HandleFunc("DELETE /api/admin/model-aliases/{alias}", s.withRoles(staffWrite, s.handleDeleteAlias))
	s.Mux.HandleFunc("GET /api/tenant/keys", s.withSession(entity.RoleUser, s.handleListKeys))
	s.Mux.HandleFunc("POST /api/tenant/keys", s.withSession(entity.RoleUser, s.handleCreateKey))
	s.Mux.HandleFunc("PATCH /api/tenant/keys/{id}", s.withSession(entity.RoleUser, s.handleUpdateKey))
	s.Mux.HandleFunc("POST /api/tenant/keys/{id}/rotate", s.withSession(entity.RoleUser, s.handleRotateKey))
	s.Mux.HandleFunc("POST /api/tenant/keys/{id}/revoke", s.withSession(entity.RoleUser, s.handleRevokeKey))
	s.Mux.HandleFunc("GET /api/tenant/projects", s.withSession(entity.RoleUser, s.handleListProjects))
	s.Mux.HandleFunc("POST /api/tenant/projects", s.withSession(entity.RoleUser, s.handleCreateProject))
	s.Mux.HandleFunc("PATCH /api/tenant/projects/{id}", s.withSession(entity.RoleUser, s.handleUpdateProject))
	s.Mux.HandleFunc("GET /api/tenant/departments", s.withSession(entity.RoleUser, s.handleListDepartments))
	s.Mux.HandleFunc("POST /api/tenant/departments", s.withSession(entity.RoleUser, s.handleCreateDepartment))
	s.Mux.HandleFunc("PATCH /api/tenant/departments/{id}", s.withSession(entity.RoleUser, s.handleUpdateDepartment))
	s.Mux.HandleFunc("DELETE /api/tenant/departments/{id}", s.withSession(entity.RoleUser, s.handleDeleteDepartment))
	s.Mux.HandleFunc("GET /api/admin/exports/cost-by-department.csv", s.withRoles(staffRead, s.handleCostByDepartmentExport))
	s.Mux.HandleFunc("GET /api/tenant/exports/cost-by-department.csv", s.withSession(entity.RoleUser, s.handleTenantCostByDepartmentExport))
	s.Mux.HandleFunc("GET /api/tenant/usage", s.withSession(entity.RoleUser, s.handleTenantUsage))
	s.Mux.HandleFunc("GET /api/admin/usage", s.withRoles(staffRead, s.handleAdminUsage))
	s.Mux.HandleFunc("GET /api/tenant/invoices", s.withSession(entity.RoleUser, s.handleInvoices))
	s.Mux.HandleFunc("GET /api/tenant/invoices/{id}/lines", s.withSession(entity.RoleUser, s.handleInvoiceLines))
	s.Mux.HandleFunc("POST /api/tenant/invoices/rebuild", s.withSession(entity.RoleUser, s.handleRebuildInvoice))
	s.Mux.HandleFunc("GET /api/tenant/balance", s.withSession(entity.RoleUser, s.handleTenantBalance))
	s.Mux.HandleFunc("GET /api/admin/price-books", s.withRoles(staffRead, s.handlePriceBooks))
	s.Mux.HandleFunc("PUT /api/admin/price-books", s.withRoles(staffWrite, s.handlePutPriceBook))
	s.Mux.HandleFunc("PUT /api/admin/price-books/items", s.withRoles(staffWrite, s.handleUpsertPriceItem))
	s.Mux.HandleFunc("DELETE /api/admin/price-books/items/{model}", s.withRoles(staffWrite, s.handleDeletePriceItem))
	s.Mux.HandleFunc("GET /api/admin/routing", s.withRoles(staffRead, s.handleGetRouting))
	s.Mux.HandleFunc("PUT /api/admin/routing", s.withRoles(staffWrite, s.handlePutRouting))
	s.Mux.HandleFunc("GET /api/admin/deployment", s.withRoles(staffRead, s.handleDeployment))
	s.Mux.HandleFunc("GET /api/admin/audit-logs", s.withRoles(staffRead, s.handleAuditLogs))
	s.Mux.HandleFunc("GET /api/admin/exports/usage.csv", s.withRoles(staffRead, s.handleAdminUsageExport))
	s.Mux.HandleFunc("GET /api/admin/exports/settlement.csv", s.withRoles(staffRead, s.handleSettlementExport))
	s.Mux.HandleFunc("GET /api/admin/exports/cost-by-project.csv", s.withRoles(staffRead, s.handleCostByProjectExport))
	s.Mux.HandleFunc("GET /api/tenant/exports/usage.csv", s.withSession(entity.RoleUser, s.handleTenantUsageExport))
	s.Mux.HandleFunc("GET /api/tenant/exports/cost-by-project.csv", s.withSession(entity.RoleUser, s.handleTenantCostByProjectExport))
}

const sessionCtxKey ctxKey = 2

func (s *Server) withSession(role entity.ConsoleRole, next http.HandlerFunc) http.HandlerFunc {
	return s.withRoles([]entity.ConsoleRole{role}, next)
}

func (s *Server) withRoles(roles []entity.ConsoleRole, next http.HandlerFunc) http.HandlerFunc {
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
		allowed := false
		for _, role := range roles {
			if sess.Role == role {
				allowed = true
				break
			}
		}
		if !allowed {
			writeErr(w, http.StatusForbidden, "forbidden", "insufficient role")
			return
		}
		ctx := context.WithValue(r.Context(), sessionCtxKey, sess)
		next(w, r.WithContext(ctx))
	}
}

var (
	staffRead  = []entity.ConsoleRole{entity.RoleAdmin, entity.RoleOperator, entity.RoleReadonly}
	staffWrite = []entity.ConsoleRole{entity.RoleAdmin, entity.RoleOperator}
)

func sessionFrom(ctx context.Context) entity.Session {
	s, _ := ctx.Value(sessionCtxKey).(entity.Session)
	return s
}

func bearerToken(h string) string {
	const p = "Bearer "
	if !strings.HasPrefix(h, p) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(h, p))
}

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	s.handleLogin(w, r, entity.RoleAdmin)
}

func (s *Server) handleTenantLogin(w http.ResponseWriter, r *http.Request) {
	s.handleLogin(w, r, entity.RoleUser)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request, role entity.ConsoleRole) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	sess, err := s.Ctrl.Login(body.Username, body.Password, role)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "invalid_credentials", "invalid credentials")
		return
	}
	s.audit(sess.Username, "login", string(role), "")
	writeJSON(w, http.StatusOK, map[string]any{
		"token":         sess.Token,
		"role":          sess.Role,
		"tenant_id":     sess.TenantID,
		"username":      sess.Username,
		"project_id":    sess.ProjectID,
		"department_id": sess.DepartmentID,
	})
}

func (s *Server) handleListChannels(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.Ctrl.Store.ListChannels())
}

func (s *Server) handleUpsertChannel(w http.ResponseWriter, r *http.Request) {
	s.writeChannel(w, r, "")
}

func (s *Server) handlePutChannel(w http.ResponseWriter, r *http.Request) {
	s.writeChannel(w, r, r.PathValue("id"))
}

func (s *Server) writeChannel(w http.ResponseWriter, r *http.Request, pathID string) {
	var body struct {
		ID           string   `json:"id"`
		Name         string   `json:"name"`
		Provider     string   `json:"provider"`
		BaseURL      string   `json:"base_url"`
		APIKey       string   `json:"api_key"`
		Weight       int      `json:"weight"`
		Priority     int      `json:"priority"`
		Enabled      *bool    `json:"enabled"`
		Group        string   `json:"group"`
		Capabilities []string `json:"capabilities"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	id := pathID
	if id == "" {
		id = body.ID
	}
	enabled := true
	if body.Enabled != nil {
		enabled = *body.Enabled
	}
	view, err := s.Ctrl.Store.UpsertChannel(controlstore.ChannelInput{
		ID: id, Name: body.Name, Provider: body.Provider, BaseURL: body.BaseURL,
		APIKey: body.APIKey, Weight: body.Weight, Priority: body.Priority, Enabled: enabled,
		Group: body.Group, Capabilities: body.Capabilities,
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	s.refreshCatalog()
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "channel.upsert", view.ID, view.Provider)
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleDeleteChannel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.Ctrl.Store.DeleteChannel(id) {
		writeErr(w, http.StatusNotFound, "not_found", "channel not found")
		return
	}
	s.refreshCatalog()
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "channel.delete", id, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePatchChannel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Enabled == nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "enabled required")
		return
	}
	if !s.Ctrl.Store.SetChannelEnabled(id, *body.Enabled) {
		writeErr(w, http.StatusNotFound, "not_found", "channel not found")
		return
	}
	sess := sessionFrom(r.Context())
	action := "channel.enable"
	if !*body.Enabled {
		action = "channel.disable"
		s.alert(entity.AlertEvent{
			Type: "channel_disabled", Severity: "warning", Message: "channel disabled",
			Target: id, Meta: map[string]any{"actor": sess.Username},
		})
	}
	s.audit(sess.Username, action, id, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleListAliases(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.Ctrl.Store.ListAliases())
}

func (s *Server) handleUpsertAlias(w http.ResponseWriter, r *http.Request) {
	s.writeAlias(w, r, "")
}

func (s *Server) handlePutAlias(w http.ResponseWriter, r *http.Request) {
	s.writeAlias(w, r, r.PathValue("alias"))
}

func (s *Server) writeAlias(w http.ResponseWriter, r *http.Request, pathAlias string) {
	var body struct {
		Alias       string   `json:"alias"`
		ChannelIDs  []string `json:"channel_ids"`
		Description string   `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	alias := pathAlias
	if alias == "" {
		alias = body.Alias
	}
	view, err := s.Ctrl.Store.UpsertAlias(controlstore.AliasInput{
		Alias: alias, ChannelIDs: body.ChannelIDs, Description: body.Description,
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	s.refreshCatalog()
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "alias.upsert", view.Alias, "")
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleDeleteAlias(w http.ResponseWriter, r *http.Request) {
	alias := r.PathValue("alias")
	if !s.Ctrl.Store.DeleteAlias(alias) {
		writeErr(w, http.StatusNotFound, "not_found", "alias not found")
		return
	}
	s.refreshCatalog()
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "alias.delete", alias, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) refreshCatalog() {
	if s.Catalog == nil || s.Ctrl == nil {
		return
	}
	aliases, _ := s.Ctrl.Store.Snapshot()
	s.Catalog.Replace(aliases)
}

func (s *Server) handleListKeys(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	writeJSON(w, http.StatusOK, s.Ctrl.KeysForScope(sess.TenantID, sess.ProjectID, sess.DepartmentID))
}

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	writeJSON(w, http.StatusOK, s.Ctrl.Store.ListProjects(sess.TenantID, sess.DepartmentID))
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	var body struct {
		Name         string `json:"name"`
		DepartmentID string `json:"department_id"`
		MaxRequests  int64  `json:"max_requests"`
		MaxTokens    int64  `json:"max_tokens"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	dept := body.DepartmentID
	if dept == "" {
		dept = sess.DepartmentID
	}
	p, err := s.Ctrl.Store.CreateProject(sess.TenantID, body.Name, dept, body.MaxRequests, body.MaxTokens)
	if err != nil {
		if err.Error() == "tenant_required" {
			writeErr(w, http.StatusBadRequest, "tenant_required", "tenant_id required in saas mode")
			return
		}
		writeErr(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	s.audit(sess.Username, "project.create", p.ID, p.Name)
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleListDepartments(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	writeJSON(w, http.StatusOK, s.Ctrl.Store.ListDepartments(sess.TenantID))
}

func (s *Server) handleCreateDepartment(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	var body struct {
		Name        string `json:"name"`
		MaxRequests int64  `json:"max_requests"`
		MaxTokens   int64  `json:"max_tokens"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	d, err := s.Ctrl.Store.CreateDepartment(sess.TenantID, body.Name, body.MaxRequests, body.MaxTokens)
	if err != nil {
		if err.Error() == "tenant_required" {
			writeErr(w, http.StatusBadRequest, "tenant_required", "tenant_id required in saas mode")
			return
		}
		writeErr(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	s.audit(sess.Username, "department.create", d.ID, d.Name)
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) handleUpdateDepartment(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	id := r.PathValue("id")
	var body struct {
		Name        string `json:"name"`
		MaxRequests int64  `json:"max_requests"`
		MaxTokens   int64  `json:"max_tokens"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	d, ok := s.Ctrl.Store.UpdateDepartment(sess.TenantID, id, body.Name, body.MaxRequests, body.MaxTokens)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "department not found")
		return
	}
	s.audit(sess.Username, "department.update", d.ID, d.Name)
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleDeleteDepartment(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	id := r.PathValue("id")
	if !s.Ctrl.Store.DeleteDepartment(sess.TenantID, id) {
		writeErr(w, http.StatusNotFound, "not_found", "department not found")
		return
	}
	s.audit(sess.Username, "department.delete", id, "")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) routingView() map[string]any {
	strategy := "weight"
	alias, tenant := map[string]string{}, map[string]string{}
	var weights routing.ScoreWeights
	if s.Router != nil {
		strategy = s.Router.Strategy()
		alias, tenant = s.Router.ScopedStrategies()
		weights = s.Router.Weights()
	}
	return map[string]any{
		"strategy":          strategy,
		"alias_strategies":  alias,
		"tenant_strategies": tenant,
		"weights":           weights,
	}
}

func (s *Server) handleGetRouting(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.routingView())
}

func (s *Server) handlePutRouting(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Strategy         string                `json:"strategy"`
		AliasStrategies  map[string]string     `json:"alias_strategies"`
		TenantStrategies map[string]string     `json:"tenant_strategies"`
		Weights          *routing.ScoreWeights `json:"weights"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid json")
		return
	}
	if s.Router == nil {
		writeErr(w, http.StatusServiceUnavailable, "routing_unavailable", "router not configured")
		return
	}
	if body.Strategy != "" {
		s.Router.SetStrategy(body.Strategy)
	}
	if body.Weights != nil {
		s.Router.SetWeights(*body.Weights)
	}
	if body.AliasStrategies != nil || body.TenantStrategies != nil {
		alias, tenant := s.Router.ScopedStrategies()
		if body.AliasStrategies != nil {
			alias = body.AliasStrategies
		}
		if body.TenantStrategies != nil {
			tenant = body.TenantStrategies
		}
		s.Router.SetScopedStrategies(alias, tenant)
	}
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "routing.update", s.Router.Strategy(), "")
	writeJSON(w, http.StatusOK, s.routingView())
}

func (s *Server) handleUpdateProject(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	id := r.PathValue("id")
	var body struct {
		Name        string `json:"name"`
		MaxRequests int64  `json:"max_requests"`
		MaxTokens   int64  `json:"max_tokens"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	p, ok := s.Ctrl.Store.UpdateProject(sess.TenantID, id, body.Name, body.MaxRequests, body.MaxTokens)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "project not found")
		return
	}
	s.audit(sess.Username, "project.update", p.ID, p.Name)
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	var body entity.APIKeyWrite
	_ = json.NewDecoder(r.Body).Decode(&body)
	if body.Name == "" {
		body.Name = "API Key"
	}
	if sess.ProjectID != "" {
		body.ProjectID = sess.ProjectID
	}
	view, plain, err := s.Ctrl.Store.CreateKey(sess.TenantID, body)
	if err != nil {
		switch err.Error() {
		case "tenant_required":
			writeErr(w, http.StatusBadRequest, "tenant_required", "tenant_id required in saas mode")
		case "project_not_found":
			writeErr(w, http.StatusBadRequest, "project_not_found", "project not found for tenant")
		case "invalid_expires_at":
			writeErr(w, http.StatusBadRequest, "invalid_expires_at", "expires_at must be RFC3339")
		default:
			writeErr(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	s.audit(sess.Username, "key.create", view.ID, view.Prefix)
	writeJSON(w, http.StatusCreated, map[string]any{"key": view, "plaintext": plain})
}

func (s *Server) handleUpdateKey(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	id := r.PathValue("id")
	var body entity.APIKeyWrite
	_ = json.NewDecoder(r.Body).Decode(&body)
	view, err := s.Ctrl.Store.UpdateKey(sess.TenantID, id, body)
	if err != nil {
		switch err.Error() {
		case "not_found":
			writeErr(w, http.StatusNotFound, "not_found", "key not found")
		case "key_revoked":
			writeErr(w, http.StatusBadRequest, "key_revoked", "revoked key cannot be updated")
		case "project_not_found":
			writeErr(w, http.StatusBadRequest, "project_not_found", "project not found for tenant")
		case "invalid_expires_at":
			writeErr(w, http.StatusBadRequest, "invalid_expires_at", "expires_at must be RFC3339")
		default:
			writeErr(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	s.audit(sess.Username, "key.update", view.ID, view.Status)
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleRotateKey(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	id := r.PathValue("id")
	view, plain, err := s.Ctrl.Store.RotateKey(sess.TenantID, id)
	if err != nil {
		switch err.Error() {
		case "not_found":
			writeErr(w, http.StatusNotFound, "not_found", "key not found")
		case "key_not_active":
			writeErr(w, http.StatusBadRequest, "key_not_active", "only active keys can be rotated")
		default:
			writeErr(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	s.audit(sess.Username, "key.rotate", view.ID, view.Prefix)
	writeJSON(w, http.StatusOK, map[string]any{"key": view, "plaintext": plain})
}

func (s *Server) handleRevokeKey(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	id := r.PathValue("id")
	if !s.Ctrl.Store.RevokeKey(sess.TenantID, id) {
		writeErr(w, http.StatusNotFound, "not_found", "key not found")
		return
	}
	s.audit(sess.Username, "key.revoke", id, "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTenantUsage(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	writeJSON(w, http.StatusOK, s.Ctrl.UsageRange(sess.TenantID, from, to, sess.ProjectID))
}

func (s *Server) handleAdminUsage(w http.ResponseWriter, r *http.Request) {
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	writeJSON(w, http.StatusOK, s.Ctrl.UsageRange("", from, to, ""))
}

func (s *Server) handleInvoices(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	invs := s.Ctrl.Store.ListInvoices(sess.TenantID)
	for i := range invs {
		invs[i].AmountDisplayMinor = policy.MicroToDisplayMinor(invs[i].AmountMicro)
	}
	writeJSON(w, http.StatusOK, invs)
}

func (s *Server) handleRebuildInvoice(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	var body struct {
		Period string `json:"period"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	inv := s.Ctrl.RebuildInvoice(sess.TenantID, body.Period)
	s.audit(sess.Username, "invoice.rebuild", inv.ID, inv.Period)
	writeJSON(w, http.StatusOK, inv)
}

func (s *Server) handleTenantBalance(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	if s.Ctrl != nil && s.Ctrl.Users != nil {
		if micro, cur, ok := s.Ctrl.Users.Balance(sess.TenantID); ok {
			writeJSON(w, http.StatusOK, map[string]any{
				"balance_micro":         micro,
				"balance_display_minor": policy.MicroToDisplayMinor(micro),
				"currency":              cur,
				"unlimited":             false,
			})
			return
		}
	}
	if s.Balance == nil || !s.Balance.Enabled() {
		writeJSON(w, http.StatusOK, map[string]any{
			"balance_micro":         nil,
			"balance_display_minor": nil,
			"currency":              "USD",
			"unlimited":             true,
		})
		return
	}
	micro, cur, ok := s.Balance.Get(sess.TenantID)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{
			"balance_micro":         0,
			"balance_display_minor": 0,
			"currency":              "USD",
			"unlimited":             false,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"balance_micro":         micro,
		"balance_display_minor": policy.MicroToDisplayMinor(micro),
		"currency":              cur,
		"unlimited":             false,
	})
}

func (s *Server) handlePriceBooks(w http.ResponseWriter, _ *http.Request) {
	pb := s.Ctrl.PriceBook()
	writeJSON(w, http.StatusOK, []any{pb})
}

func (s *Server) syncChatPrices() {
	if s.Chat != nil {
		s.Chat.Prices = s.Ctrl.PriceBook()
	}
}

func (s *Server) handlePutPriceBook(w http.ResponseWriter, r *http.Request) {
	var body entity.PriceBook
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
		return
	}
	s.Ctrl.SetPriceBook(body)
	s.syncChatPrices()
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "price_book.put", body.ID, body.Version)
	writeJSON(w, http.StatusOK, s.Ctrl.PriceBook())
}

func (s *Server) handleUpsertPriceItem(w http.ResponseWriter, r *http.Request) {
	var body entity.PriceItem
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ModelAlias == "" {
		writeErr(w, http.StatusBadRequest, "invalid_request", "model_alias required")
		return
	}
	pb := s.Ctrl.UpsertPriceItem(body)
	s.syncChatPrices()
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "price_item.upsert", body.ModelAlias, "")
	writeJSON(w, http.StatusOK, pb)
}

func (s *Server) handleDeletePriceItem(w http.ResponseWriter, r *http.Request) {
	model := r.PathValue("model")
	channelID := r.URL.Query().Get("channel_id")
	if !s.Ctrl.DeletePriceItem(model, channelID) {
		writeErr(w, http.StatusNotFound, "not_found", "price item not found")
		return
	}
	s.syncChatPrices()
	sess := sessionFrom(r.Context())
	s.audit(sess.Username, "price_item.delete", model, "")
	writeJSON(w, http.StatusOK, s.Ctrl.PriceBook())
}

func (s *Server) handleInvoiceLines(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	id := r.PathValue("id")
	lines, ok := s.Ctrl.InvoiceLines(sess.TenantID, id)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "invoice not found")
		return
	}
	writeJSON(w, http.StatusOK, lines)
}

func (s *Server) handleDeployment(w http.ResponseWriter, _ *http.Request) {
	mode := s.Ctrl.Store.DeploymentMode()
	writeJSON(w, http.StatusOK, map[string]any{
		"mode":             mode,
		"isolation":        "tenant_id",
		"isolation_strict": mode == "saas",
	})
}

func (s *Server) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	if s.Audit == nil {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	writeJSON(w, http.StatusOK, s.Audit.List(100))
}

func (s *Server) handleAdminUsageExport(w http.ResponseWriter, _ *http.Request) {
	s.writeUsageCSV(w, "")
}

func (s *Server) handleTenantUsageExport(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	s.writeUsageCSV(w, sess.TenantID)
}
