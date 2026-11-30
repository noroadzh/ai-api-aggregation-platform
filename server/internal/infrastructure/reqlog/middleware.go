package reqlog

import (
	"log"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	Enabled         bool
	RedactMessages  bool
	MaxMessageChars int
}

// Middleware logs method/path/status/duration with X-Request-Id. Never logs Authorization.
func Middleware(cfg Config, next http.Handler) http.Handler {
	if !cfg.Enabled {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusWriter{ResponseWriter: w, code: 200}
		next.ServeHTTP(rw, r)
		reqID := rw.Header().Get("X-Request-Id")
		if reqID == "" {
			reqID = r.Header.Get("X-Request-Id")
		}
		path := r.URL.Path
		// Avoid logging query secrets; keep path only.
		log.Printf("access method=%s path=%s status=%d dur_ms=%d request_id=%s redact=%v",
			r.Method, path, rw.code, time.Since(start).Milliseconds(), reqID, cfg.RedactMessages)
	})
}

// Redact truncates or masks message content for optional debug dumps.
func Redact(s string, maxChars int) string {
	s = strings.TrimSpace(s)
	if maxChars <= 0 {
		return "[redacted]"
	}
	if len(s) <= maxChars {
		return s
	}
	return s[:maxChars] + "…"
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}
