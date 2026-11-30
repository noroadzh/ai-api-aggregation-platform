package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/control"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/alert"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/audit"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	openaiadapter "github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/wallet"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/interfaces/httpserver"
)

type harness struct {
	URL    string
	Server *httptest.Server
	Users  *userstore.Memory
	Wallet *wallet.Store
}

func startHarness(t *testing.T, upstreamURL string, client *http.Client, mutate func(*conf.File)) *harness {
	t.Helper()
	if client == nil {
		client = http.DefaultClient
	}
	cfg := &conf.File{
		Auth:         conf.Auth{AllowRegister: true, RegisterBonusMicro: 0},
		APIKeys:      []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
		ModelAliases: []conf.ModelAlias{{Alias: "gpt-demo", Channels: []string{"c1"}}},
		Channels: []conf.Channel{
			{ID: "c1", Provider: "openai", BaseURL: upstreamURL, APIKey: "up", Weight: 1, Priority: 1, Enabled: true},
		},
		Users: []conf.SeedUser{
			{Username: "admin", Password: "admin-demo", Role: "admin", TenantID: "platform"},
			{Username: "tenant", Password: "tenant-demo", Role: "user", TenantID: "t1", BalanceMicro: 100_000_000},
		},
	}
	if mutate != nil {
		mutate(cfg)
	}
	auth := authn.NewStore(cfg.APIKeys)
	router := routing.New(cfg.DomainAliases(), cfg.DomainChannels(), nil)
	var store *controlstore.Memory
	store = controlstore.NewMemory(cfg, auth, func() {
		a, c := store.Snapshot()
		router.Replace(a, c)
	})
	meter := metering.NewMemory()
	prices := cfg.DomainPriceBook()
	reg := provider.NewRegistry(openaiadapter.New(client))
	chatSvc := chat.New(router, reg, meter, prices)
	chatSvc.SetObserver(alert.NewRules(3, alert.Nop{}))
	ctrl := control.New(store, meter, prices)
	users := userstore.NewMemory(cfg)
	ctrl.SetUsers(users)
	srv := httpserver.New(auth, chatSvc, catalog.New(cfg.DomainAliases()), meter, ctrl, nil)
	srv.ExposeVerifyToken = cfg.Auth.ExposeVerifyToken
	srv.SetAudit(audit.NewMemory())
	wallets := wallet.New()
	srv.SetWallet(wallets)
	if cfg.Auth.OIDC.Issuer != "" {
		o := cfg.Auth.OIDC
		srv.SetOIDC(&o)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return &harness{URL: ts.URL, Server: ts, Users: users, Wallet: wallets}
}

func login(t *testing.T, base, user, pass string) string {
	t.Helper()
	res, err := http.Post(base+"/api/auth/login", "application/json", bytes.NewBufferString(`{"username":"`+user+`","password":"`+pass+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("login %d", res.StatusCode)
	}
	var body struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(res.Body).Decode(&body)
	if body.Token == "" {
		t.Fatal("empty token")
	}
	return body.Token
}

func doJSON(t *testing.T, method, url, token, body string) *http.Response {
	t.Helper()
	var r *http.Request
	var err error
	if body == "" {
		r, err = http.NewRequest(method, url, nil)
	} else {
		r, err = http.NewRequest(method, url, bytes.NewBufferString(body))
		r.Header.Set("Content-Type", "application/json")
	}
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	return res
}
