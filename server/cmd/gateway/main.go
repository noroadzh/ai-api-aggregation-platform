package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/control"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/alert"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/audit"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/balance"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/contentsafety"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metrics"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/postgres"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/quota"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/risk"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/license"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/anthropic"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/azure"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/bedrock"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/gemini"
	openaiadapter "github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/ratelimit"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/reqlog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/secrets"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/sessions"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/wallet"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/interfaces/httpserver"
)

type channelObs struct {
	rules  *alert.Rules
	health *routing.Health
}

func (o channelObs) ChannelFailed(id string) {
	metrics.IncChannelFail(id)
	if o.rules != nil {
		o.rules.ChannelFailed(id)
	}
	if o.health != nil {
		o.health.Fail(id)
	}
}

func (o channelObs) ChannelOK(id string) {
	metrics.IncChannelOK(id)
	if o.rules != nil {
		o.rules.ChannelOK(id)
	}
	if o.health != nil {
		o.health.OK(id)
	}
}

func main() {
	cfgPath := flag.String("config", "configs/gateway.example.yaml", "path to gateway config YAML")
	migrationsDir := flag.String("migrations", "migrations", "path to SQL migrations directory")
	webDist := flag.String("web", "", "path to web/dist (console). Empty = auto-detect")
	flag.Parse()

	cfg, err := conf.Load(*cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.Auth.OIDC.AllowDevBypass {
		log.Printf("WARN: auth.oidc.allow_dev_bypass enabled — disable in production")
	}
	if cfg.Auth.ExposeVerifyToken {
		log.Printf("WARN: auth.expose_verify_token enabled — disable in production")
	}
	if cfg.ContentSafety.Enabled && cfg.ContentSafety.WebhookURL == "" {
		log.Fatalf("content_safety.enabled requires content_safety.webhook_url")
	}

	if cfg.Deployment.Mode == "private" && (cfg.License.ExpiresAt != "" || cfg.License.Mode != "") {
		info := license.Info{
			Mode: cfg.License.Mode, InstanceID: cfg.License.InstanceID,
			MaxNodes: cfg.License.MaxNodes, VolumeTokenYear: cfg.License.VolumeTokenYear,
		}
		if cfg.License.ExpiresAt != "" {
			t, err := time.Parse(time.RFC3339, cfg.License.ExpiresAt)
			if err != nil {
				log.Fatalf("license.expires_at: %v", err)
			}
			info.ExpiresAt = t
		}
		if err := info.Valid(time.Now().UTC()); err != nil {
			log.Fatalf("license: %v", err)
		}
		if info.ExpiringSoon(time.Now().UTC(), 30*24*time.Hour) {
			log.Printf("WARN: license expires soon at %s", info.ExpiresAt.Format(time.RFC3339))
		}
		log.Printf("license: mode=%s instance=%s ok", info.Mode, info.InstanceID)
	}

	auth := authn.NewStore(cfg.APIKeys)
	router := routing.New(cfg.DomainAliases(), cfg.DomainChannels(), nil)
	router.SetStrategy(cfg.Routing.Strategy)

	var store *controlstore.Memory
	store = controlstore.NewMemory(cfg, auth, func() {
		aliases, channels := store.Snapshot()
		router.Replace(aliases, channels)
	})
	aliases, channels := store.Snapshot()
	router.Replace(aliases, channels)

	var (
		db    *sql.DB
		meter port.UsageMeter
		rl    port.RateLimiter
		ready httpserver.ReadyChecks
		box   *secrets.Box
	)

	if cfg.Postgres.DSN != "" {
		db, err = postgres.Open(cfg.Postgres.DSN)
		if err != nil {
			log.Fatalf("postgres: %v", err)
		}
		if err := postgres.MigrateDir(db, *migrationsDir); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		meter = metering.NewPostgres(db)
		ready.PingPostgres = func(ctx context.Context) error { return db.PingContext(ctx) }
		log.Printf("usage meter: postgres")
	} else {
		meter = metering.NewMemory()
		log.Printf("usage meter: memory")
	}

	if cfg.Secrets.KEK != "" {
		box, err = secrets.NewBox(cfg.Secrets.KEK)
		if err != nil {
			log.Fatalf("secrets kek: %v", err)
		}
		log.Printf("channel secrets: kek configured")
	}

	if db != nil {
		if err := auth.AttachDB(db); err != nil {
			log.Fatalf("api keys persist: %v", err)
		}
		for _, k := range cfg.APIKeys {
			if k.Key == "" {
				continue
			}
			prefix := k.Prefix
			if prefix == "" && len(k.Key) >= 7 {
				prefix = k.Key[:7]
			}
			_ = auth.PersistKey(k.ID, k.TenantID, k.ID, k.Key, prefix, "active")
		}
		if err := store.AttachPersistence(db, box); err != nil {
			log.Fatalf("control persist: %v", err)
		}
		aliases, channels = store.Snapshot()
		router.Replace(aliases, channels)
		log.Printf("api keys / invoices / channel secrets: postgres-backed")
	}

	var sessRedis *sessions.Redis
	if cfg.Redis.Addr != "" {
		rrl, err := ratelimit.NewRedis(cfg.Redis.Addr, cfg.RateLimit.RPM, cfg.RateLimit.TPM)
		if err != nil {
			log.Fatalf("redis: %v", err)
		}
		rl = rrl
		ready.PingRedis = rrl.Ping
		log.Printf("rate limit: redis rpm=%d tpm=%d", cfg.RateLimit.RPM, cfg.RateLimit.TPM)
		sessRedis, err = sessions.NewRedis(cfg.Redis.Addr)
		if err != nil {
			log.Fatalf("session redis: %v", err)
		}
		store.SetSessionStore(sessRedis)
		log.Printf("sessions: redis-backed")
	} else {
		rl = ratelimit.NewMemory(cfg.RateLimit.RPM, cfg.RateLimit.TPM)
		log.Printf("rate limit: memory rpm=%d tpm=%d", cfg.RateLimit.RPM, cfg.RateLimit.TPM)
		log.Printf("sessions: memory")
	}

	bal := balance.NewMemory(cfg.Tenants)
	if bal.Enabled() {
		log.Printf("balance: enabled for %d tenants", len(cfg.Tenants))
	} else {
		log.Printf("balance: unlimited (no tenants configured)")
	}

	health := routing.NewHealth(cfg.Alerts.CircuitFailures, time.Duration(cfg.Alerts.CircuitCooldownS)*time.Second)
	router.SetHealth(health)

	oa := openaiadapter.New(http.DefaultClient)
	reg := provider.NewRegistry(
		oa,
		openaiadapter.NewCompat(oa),
		anthropic.New(http.DefaultClient),
		azure.New(http.DefaultClient),
		gemini.New(http.DefaultClient),
		bedrock.New(http.DefaultClient),
	)
	prices := cfg.DomainPriceBook()
	chatSvc := chat.New(router, reg, meter, prices)
	chatSvc.SetFX(cfg.DomainFXRates())
	catalogSvc := catalog.New(aliasList(aliases))
	ctrl := control.New(store, meter, prices)
	users := userstore.NewMemory(cfg)
	if sessRedis != nil {
		users.SetSessionStore(sessRedis)
	}
	if db != nil {
		if err := users.AttachDB(db); err != nil {
			log.Fatalf("users persist: %v", err)
		}
		log.Printf("users: postgres-backed")
	} else {
		log.Printf("users: memory")
	}
	ctrl.SetUsers(users)
	chatSvc.SetTenantCurrency(func(tenantID string) string {
		if _, cur, ok := users.Balance(tenantID); ok && cur != "" {
			return cur
		}
		for _, t := range cfg.Tenants {
			if t.ID == tenantID && t.Currency != "" {
				return t.Currency
			}
		}
		return "USD"
	})
	log.Printf("auth: allow_register=%v require_email_verify=%v users=%d fx_rates=%d",
		cfg.Auth.AllowRegister, cfg.Auth.RequireEmailVerify, len(users.List()), len(cfg.FXRates))

	wallets := wallet.New()
	if db != nil {
		if err := wallets.AttachDB(db); err != nil {
			log.Fatalf("wallet persist: %v", err)
		}
		log.Printf("wallet: postgres-backed")
	} else {
		log.Printf("wallet: memory")
	}

	srv := httpserver.New(auth, chatSvc, catalogSvc, meter, ctrl, rl)
	srv.ExposeVerifyToken = cfg.Auth.ExposeVerifyToken
	srv.BalanceWarnMicro = cfg.Alerts.BalanceWarnMicro
	srv.FallbackModel = cfg.Routing.FallbackModel
	srv.Concurrent = ratelimit.NewConcurrency(cfg.RateLimit.Concurrency)
	pickOpenAICred := func() entity.ProviderCredential {
		_, channels := store.Snapshot()
		cred := entity.ProviderCredential{BaseURL: "https://api.openai.com", APIKey: ""}
		for _, ch := range channels {
			if ch.Provider == "openai" || ch.Provider == "openai_compatible" {
				return entity.ProviderCredential{BaseURL: ch.BaseURL, APIKey: ch.CredentialKey(0)}
			}
		}
		return cred
	}
	srv.EmbedFn = func(ctx context.Context, p entity.Principal, body json.RawMessage) (any, int, error) {
		var req openaiadapter.EmbedRequest
		if err := json.Unmarshal(body, &req); err != nil {
			return nil, http.StatusBadRequest, err
		}
		out, err := oa.Embeddings(ctx, pickOpenAICred(), req)
		if err != nil {
			return nil, http.StatusBadGateway, err
		}
		return out, http.StatusOK, nil
	}
	srv.ImageFn = func(ctx context.Context, p entity.Principal, body json.RawMessage) (any, int, error) {
		var req openaiadapter.ImageRequest
		if err := json.Unmarshal(body, &req); err != nil {
			return nil, http.StatusBadRequest, err
		}
		out, err := oa.Images(ctx, pickOpenAICred(), req)
		if err != nil {
			return nil, http.StatusBadGateway, err
		}
		return out, http.StatusOK, nil
	}
	srv.AudioFn = func(ctx context.Context, p entity.Principal, r *http.Request) (any, int, error) {
		ct := r.Header.Get("Content-Type")
		out, err := oa.Transcribe(ctx, pickOpenAICred(), ct, r.Body)
		if err != nil {
			if he, ok := err.(*openaiadapter.HTTPError); ok {
				return nil, he.StatusCode, err
			}
			return nil, http.StatusBadGateway, err
		}
		return out, http.StatusOK, nil
	}
	srv.SetBalance(bal)
	srv.SetAudit(audit.NewMemory())
	srv.SetWallet(wallets)
	if cfg.Auth.OIDC.Issuer != "" {
		o := cfg.Auth.OIDC
		srv.SetOIDC(&o)
		log.Printf("oidc: issuer configured")
	}
	var alerter port.Alerter = alert.Nop{}
	if cfg.Alerts.WebhookURL != "" {
		alerter = alert.NewWebhook(cfg.Alerts.WebhookURL)
		log.Printf("alerts: webhook configured")
	} else {
		log.Printf("alerts: webhook disabled")
	}
	srv.SetAlerter(alerter)
	bud := quota.NewBudget(cfg.Tenants)
	srv.Budget = bud
	store.SetBudgetHook(func(scopeID string, maxReq, maxTok, maxAmt int64) {
		bud.SetLimitsFull(scopeID, maxReq, maxTok, maxAmt)
	})
	srv.Safety = contentsafety.New(cfg.ContentSafety.Enabled, cfg.ContentSafety.WebhookURL)
	srv.Risk = risk.NewGuard(alerter)
	if cfg.ContentSafety.Enabled {
		log.Printf("content_safety: enabled webhook=%s", cfg.ContentSafety.WebhookURL)
	}
	failThresh := cfg.Alerts.CircuitFailures
	if failThresh <= 0 {
		failThresh = 3
	}
	rules := alert.NewRules(failThresh, alerter)
	chatSvc.SetObserver(channelObs{rules: rules, health: health})
	srv.SetReadyChecks(ready)

	dist := resolveWebDist(*webDist)
	srv.MountConsole(dist)
	if dist != "" {
		log.Printf("console static: %s", dist)
	} else {
		log.Printf("console static: not found (build web/ or pass -web); GET / will show setup hints")
	}

	handler := http.Handler(srv.Handler())
	if cfg.Logging.Access {
		handler = reqlog.Middleware(reqlog.Config{
			Enabled: true, RedactMessages: cfg.Logging.RedactMessages || cfg.Logging.MaxMessageChars == 0,
			MaxMessageChars: cfg.Logging.MaxMessageChars,
		}, handler)
		log.Printf("access log: enabled redact_messages=%v", cfg.Logging.RedactMessages || cfg.Logging.MaxMessageChars == 0)
	}

	log.Printf("gateway listening on %s (metrics /metrics)", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, handler); err != nil {
		log.Fatal(err)
	}
}

func aliasList(in []entity.ModelAlias) []entity.ModelAlias {
	return append([]entity.ModelAlias(nil), in...)
}

func resolveWebDist(explicit string) string {
	candidates := []string{}
	if explicit != "" {
		candidates = append(candidates, explicit)
	}
	candidates = append(candidates,
		filepath.Join("..", "web", "dist"),
		filepath.Join("web", "dist"),
		"dist",
	)
	for _, c := range candidates {
		index := filepath.Join(c, "index.html")
		if st, err := os.Stat(index); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(c)
			if err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}
