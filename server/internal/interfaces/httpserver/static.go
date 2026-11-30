package httpserver

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// MountConsole serves the built web console (web/dist) with SPA fallback.
// API / health routes registered earlier take precedence on Go 1.22+ ServeMux.
func (s *Server) MountConsole(distDir string) {
	if distDir == "" {
		s.Mux.HandleFunc("GET /{$}", s.handleConsoleMissing)
		s.Mux.HandleFunc("GET /login", s.handleConsoleMissing)
		return
	}
	index := filepath.Join(distDir, "index.html")
	if _, err := os.Stat(index); err != nil {
		s.Mux.HandleFunc("GET /{$}", s.handleConsoleMissing)
		s.Mux.HandleFunc("GET /login", s.handleConsoleMissing)
		return
	}

	serveIndex := func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, index)
	}
	s.Mux.HandleFunc("GET /{$}", serveIndex)

	s.Mux.HandleFunc("GET /{path...}", func(w http.ResponseWriter, r *http.Request) {
		rel := r.PathValue("path")
		if rel == "" || strings.HasPrefix(rel, "api/") || strings.HasPrefix(rel, "v1/") {
			http.NotFound(w, r)
			return
		}
		clean := filepath.Clean("/" + rel)
		full := filepath.Join(distDir, clean)
		// Prevent path escape
		if !strings.HasPrefix(full, filepath.Clean(distDir)+string(os.PathSeparator)) && full != filepath.Clean(distDir) {
			http.NotFound(w, r)
			return
		}
		if fi, err := os.Stat(full); err == nil && !fi.IsDir() {
			http.ServeFile(w, r, full)
			return
		}
		serveIndex(w, r)
	})
}

func (s *Server) handleConsoleMissing(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`<!doctype html><meta charset="utf-8"><title>控制台未就绪</title>
<body style="font-family:system-ui;max-width:40rem;margin:3rem auto;line-height:1.5">
<h1>控制台静态资源未找到</h1>
<p>Gateway 已运行，但尚未挂载 <code>web/dist</code>。任选其一：</p>
<ol>
<li>开发：<code>cd web && npm run dev</code> → 打开 <a href="http://127.0.0.1:5173">http://127.0.0.1:5173</a></li>
<li>同端口访问：<code>cd web && npm run build</code> 后用 <code>go run ./cmd/gateway -web ../web/dist</code> 重启</li>
</ol>
<p>健康检查：<a href="/healthz">/healthz</a></p>
</body>`))
}
