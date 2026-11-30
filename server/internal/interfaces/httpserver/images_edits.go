package httpserver

import (
	"net/http"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
)

func (s *Server) handleImageEdits(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if !authn.AllowIP(p, clientIP(r)) {
		writeErr(w, http.StatusForbidden, "ip_not_allowed", "client IP not allowed for this key")
		return
	}
	if s.ImageEditFn == nil {
		writeErr(w, http.StatusNotImplemented, "images_edits_unavailable", "images edits adapter not configured")
		return
	}
	out, code, err := s.ImageEditFn(r.Context(), p, r)
	if err != nil {
		if code == 0 {
			code = http.StatusBadGateway
		}
		writeErr(w, code, "upstream_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}
