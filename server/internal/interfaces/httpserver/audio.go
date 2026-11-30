package httpserver

import (
	"net/http"
)

func (s *Server) handleAudioTranscriptions(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if s.AudioFn == nil {
		writeErr(w, http.StatusNotImplemented, "audio_unavailable", "audio adapter not configured")
		return
	}
	out, code, err := s.AudioFn(r.Context(), p, r)
	if err != nil {
		if code == 0 {
			code = http.StatusBadGateway
		}
		writeErr(w, code, "upstream_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}
