package httpserver

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
)

func (s *Server) handleEmbeddings(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "cannot read body")
		return
	}
	var peek struct {
		Model string `json:"model"`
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
	if s.EmbedFn == nil {
		writeErr(w, http.StatusNotImplemented, "embeddings_unavailable", "embeddings adapter not configured")
		return
	}
	out, code, err := s.EmbedFn(r.Context(), p, body)
	if err != nil {
		if code == 0 {
			code = http.StatusBadGateway
		}
		writeErr(w, code, "upstream_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	host := r.RemoteAddr
	for i := len(host) - 1; i >= 0; i-- {
		if host[i] == ':' {
			return host[:i]
		}
	}
	return host
}
