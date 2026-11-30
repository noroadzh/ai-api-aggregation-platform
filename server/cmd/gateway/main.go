package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/control"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/anthropic"
	openaiadapter "github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/ratelimit"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/interfaces/httpserver"
)

func main() {
	cfgPath := flag.String("config", "configs/gateway.example.yaml", "path to gateway config YAML")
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

	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient), anthropic.New(http.DefaultClient))
	meter := metering.NewMemory()
	chatSvc := chat.New(router, reg, meter)
	catalogSvc := catalog.New(aliasList(aliases))
	ctrl := control.New(store, meter)
	rl := ratelimit.NewMemory(120)
	srv := httpserver.New(auth, chatSvc, catalogSvc, meter, ctrl, rl)

	log.Printf("gateway listening on %s", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}

func aliasList(in []entity.ModelAlias) []entity.ModelAlias {
	return append([]entity.ModelAlias(nil), in...)
}
