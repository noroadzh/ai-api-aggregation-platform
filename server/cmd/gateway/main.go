package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"net/http"
	"path/filepath"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/control"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/postgres"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/anthropic"
	openaiadapter "github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/ratelimit"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/interfaces/httpserver"
)

func main() {
	cfgPath := flag.String("config", "configs/gateway.example.yaml", "path to gateway config YAML")
	migrationsDir := flag.String("migrations", "migrations", "path to SQL migrations directory")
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
		db     *sql.DB
		meter  port.UsageMeter
		rl     port.RateLimiter
		ready  httpserver.ReadyChecks
	)

	if cfg.Postgres.DSN != "" {
		db, err = postgres.Open(cfg.Postgres.DSN)
		if err != nil {
			log.Fatalf("postgres: %v", err)
		}
		mig := filepath.Join(*migrationsDir, "001_init.sql")
		if err := postgres.Migrate(db, mig); err != nil {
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
		rrl, err := ratelimit.NewRedis(cfg.Redis.Addr, cfg.RateLimit.RPM)
		if err != nil {
			log.Fatalf("redis: %v", err)
		}
		rl = rrl
		ready.PingRedis = rrl.Ping
		log.Printf("rate limit: redis rpm=%d", cfg.RateLimit.RPM)
	} else {
		rl = ratelimit.NewMemory(cfg.RateLimit.RPM)
		log.Printf("rate limit: memory rpm=%d", cfg.RateLimit.RPM)
	}

	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient), anthropic.New(http.DefaultClient))
	chatSvc := chat.New(router, reg, meter)
	catalogSvc := catalog.New(aliasList(aliases))
	ctrl := control.New(store, meter)
	srv := httpserver.New(auth, chatSvc, catalogSvc, meter, ctrl, rl)
	srv.SetReadyChecks(ready)

	log.Printf("gateway listening on %s", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}

func aliasList(in []entity.ModelAlias) []entity.ModelAlias {
	return append([]entity.ModelAlias(nil), in...)
}
