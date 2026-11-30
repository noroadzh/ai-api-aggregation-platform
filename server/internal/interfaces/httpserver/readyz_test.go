package httpserver_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	openaiadapter "github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/interfaces/httpserver"
)

func TestReadyzOKWithoutDeps(t *testing.T) {
	cfg := &conf.File{APIKeys: []conf.APIKeyPlain{{ID: "k", TenantID: "t", Key: "sk", Prefix: "sk"}}}
	auth := authn.NewStore(cfg.APIKeys)
	router := routing.New(nil, nil, nil)
	meter := metering.NewMemory()
	srv := httpserver.New(auth, chat.New(router, provider.NewRegistry(openaiadapter.New(http.DefaultClient)), meter, cfg.DomainPriceBook()), catalog.New(nil), meter, nil, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	res, err := http.Get(ts.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("%d", res.StatusCode)
	}
}

func TestReadyzFailsWhenPostgresProbeFails(t *testing.T) {
	cfg := &conf.File{APIKeys: []conf.APIKeyPlain{{ID: "k", TenantID: "t", Key: "sk", Prefix: "sk"}}}
	auth := authn.NewStore(cfg.APIKeys)
	router := routing.New(nil, nil, nil)
	meter := metering.NewMemory()
	srv := httpserver.New(auth, chat.New(router, provider.NewRegistry(openaiadapter.New(http.DefaultClient)), meter, cfg.DomainPriceBook()), catalog.New(nil), meter, nil, nil)
	srv.SetReadyChecks(httpserver.ReadyChecks{
		PingPostgres: func(context.Context) error { return errors.New("down") },
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	res, err := http.Get(ts.URL + "/readyz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 503 {
		t.Fatalf("%d", res.StatusCode)
	}
}
