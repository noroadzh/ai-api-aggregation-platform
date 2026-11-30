package httpserver

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
)

func (s *Server) handleImages(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "cannot read body")
		return
	}
	var peek struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
	}
	_ = json.Unmarshal(body, &peek)
	if !authn.AllowModel(p, peek.Model) {
		writeErr(w, http.StatusForbidden, "model_not_allowed", "model not allowed for this key")
		return
	}
	if !authn.AllowIP(p, clientIP(r)) {
		writeErr(w, http.StatusForbidden, "ip_not_allowed", "client IP not allowed for this key")
		return
	}
	if s.Safety != nil && peek.Prompt != "" {
		if err := s.Safety.Check(r.Context(), p.TenantID, p.KeyID, peek.Model, []string{peek.Prompt}); err != nil {
			writeErr(w, http.StatusBadRequest, "content_blocked", err.Error())
			return
		}
	}
	if s.ImageFn == nil {
		writeErr(w, http.StatusNotImplemented, "images_unavailable", "images adapter not configured")
		return
	}
	out, code, err := s.ImageFn(r.Context(), p, body)
	if err != nil {
		if code == 0 {
			code = http.StatusBadGateway
		}
		writeErr(w, code, "upstream_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}
