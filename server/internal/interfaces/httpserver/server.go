package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/control"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/cache"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metrics"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/reqlog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/wallet"
)

type Server struct {
	Auth      port.Authenticator
	Chat      *chat.Service
	Catalog   *catalog.Service
	Meter     port.UsageMeter
	Ctrl      *control.Service
	RateLimit       port.RateLimiter
	TenantRateLimit port.RateLimiter // optional tenant-dimension RPM/TPM
	TenantModelRL   port.RateLimiter // optional tenant+model RPM/TPM
	BodyStore       *reqlog.BodyStore
	Balance         port.BalanceBook
	Audit     port.AuditLog
	Alerter   port.Alerter
	Wallet            *wallet.Store
	OIDC              *conf.OIDC
	ExposeVerifyToken bool
	BalanceWarnMicro int64
	FallbackModel    string
	Concurrent       interface {
		Acquire(keyID string) bool
		Release(keyID string)
	}
	RespCache *cache.ResponseCache
	Budget interface {
		Enabled() bool
		Allow(scopeID string, estimateTokens int) bool
		Commit(scopeID string, actualTokens int)
		CommitFull(scopeID string, actualTokens int, amountMicro int64)
	}
	Safety interface {
		Check(ctx context.Context, tenantID, keyID, model string, texts []string) error
	}
	Risk interface {
		Observe(tenantID, keyID string, success bool)
		NoteRPMBurst(tenantID, keyID string, denies int)
	}
	EmbedFn     func(ctx context.Context, p entity.Principal, body json.RawMessage) (any, int, error)
	ImageFn     func(ctx context.Context, p entity.Principal, body json.RawMessage) (any, int, error)
	ImageEditFn func(ctx context.Context, p entity.Principal, r *http.Request) (any, int, error)
	AudioFn     func(ctx context.Context, p entity.Principal, r *http.Request) (any, int, error)
	SpeechFn    func(ctx context.Context, p entity.Principal, body json.RawMessage) (data []byte, contentType string, code int, err error)
	Router      *routing.Router
	rpmDeny     map[string]int
	rpmDenyMu   sync.Mutex
	Mux         *http.ServeMux
	ready       readyState
	oidcMu      sync.RWMutex
	oidcRT      *oidcRuntime
}

func New(auth port.Authenticator, chatSvc *chat.Service, catalogSvc *catalog.Service, meter port.UsageMeter, ctrl *control.Service, rl port.RateLimiter) *Server {
	s := &Server{Auth: auth, Chat: chatSvc, Catalog: catalogSvc, Meter: meter, RateLimit: rl, Mux: http.NewServeMux()}
	s.Mux.HandleFunc("GET /healthz", s.handleHealthz)
	s.Mux.HandleFunc("GET /readyz", s.handleReadyz)
	s.rpmDeny = make(map[string]int)
	s.Mux.HandleFunc("GET /v1/models", s.withAuth(s.handleModels))
	s.Mux.HandleFunc("POST /v1/chat/completions", s.withAuth(s.handleChat))
	s.Mux.HandleFunc("POST /v1/embeddings", s.withAuth(s.handleEmbeddings))
	s.Mux.HandleFunc("POST /v1/images/generations", s.withAuth(s.handleImages))
	s.Mux.HandleFunc("POST /v1/images/edits", s.withAuth(s.handleImageEdits))
	s.Mux.HandleFunc("POST /v1/audio/transcriptions", s.withAuth(s.handleAudioTranscriptions))
	s.Mux.HandleFunc("POST /v1/audio/speech", s.withAuth(s.handleAudioSpeech))
	s.mountControl(ctrl)
	s.mountWallet()
	s.mountOIDC()
	s.Mux.Handle("GET /metrics", metrics.Handler())
	// Console static routes are mounted later via MountConsole so API patterns win.
	return s
}

func (s *Server) Handler() http.Handler { return s.Mux }

// ReadyChecks are optional dependency probes for /readyz.
type ReadyChecks struct {
	PingPostgres func(context.Context) error
	PingRedis    func(context.Context) error
}

func (s *Server) SetReadyChecks(c ReadyChecks) {
	s.ready = readyState{PingPostgres: c.PingPostgres, PingRedis: c.PingRedis}
}

func (s *Server) SetBalance(b port.BalanceBook) {
	s.Balance = b
}

func (s *Server) SetAudit(a port.AuditLog) {
	s.Audit = a
}

func (s *Server) SetAlerter(a port.Alerter) {
	s.Alerter = a
}

func (s *Server) audit(actor, action, target, digest string) {
	if s.Audit != nil {
		s.Audit.Append(actor, action, target, digest)
	}
}

func (s *Server) alert(ev entity.AlertEvent) {
	if s.Alerter != nil {
		s.Alerter.Notify(ev)
	}
}

type readyState struct {
	PingPostgres func(context.Context) error
	PingRedis    func(context.Context) error
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if s.ready.PingPostgres != nil {
		if err := s.ready.PingPostgres(ctx); err != nil {
			writeErr(w, http.StatusServiceUnavailable, "not_ready", "postgres unavailable")
			return
		}
	}
	if s.ready.PingRedis != nil {
		if err := s.ready.PingRedis(ctx); err != nil {
			writeErr(w, http.StatusServiceUnavailable, "not_ready", "redis unavailable")
			return
		}
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

type ctxKey int

const principalKey ctxKey = 1

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, err := s.Auth.AuthenticateBearer(r.Header.Get("Authorization"))
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "invalid_api_key", "Invalid API key")
			return
		}
		if s.TenantRateLimit != nil && p.TenantID != "" && !s.TenantRateLimit.Allow("tenant:"+p.TenantID) {
			s.alert(entity.AlertEvent{
				Type: "rate_limit_exceeded", Severity: "warning", Message: "tenant RPM exceeded",
				TenantID: p.TenantID, KeyID: p.KeyID,
			})
			writeErr(w, http.StatusTooManyRequests, "rate_limit_exceeded", "tenant rate limit exceeded")
			return
		}
		if s.RateLimit != nil && !s.RateLimit.Allow(p.KeyID) {
			s.alert(entity.AlertEvent{
				Type: "rate_limit_exceeded", Severity: "warning", Message: "RPM exceeded",
				TenantID: p.TenantID, KeyID: p.KeyID,
			})
			s.rpmDenyMu.Lock()
			s.rpmDeny[p.KeyID]++
			denies := s.rpmDeny[p.KeyID]
			s.rpmDenyMu.Unlock()
			if s.Risk != nil {
				s.Risk.NoteRPMBurst(p.TenantID, p.KeyID, denies)
			}
			writeErr(w, http.StatusTooManyRequests, "rate_limit_exceeded", "rate limit exceeded")
			return
		}
		s.rpmDenyMu.Lock()
		s.rpmDeny[p.KeyID] = 0
		s.rpmDenyMu.Unlock()
		ctx := context.WithValue(r.Context(), principalKey, p)
		next(w, r.WithContext(ctx))
	}
}

func principalFrom(ctx context.Context) entity.Principal {
	p, _ := ctx.Value(principalKey).(entity.Principal)
	return p
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	type item struct {
		ID     string `json:"id"`
		Object string `json:"object"`
	}
	aliases := s.Catalog.ListAliases()
	data := make([]item, 0, len(aliases))
	for _, a := range aliases {
		data = append(data, item{ID: a.Alias, Object: "model"})
	}
	writeJSON(w, http.StatusOK, map[string]any{"object": "list", "data": data})
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("X-Request-Id", reqID)
	p := principalFrom(r.Context())
	start := time.Now()

	var req entity.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	if s.BodyStore != nil {
		snippet := req.Model
		if len(req.Messages) > 0 {
			snippet = reqlog.Redact(req.Messages[0].Content, 64)
		}
		s.BodyStore.Put(reqID, snippet)
	}
	if s.TenantModelRL != nil && p.TenantID != "" && req.Model != "" {
		dim := "tenant:" + p.TenantID + ":model:" + req.Model
		if !s.TenantModelRL.Allow(dim) {
			writeErr(w, http.StatusTooManyRequests, "rate_limit_exceeded", "tenant model rate limit exceeded")
			return
		}
	}
	if !authn.AllowModel(p, req.Model) {
		writeErr(w, http.StatusForbidden, "model_not_allowed", "model not allowed for this key")
		return
	}
	if !authn.AllowIP(p, clientIP(r)) {
		writeErr(w, http.StatusForbidden, "ip_not_allowed", "client IP not allowed for this key")
		return
	}
	if s.Concurrent != nil {
		if !s.Concurrent.Acquire(p.KeyID) {
			if s.FallbackModel != "" && req.Model != s.FallbackModel {
				req.Model = s.FallbackModel
			} else {
				writeErr(w, http.StatusTooManyRequests, "rate_limit_exceeded", "concurrency limit exceeded")
				return
			}
		} else {
			defer s.Concurrent.Release(p.KeyID)
		}
	}

	if !s.hasCredit(p.TenantID) {
		s.alert(entity.AlertEvent{
			Type: "insufficient_quota", Severity: "critical", Message: "tenant balance exhausted",
			TenantID: p.TenantID, KeyID: p.KeyID,
		})
		writeErr(w, http.StatusPaymentRequired, "insufficient_quota", "insufficient quota")
		return
	}

	estimate := chat.EstimateTokens(req)
	if s.Budget != nil && s.Budget.Enabled() {
		for _, scope := range s.budgetScopes(p) {
			if !s.Budget.Allow(scope, estimate) {
				s.alert(entity.AlertEvent{
					Type: "insufficient_quota", Severity: "warning", Message: "request/token budget exceeded",
					TenantID: p.TenantID, KeyID: p.KeyID,
					Meta: map[string]any{"project_id": p.ProjectID, "scope": scope},
				})
				writeErr(w, http.StatusPaymentRequired, "insufficient_quota", "request or token budget exceeded")
				return
			}
		}
	}
	if s.Safety != nil {
		texts := make([]string, 0, len(req.Messages))
		for _, m := range req.Messages {
			texts = append(texts, m.Content)
		}
		if err := s.Safety.Check(r.Context(), p.TenantID, p.KeyID, req.Model, texts); err != nil {
			writeErr(w, http.StatusBadRequest, "content_blocked", err.Error())
			return
		}
	}
	if s.TenantRateLimit != nil && p.TenantID != "" && !s.TenantRateLimit.ReserveTPM("tenant:"+p.TenantID, estimate) {
		writeErr(w, http.StatusTooManyRequests, "rate_limit_exceeded", "tenant token rate limit exceeded")
		return
	}
	if s.TenantModelRL != nil && p.TenantID != "" && req.Model != "" {
		dim := "tenant:" + p.TenantID + ":model:" + req.Model
		if !s.TenantModelRL.ReserveTPM(dim, estimate) {
			writeErr(w, http.StatusTooManyRequests, "rate_limit_exceeded", "tenant model token rate limit exceeded")
			return
		}
	}
	if s.RateLimit != nil && !s.RateLimit.ReserveTPM(p.KeyID, estimate) {
		s.alert(entity.AlertEvent{
			Type: "rate_limit_exceeded", Severity: "warning", Message: "TPM exceeded",
			TenantID: p.TenantID, KeyID: p.KeyID,
		})
		writeErr(w, http.StatusTooManyRequests, "rate_limit_exceeded", "token rate limit exceeded")
		return
	}

	if req.Stream {
		s.handleChatStream(w, r, reqID, p, req, estimate)
		metrics.ObserveChatDuration(time.Since(start).Seconds())
		return
	}

	cacheKey := ""
	if s.RespCache != nil {
		cacheKey = s.RespCache.Key(p.TenantID, req)
		if cached, ok := s.RespCache.Get(cacheKey); ok {
			metrics.ObserveChatDuration(time.Since(start).Seconds())
			metrics.IncChat("ok")
			w.Header().Set("X-Cache", "HIT")
			writeJSON(w, http.StatusOK, cached)
			return
		}
	}

	res, err := s.Chat.Complete(r.Context(), p, reqID, req)
	metrics.ObserveChatDuration(time.Since(start).Seconds())
	if err != nil {
		metrics.IncChat("error")
		if s.Risk != nil {
			s.Risk.Observe(p.TenantID, p.KeyID, false)
		}
		writeDomainErr(w, err)
		return
	}
	metrics.IncChat("ok")
	if s.Risk != nil {
		s.Risk.Observe(p.TenantID, p.KeyID, true)
	}
	if s.RespCache != nil && cacheKey != "" {
		s.RespCache.Put(cacheKey, res.Response)
		w.Header().Set("X-Cache", "MISS")
	}
	s.setRoutingDebugHeaders(w, r, res.Strategy, res.ChannelID, res.CandidateIDs)
	s.settleQuota(p, reqID, estimate)
	writeJSON(w, http.StatusOK, res.Response)
}

func (s *Server) setRoutingDebugHeaders(w http.ResponseWriter, r *http.Request, strategy, channelID string, candidates []string) {
	if r.Header.Get("X-Debug-Routing") != "1" {
		return
	}
	if strategy == "" {
		strategy = "weight"
	}
	w.Header().Set("X-Routing-Strategy", strategy)
	w.Header().Set("X-Routing-Channel", channelID)
	w.Header().Set("X-Routing-Candidates", strings.Join(candidates, ","))
}

func (s *Server) warnLowBalance(p entity.Principal) {
	if s.BalanceWarnMicro <= 0 {
		return
	}
	var bal int64
	ok := false
	if s.Ctrl != nil && s.Ctrl.Users != nil {
		if b, _, found := s.Ctrl.Users.Balance(p.TenantID); found {
			bal, ok = b, true
		}
	}
	if !ok && s.Balance != nil && s.Balance.Enabled() {
		// BalanceBook has no Get; skip warn when only memory book without Users.
		return
	}
	if ok && bal < s.BalanceWarnMicro {
		s.alert(entity.AlertEvent{
			Type: "balance_low", Severity: "warning",
			Message:  "tenant balance below warn threshold",
			TenantID: p.TenantID, KeyID: p.KeyID,
			Meta: map[string]any{"balance_micro": bal, "warn_micro": s.BalanceWarnMicro},
		})
	}
}

func (s *Server) hasCredit(tenantID string) bool {
	if s.Ctrl != nil && s.Ctrl.Users != nil {
		if _, _, ok := s.Ctrl.Users.Balance(tenantID); ok {
			return s.Ctrl.Users.HasCredit(tenantID)
		}
	}
	if s.Balance != nil && s.Balance.Enabled() {
		return s.Balance.HasCredit(tenantID)
	}
	return true
}

func (s *Server) settleQuota(p entity.Principal, reqID string, estimate int) {
	rec, ok := s.Meter.Get(reqID)
	if !ok {
		return
	}
	actual := rec.PromptTokens + rec.CompletionTokens
	if actual <= 0 {
		actual = estimate
	}
	if s.Budget != nil && rec.Status == "success" {
		for _, scope := range s.budgetScopes(p) {
			s.Budget.CommitFull(scope, actual, rec.SellMicro)
		}
	}
	if rec.Status == "success" && rec.SellMicro != 0 {
		if s.Ctrl != nil && s.Ctrl.Users != nil {
			if _, _, ok := s.Ctrl.Users.Balance(p.TenantID); ok {
				s.Ctrl.Users.Debit(p.TenantID, rec.SellMicro)
			} else if s.Balance != nil && s.Balance.Enabled() {
				s.Balance.Debit(p.TenantID, rec.SellMicro)
			}
		} else if s.Balance != nil && s.Balance.Enabled() {
			s.Balance.Debit(p.TenantID, rec.SellMicro)
		}
		s.warnLowBalance(p)
	}
	if s.RateLimit != nil && actual > estimate {
		s.RateLimit.AddTPM(p.KeyID, actual-estimate)
	}
}

func (s *Server) budgetScopes(p entity.Principal) []string {
	out := make([]string, 0, 4)
	if p.TenantID != "" {
		out = append(out, p.TenantID)
	}
	deptID := p.DepartmentID
	if deptID == "" && p.ProjectID != "" && s.Ctrl != nil && s.Ctrl.Store != nil {
		if proj, ok := s.Ctrl.Store.GetProject(p.TenantID, p.ProjectID); ok {
			deptID = proj.DepartmentID
		}
	}
	if deptID != "" {
		out = append(out, "department:"+deptID)
	}
	if p.ProjectID != "" {
		out = append(out, "project:"+p.ProjectID)
	}
	if p.KeyID != "" {
		out = append(out, "key:"+p.KeyID)
	}
	return out
}

func (s *Server) handleChatStream(w http.ResponseWriter, r *http.Request, reqID string, p entity.Principal, req entity.ChatRequest, estimate int) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "internal_error", "streaming unsupported")
		return
	}
	streamStart := time.Now()
	stream, err := s.Chat.Stream(r.Context(), p, reqID, req)
	if err != nil {
		writeDomainErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	s.setRoutingDebugHeaders(w, r, stream.Strategy, stream.ChannelID, stream.CandidateIDs)
	w.WriteHeader(http.StatusOK)
	ttftDone := false
	for ev := range stream.Events {
		if ev.Err != nil {
			return
		}
		if !ttftDone && len(ev.Data) > 0 {
			metrics.ObserveTTFT(time.Since(streamStart).Seconds())
			ttftDone = true
		}
		if ev.Done {
			s.settleQuota(p, reqID, estimate)
			_, _ = w.Write([]byte("data: [DONE]\n\n"))
			flusher.Flush()
			return
		}
		_, _ = w.Write([]byte("data: "))
		_, _ = w.Write(ev.Data)
		_, _ = w.Write([]byte("\n\n"))
		flusher.Flush()
	}
}

type statusError interface {
	error
	Status() int
}

func writeDomainErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errs.ErrInvalidModel):
		writeErr(w, http.StatusBadRequest, "invalid_model", "unknown model")
	case errors.Is(err, errs.ErrNoAvailableChannel):
		writeErr(w, http.StatusServiceUnavailable, "no_available_channel", "no available channel")
	case errors.Is(err, errs.ErrInvalidAPIKey):
		writeErr(w, http.StatusUnauthorized, "invalid_api_key", "Invalid API key")
	case errors.Is(err, errs.ErrRateLimitExceeded):
		writeErr(w, http.StatusTooManyRequests, "rate_limit_exceeded", "rate limit exceeded")
	case errors.Is(err, errs.ErrInsufficientQuota):
		writeErr(w, http.StatusPaymentRequired, "insufficient_quota", "insufficient quota")
	default:
		msg := err.Error()
		writeErr(w, http.StatusBadGateway, "upstream_error", msg)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{
			"message": message,
			"type":    "invalid_request_error",
			"code":    code,
		},
	})
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format("150405.000000000")))
	}
	return hex.EncodeToString(b[:])
}
