package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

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
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/postgres"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/anthropic"
	openaiadapter "github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/ratelimit"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/interfaces/httpserver"
)

func main() {
	cfgPath := flag.String("config", "configs/gateway.example.yaml", "path to gateway config YAML")
	migrationsDir := flag.String("migrations", "migrations", "path to SQL migrations directory")
	webDist := flag.String("web", "", "path to web/dist (console). Empty = auto-detect")
	flag.Parse()

	cfg, err := conf.Load(*cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	auth := authn.NewStore(cfg.APIKeys)
	router := routing.New(cfg.DomainAliases(), cfg.DomainChannels(), nil)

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

	if cfg.Redis.Addr != "" {
		rrl, err := ratelimit.NewRedis(cfg.Redis.Addr, cfg.RateLimit.RPM, cfg.RateLimit.TPM)
		if err != nil {
			log.Fatalf("redis: %v", err)
		}
		rl = rrl
		ready.PingRedis = rrl.Ping
		log.Printf("rate limit: redis rpm=%d tpm=%d", cfg.RateLimit.RPM, cfg.RateLimit.TPM)
	} else {
		rl = ratelimit.NewMemory(cfg.RateLimit.RPM, cfg.RateLimit.TPM)
		log.Printf("rate limit: memory rpm=%d tpm=%d", cfg.RateLimit.RPM, cfg.RateLimit.TPM)
	}

	bal := balance.NewMemory(cfg.Tenants)
	if bal.Enabled() {
		log.Printf("balance: enabled for %d tenants", len(cfg.Tenants))
	} else {
		log.Printf("balance: unlimited (no tenants configured)")
	}

	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient), anthropic.New(http.DefaultClient))
	prices := cfg.DomainPriceBook()
	chatSvc := chat.New(router, reg, meter, prices)
	catalogSvc := catalog.New(aliasList(aliases))
	ctrl := control.New(store, meter, prices)
	users := userstore.NewMemory(cfg)
	if db != nil {
		if err := users.AttachDB(db); err != nil {
			log.Fatalf("users persist: %v", err)
		}
		log.Printf("users: postgres-backed")
	} else {
		log.Printf("users: memory")
	}
	ctrl.SetUsers(users)
	log.Printf("auth: allow_register=%v users=%d", cfg.Auth.AllowRegister, len(users.List()))
	srv := httpserver.New(auth, chatSvc, catalogSvc, meter, ctrl, rl)
	srv.SetBalance(bal)
	srv.SetAudit(audit.NewMemory())
	if cfg.Alerts.WebhookURL != "" {
		srv.SetAlerter(alert.NewWebhook(cfg.Alerts.WebhookURL))
		log.Printf("alerts: webhook configured")
	} else {
		srv.SetAlerter(alert.Nop{})
		log.Printf("alerts: webhook disabled")
	}
	srv.SetReadyChecks(ready)

	dist := resolveWebDist(*webDist)
	srv.MountConsole(dist)
	if dist != "" {
		log.Printf("console static: %s", dist)
	} else {
		log.Printf("console static: not found (build web/ or pass -web); GET / will show setup hints")
	}

	log.Printf("gateway listening on %s", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, srv.Handler()); err != nil {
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
