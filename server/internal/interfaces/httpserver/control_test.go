package httpserver_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/control"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	openaiadapter "github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/interfaces/httpserver"
)

func buildWithControl(t *testing.T) *httptest.Server {
	t.Helper()
	cfg := &conf.File{
		APIKeys:      []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
		ModelAliases: []conf.ModelAlias{{Alias: "gpt-demo", Channels: []string{"c1"}}},
		Channels:     []conf.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "up", Weight: 1, Priority: 1, Enabled: true}},
		ConsoleUsers: []conf.ConsoleUser{{Username: "admin", Password: "admin-demo", Role: "operator", TenantID: "platform"}},
	}
	auth := authn.NewStore(cfg.APIKeys)
	router := routing.New(cfg.DomainAliases(), cfg.DomainChannels(), nil)
	var store *controlstore.Memory
	store = controlstore.NewMemory(cfg, auth, func() {
		a, c := store.Snapshot()
		router.Replace(a, c)
	})
	meter := metering.NewMemory()
	ctrl := control.New(store, meter)
	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient))
	srv := httpserver.New(auth, chat.New(router, reg, meter), catalog.New(cfg.DomainAliases()), meter, ctrl, nil)
	return httptest.NewServer(srv.Handler())
}

func TestAdminLoginAndListChannels(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()

	res, err := http.Post(ts.URL+"/api/admin/login", "application/json", bytes.NewBufferString(`{"username":"admin","password":"admin-demo"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("login %d", res.StatusCode)
	}
	var login struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(res.Body).Decode(&login)
	if login.Token == "" {
		t.Fatal("empty token")
	}

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/admin/channels", nil)
	req.Header.Set("Authorization", "Bearer "+login.Token)
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("channels %d", res2.StatusCode)
	}
	var channels []map[string]any
	_ = json.NewDecoder(res2.Body).Decode(&channels)
	if len(channels) != 1 {
		t.Fatalf("got %d", len(channels))
	}
	if _, ok := channels[0]["api_key"]; ok {
		t.Fatal("secret leaked")
	}
}
