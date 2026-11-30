package httpserver_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/control"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/audit"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/wallet"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	openaiadapter "github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/interfaces/httpserver"
)

func buildWithControlCfg(t *testing.T, cfg *conf.File) *httptest.Server {
	t.Helper()
	if cfg == nil {
		cfg = &conf.File{}
	}
	if len(cfg.APIKeys) == 0 {
		cfg.APIKeys = []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}}
	}
	if len(cfg.ModelAliases) == 0 {
		cfg.ModelAliases = []conf.ModelAlias{{Alias: "gpt-demo", Channels: []string{"c1"}}}
	}
	if len(cfg.Channels) == 0 {
		cfg.Channels = []conf.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "up", Weight: 1, Priority: 1, Enabled: true}}
	}
	if len(cfg.ConsoleUsers) == 0 {
		cfg.ConsoleUsers = []conf.ConsoleUser{
			{Username: "admin", Password: "admin-demo", Role: "admin", TenantID: "platform"},
			{Username: "tenant", Password: "tenant-demo", Role: "tenant", TenantID: "t1"},
		}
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
	ctrl := control.New(store, meter, prices)
	users := userstore.NewMemory(cfg)
	ctrl.SetUsers(users)
	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient))
	srv := httpserver.New(auth, chat.New(router, reg, meter, prices), catalog.New(cfg.DomainAliases()), meter, ctrl, nil)
	srv.Router = router
	srv.SetAudit(audit.NewMemory())
	return httptest.NewServer(srv.Handler())
}

func buildWithControl(t *testing.T) *httptest.Server {
	return buildWithControlCfg(t, &conf.File{
		APIKeys:      []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
		ModelAliases: []conf.ModelAlias{{Alias: "gpt-demo", Channels: []string{"c1"}}},
		Channels:     []conf.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "up", Weight: 1, Priority: 1, Enabled: true}},
		ConsoleUsers: []conf.ConsoleUser{
			{Username: "admin", Password: "admin-demo", Role: "admin", TenantID: "platform"},
			{Username: "tenant", Password: "tenant-demo", Role: "tenant", TenantID: "t1"},
		},
	})
}

func loginToken(t *testing.T, ts *httptest.Server, path, user, pass string) string {
	t.Helper()
	res, err := http.Post(ts.URL+path, "application/json", bytes.NewBufferString(`{"username":"`+user+`","password":"`+pass+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("login %s %d", user, res.StatusCode)
	}
	var login struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(res.Body).Decode(&login)
	if login.Token == "" {
		t.Fatal("empty token")
	}
	return login.Token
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

func TestAdminPriceBooks(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()

	res, err := http.Post(ts.URL+"/api/admin/login", "application/json", bytes.NewBufferString(`{"username":"admin","password":"admin-demo"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var login struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(res.Body).Decode(&login)

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/admin/price-books", nil)
	req.Header.Set("Authorization", "Bearer "+login.Token)
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("price-books %d", res2.StatusCode)
	}
	var books []map[string]any
	_ = json.NewDecoder(res2.Body).Decode(&books)
	if len(books) != 1 {
		t.Fatalf("got %d books", len(books))
	}
	if books[0]["id"] != "pb_default" {
		t.Fatalf("id=%v", books[0]["id"])
	}
}

func TestAdminRoutingStrategy(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()
	tok := loginToken(t, ts, "/api/admin/login", "admin", "admin-demo")

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/admin/routing", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("get routing %d", res.StatusCode)
	}

	req2, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/admin/routing", bytes.NewBufferString(`{"strategy":"cost"}`))
	req2.Header.Set("Authorization", "Bearer "+tok)
	req2.Header.Set("Content-Type", "application/json")
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("put routing %d", res2.StatusCode)
	}
	var body map[string]any
	_ = json.NewDecoder(res2.Body).Decode(&body)
	if body["strategy"] != "cost" {
		t.Fatalf("got %v", body)
	}

	req3, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/admin/routing", bytes.NewBufferString(`{"alias_strategies":{"gpt-demo":"hybrid"}}`))
	req3.Header.Set("Authorization", "Bearer "+tok)
	req3.Header.Set("Content-Type", "application/json")
	res3, err := http.DefaultClient.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	defer res3.Body.Close()
	_ = json.NewDecoder(res3.Body).Decode(&body)
	as, _ := body["alias_strategies"].(map[string]any)
	if as["gpt-demo"] != "hybrid" {
		t.Fatalf("alias strategies %v", body)
	}
}

func TestTenantDepartments(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()
	tok := loginToken(t, ts, "/api/tenant/login", "tenant", "tenant-demo")

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/tenant/departments", bytes.NewBufferString(`{"name":"研发"}`))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("create dept %d", res.StatusCode)
	}
	var dept map[string]any
	_ = json.NewDecoder(res.Body).Decode(&dept)
	if dept["name"] != "研发" {
		t.Fatalf("%v", dept)
	}

	req2, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/tenant/departments", nil)
	req2.Header.Set("Authorization", "Bearer "+tok)
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	var list []map[string]any
	_ = json.NewDecoder(res2.Body).Decode(&list)
	if len(list) < 1 {
		t.Fatal("expected departments")
	}
}

func TestTenantRebuildInvoice(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()

	res, err := http.Post(ts.URL+"/api/tenant/login", "application/json", bytes.NewBufferString(`{"username":"tenant","password":"tenant-demo"}`))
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

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/tenant/invoices/rebuild", bytes.NewBufferString(`{"period":"2026-11"}`))
	req.Header.Set("Authorization", "Bearer "+login.Token)
	req.Header.Set("Content-Type", "application/json")
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("rebuild %d", res2.StatusCode)
	}
	var inv map[string]any
	_ = json.NewDecoder(res2.Body).Decode(&inv)
	if inv["period"] != "2026-11" {
		t.Fatalf("period=%v", inv["period"])
	}
	if inv["status"] != "issued" {
		t.Fatalf("status=%v", inv["status"])
	}
}

func TestTenantKeyIsolation(t *testing.T) {
	ts := buildWithControlCfg(t, &conf.File{
		Deployment: conf.Deployment{Mode: "saas"},
		APIKeys: []conf.APIKeyPlain{
			{ID: "ka", TenantID: "ta", Key: "sk-a", Prefix: "sk-a"},
			{ID: "kb", TenantID: "tb", Key: "sk-b", Prefix: "sk-b"},
		},
		ConsoleUsers: []conf.ConsoleUser{
			{Username: "a", Password: "a-demo", Role: "tenant", TenantID: "ta"},
			{Username: "b", Password: "b-demo", Role: "tenant", TenantID: "tb"},
		},
	})
	defer ts.Close()

	tokA := loginToken(t, ts, "/api/tenant/login", "a", "a-demo")
	tokB := loginToken(t, ts, "/api/tenant/login", "b", "b-demo")

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/tenant/keys", nil)
	req.Header.Set("Authorization", "Bearer "+tokA)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var keysA []map[string]any
	_ = json.NewDecoder(res.Body).Decode(&keysA)
	if len(keysA) != 1 || keysA[0]["id"] != "ka" {
		t.Fatalf("keysA=%v", keysA)
	}

	req2, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/tenant/keys/kb/revoke", nil)
	req2.Header.Set("Authorization", "Bearer "+tokA)
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 404 {
		t.Fatalf("cross revoke status=%d", res2.StatusCode)
	}

	req3, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/tenant/keys", nil)
	req3.Header.Set("Authorization", "Bearer "+tokB)
	res3, err := http.DefaultClient.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	defer res3.Body.Close()
	var keysB []map[string]any
	_ = json.NewDecoder(res3.Body).Decode(&keysB)
	if len(keysB) != 1 || keysB[0]["status"] != "active" {
		t.Fatalf("keysB=%v", keysB)
	}
}

func TestTenantProjectAndKeyBinding(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()
	tok := loginToken(t, ts, "/api/tenant/login", "tenant", "tenant-demo")

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/tenant/projects", bytes.NewBufferString(`{"name":"Dept A","max_requests":10,"max_tokens":1000}`))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("create project %d", res.StatusCode)
	}
	var proj map[string]any
	_ = json.NewDecoder(res.Body).Decode(&proj)
	pid, _ := proj["id"].(string)
	if pid == "" {
		t.Fatalf("proj=%v", proj)
	}

	req2, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/tenant/keys", bytes.NewBufferString(
		`{"name":"bound","project_id":"`+pid+`","max_tokens":100,"allowed_models":["gpt-demo"]}`))
	req2.Header.Set("Authorization", "Bearer "+tok)
	req2.Header.Set("Content-Type", "application/json")
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 201 {
		t.Fatalf("create key %d", res2.StatusCode)
	}
	var body map[string]any
	_ = json.NewDecoder(res2.Body).Decode(&body)
	key, _ := body["key"].(map[string]any)
	if key["project_id"] != pid {
		t.Fatalf("key=%v", body)
	}
	kid, _ := key["id"].(string)
	reqPatch, _ := http.NewRequest(http.MethodPatch, ts.URL+"/api/tenant/keys/"+kid,
		bytes.NewBufferString(`{"name":"bound2","max_tokens":50,"status":"disabled"}`))
	reqPatch.Header.Set("Authorization", "Bearer "+tok)
	reqPatch.Header.Set("Content-Type", "application/json")
	resPatch, err := http.DefaultClient.Do(reqPatch)
	if err != nil {
		t.Fatal(err)
	}
	defer resPatch.Body.Close()
	if resPatch.StatusCode != 200 {
		t.Fatalf("patch %d", resPatch.StatusCode)
	}
	var patched map[string]any
	_ = json.NewDecoder(resPatch.Body).Decode(&patched)
	if patched["status"] != "disabled" || patched["max_tokens"] != float64(50) {
		t.Fatalf("patched=%v", patched)
	}

	req3, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/tenant/exports/cost-by-project.csv", nil)
	req3.Header.Set("Authorization", "Bearer "+tok)
	res3, err := http.DefaultClient.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	defer res3.Body.Close()
	if res3.StatusCode != 200 {
		t.Fatalf("export %d", res3.StatusCode)
	}
}

func TestAdminDeploymentMode(t *testing.T) {
	ts := buildWithControlCfg(t, &conf.File{
		Deployment:   conf.Deployment{Mode: "saas"},
		APIKeys:      []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
		ConsoleUsers: []conf.ConsoleUser{{Username: "admin", Password: "admin-demo", Role: "admin", TenantID: "platform"}},
	})
	defer ts.Close()

	tok := loginToken(t, ts, "/api/admin/login", "admin", "admin-demo")
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/admin/deployment", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(res.Body).Decode(&body)
	if body["mode"] != "saas" {
		t.Fatalf("mode=%v", body["mode"])
	}
	if body["isolation_strict"] != true {
		t.Fatalf("strict=%v", body["isolation_strict"])
	}
}

func TestUsageIsolation(t *testing.T) {
	cfg := &conf.File{
		Deployment: conf.Deployment{Mode: "saas"},
		APIKeys:    []conf.APIKeyPlain{{ID: "k1", TenantID: "ta", Key: "sk-a", Prefix: "sk-a"}},
		ConsoleUsers: []conf.ConsoleUser{
			{Username: "a", Password: "a-demo", Role: "tenant", TenantID: "ta"},
			{Username: "b", Password: "b-demo", Role: "tenant", TenantID: "tb"},
		},
	}
	auth := authn.NewStore(cfg.APIKeys)
	router := routing.New(nil, nil, nil)
	store := controlstore.NewMemory(cfg, auth, nil)
	meter := metering.NewMemory()
	meter.Emit(entityUsage("r1", "ta"))
	meter.Emit(entityUsage("r2", "tb"))
	prices := cfg.DomainPriceBook()
	ctrl := control.New(store, meter, prices)
	ctrl.SetUsers(userstore.NewMemory(cfg))
	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient))
	srv := httpserver.New(auth, chat.New(router, reg, meter, prices), catalog.New(nil), meter, ctrl, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	tokA := loginToken(t, ts, "/api/tenant/login", "a", "a-demo")
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/tenant/usage", nil)
	req.Header.Set("Authorization", "Bearer "+tokA)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var summary struct {
		RequestCount int `json:"request_count"`
	}
	_ = json.NewDecoder(res.Body).Decode(&summary)
	if summary.RequestCount != 1 {
		t.Fatalf("count=%d", summary.RequestCount)
	}
}

func entityUsage(id, tenant string) entity.UsageRecord {
	return entity.UsageRecord{RequestID: id, TenantID: tenant, Status: "success", SellMicro: 100}
}

func TestUnifiedAuthLoginAndMe(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()

	res, err := http.Post(ts.URL+"/api/auth/login", "application/json", bytes.NewBufferString(`{"username":"admin","password":"admin-demo"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("login %d", res.StatusCode)
	}
	var login struct {
		Token string `json:"token"`
		Role  string `json:"role"`
	}
	_ = json.NewDecoder(res.Body).Decode(&login)
	if login.Role != "admin" || login.Token == "" {
		t.Fatalf("%+v", login)
	}
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+login.Token)
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("me %d", res2.StatusCode)
	}
}

func TestAuditLogsAfterLogin(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()
	tok := loginToken(t, ts, "/api/admin/login", "admin", "admin-demo")
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/admin/audit-logs", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("%d", res.StatusCode)
	}
	var logs []map[string]any
	_ = json.NewDecoder(res.Body).Decode(&logs)
	if len(logs) == 0 || logs[0]["action"] != "login" {
		t.Fatalf("%v", logs)
	}
}

func TestTenantRotateKey(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()
	tok := loginToken(t, ts, "/api/tenant/login", "tenant", "tenant-demo")

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/tenant/keys", bytes.NewBufferString(`{"name":"rot"}`))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("create %d", res.StatusCode)
	}
	var created struct {
		Key       map[string]any `json:"key"`
		Plaintext string         `json:"plaintext"`
	}
	_ = json.NewDecoder(res.Body).Decode(&created)
	id, _ := created.Key["id"].(string)
	if id == "" || created.Plaintext == "" {
		t.Fatalf("%+v", created)
	}

	req2, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/tenant/keys/"+id+"/rotate", nil)
	req2.Header.Set("Authorization", "Bearer "+tok)
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("rotate %d", res2.StatusCode)
	}
	var rotated struct {
		Plaintext string `json:"plaintext"`
	}
	_ = json.NewDecoder(res2.Body).Decode(&rotated)
	if rotated.Plaintext == "" || rotated.Plaintext == created.Plaintext {
		t.Fatalf("plaintext=%q old=%q", rotated.Plaintext, created.Plaintext)
	}
}

func TestUsageDateFilter(t *testing.T) {
	cfg := &conf.File{
		APIKeys:      []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
		ConsoleUsers: []conf.ConsoleUser{{Username: "tenant", Password: "tenant-demo", Role: "tenant", TenantID: "t1"}},
	}
	auth := authn.NewStore(cfg.APIKeys)
	store := controlstore.NewMemory(cfg, auth, nil)
	meter := metering.NewMemory()
	meter.Emit(entity.UsageRecord{
		RequestID: "in", TenantID: "t1", Status: "success", CreatedAt: "2026-11-15T10:00:00Z", LatencyMs: 42,
	})
	meter.Emit(entity.UsageRecord{
		RequestID: "out", TenantID: "t1", Status: "success", CreatedAt: "2026-10-01T10:00:00Z",
	})
	ctrl := control.New(store, meter, cfg.DomainPriceBook())
	ctrl.SetUsers(userstore.NewMemory(cfg))
	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient))
	router := routing.New(nil, nil, nil)
	srv := httpserver.New(auth, chat.New(router, reg, meter, cfg.DomainPriceBook()), catalog.New(nil), meter, ctrl, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	tok := loginToken(t, ts, "/api/tenant/login", "tenant", "tenant-demo")
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/tenant/usage?from=2026-11-01&to=2026-11-30", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("%d", res.StatusCode)
	}
	var sum entity.UsageSummaryView
	_ = json.NewDecoder(res.Body).Decode(&sum)
	if sum.RequestCount != 1 || len(sum.Rows) != 1 || sum.Rows[0].RequestID != "in" {
		t.Fatalf("%+v", sum)
	}
	if sum.Rows[0].LatencyMs != 42 {
		t.Fatalf("latency=%d", sum.Rows[0].LatencyMs)
	}
}

func TestUsageCSVExport(t *testing.T) {
	cfg := &conf.File{
		APIKeys:      []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
		ConsoleUsers: []conf.ConsoleUser{{Username: "tenant", Password: "tenant-demo", Role: "tenant", TenantID: "t1"}},
	}
	auth := authn.NewStore(cfg.APIKeys)
	store := controlstore.NewMemory(cfg, auth, nil)
	meter := metering.NewMemory()
	meter.Emit(entity.UsageRecord{
		RequestID: "r1", TenantID: "t1", KeyID: "k1", ModelAlias: "gpt-demo",
		PromptTokens: 1, CompletionTokens: 2, Status: "success", SellMicro: 123, Currency: "USD",
	})
	meter.Emit(entity.UsageRecord{RequestID: "r2", TenantID: "other", Status: "success", SellMicro: 9})
	prices := cfg.DomainPriceBook()
	ctrl := control.New(store, meter, prices)
	ctrl.SetUsers(userstore.NewMemory(cfg))
	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient))
	router := routing.New(nil, nil, nil)
	srv := httpserver.New(auth, chat.New(router, reg, meter, prices), catalog.New(nil), meter, ctrl, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	tok := loginToken(t, ts, "/api/tenant/login", "tenant", "tenant-demo")
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/tenant/exports/usage.csv", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("%d", res.StatusCode)
	}
	buf := make([]byte, 1024)
	n, _ := res.Body.Read(buf)
	body := string(buf[:n])
	if !strings.Contains(body, "r1") || strings.Contains(body, "r2") {
		t.Fatalf("body=%q", body)
	}
}

func TestWalletRedeemAndMetrics(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()

	// attach wallet via rebuilding server with wallet
	cfg := &conf.File{
		APIKeys:      []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
		ModelAliases: []conf.ModelAlias{{Alias: "gpt-demo", Channels: []string{"c1"}}},
		Channels:     []conf.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "up", Weight: 1, Priority: 1, Enabled: true}},
		Users: []conf.SeedUser{
			{Username: "admin", Password: "admin-demo", Role: "admin", TenantID: "platform"},
			{Username: "tenant", Password: "tenant-demo", Role: "user", TenantID: "t1", BalanceMicro: 0},
		},
	}
	auth := authn.NewStore(cfg.APIKeys)
	var store *controlstore.Memory
	store = controlstore.NewMemory(cfg, auth, nil)
	meter := metering.NewMemory()
	ctrl := control.New(store, meter, cfg.DomainPriceBook())
	users := userstore.NewMemory(cfg)
	ctrl.SetUsers(users)
	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient))
	router := routing.New(cfg.DomainAliases(), cfg.DomainChannels(), nil)
	srv := httpserver.New(auth, chat.New(router, reg, meter, cfg.DomainPriceBook()), catalog.New(cfg.DomainAliases()), meter, ctrl, nil)
	wallets := wallet.New()
	srv.SetWallet(wallets)
	srv.SetAudit(audit.NewMemory())
	ts2 := httptest.NewServer(srv.Handler())
	defer ts2.Close()

	admin := loginToken(t, ts2, "/api/auth/login", "admin", "admin-demo")
	req, _ := http.NewRequest(http.MethodPost, ts2.URL+"/api/admin/redeem-codes", bytes.NewBufferString(`{"amount_micro":5000000,"count":1}`))
	req.Header.Set("Authorization", "Bearer "+admin)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatalf("create codes %d", res.StatusCode)
	}
	var codes []map[string]any
	_ = json.NewDecoder(res.Body).Decode(&codes)
	code := codes[0]["code"].(string)

	userTok := loginToken(t, ts2, "/api/auth/login", "tenant", "tenant-demo")
	req, _ = http.NewRequest(http.MethodPost, ts2.URL+"/api/tenant/wallet/redeem", bytes.NewBufferString(`{"code":"`+code+`"}`))
	req.Header.Set("Authorization", "Bearer "+userTok)
	req.Header.Set("Content-Type", "application/json")
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("redeem %d", res2.StatusCode)
	}

	res3, err := http.Get(ts2.URL + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer res3.Body.Close()
	if res3.StatusCode != 200 {
		t.Fatalf("metrics %d", res3.StatusCode)
	}
}

func TestEmailVerifyFlow(t *testing.T) {
	cfg := &conf.File{
		Auth: conf.Auth{AllowRegister: true, RequireEmailVerify: true, RegisterBonusMicro: 0},
		APIKeys: []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
	}
	auth := authn.NewStore(cfg.APIKeys)
	store := controlstore.NewMemory(cfg, auth, nil)
	meter := metering.NewMemory()
	ctrl := control.New(store, meter, cfg.DomainPriceBook())
	users := userstore.NewMemory(cfg)
	ctrl.SetUsers(users)
	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient))
	srv := httpserver.New(auth, chat.New(routing.New(nil, nil, nil), reg, meter, cfg.DomainPriceBook()), catalog.New(nil), meter, ctrl, nil)
	srv.ExposeVerifyToken = true
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	res, err := http.Post(ts.URL+"/api/auth/register", "application/json", bytes.NewBufferString(`{"username":"newbie","password":"pass1234","display_name":"N"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(res.Body).Decode(&body)
	if body["pending_verification"] != true {
		t.Fatalf("body=%v", body)
	}
	tok := body["verify_token"].(string)
	res2, err := http.Get(ts.URL + "/api/auth/verify?token=" + tok)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("verify %d", res2.StatusCode)
	}
	_ = loginToken(t, ts, "/api/auth/login", "newbie", "pass1234")
}

func TestOIDCDevBypassLogin(t *testing.T) {
	cfg := &conf.File{
		Auth: conf.Auth{
			AllowRegister: true,
			OIDC: conf.OIDC{
				Issuer: "https://idp.example", ClientID: "cli", RedirectURL: "http://localhost/cb",
				AllowDevBypass: true,
			},
		},
		APIKeys: []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
	}
	auth := authn.NewStore(cfg.APIKeys)
	store := controlstore.NewMemory(cfg, auth, nil)
	meter := metering.NewMemory()
	ctrl := control.New(store, meter, cfg.DomainPriceBook())
	users := userstore.NewMemory(cfg)
	ctrl.SetUsers(users)
	reg := provider.NewRegistry(openaiadapter.New(http.DefaultClient))
	srv := httpserver.New(auth, chat.New(routing.New(nil, nil, nil), reg, meter, cfg.DomainPriceBook()), catalog.New(nil), meter, ctrl, nil)
	o := cfg.Auth.OIDC
	srv.SetOIDC(&o)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/auth/oidc/callback?code=dev&email=sso@example.com&name=SSO")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("callback %d", res.StatusCode)
	}
	var body map[string]any
	_ = json.NewDecoder(res.Body).Decode(&body)
	if body["token"] == nil || body["token"] == "" {
		t.Fatalf("body=%v", body)
	}
}

func TestChannelAndAliasCRUD(t *testing.T) {
	ts := buildWithControl(t)
	defer ts.Close()
	tok := loginToken(t, ts, "/api/admin/login", "admin", "admin-demo")

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/admin/channels", bytes.NewBufferString(
		`{"id":"c2","name":"Second","provider":"openai","base_url":"http://y","api_key":"secret","weight":2,"priority":5,"enabled":true}`,
	))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("create channel %d", res.StatusCode)
	}
	var ch map[string]any
	_ = json.NewDecoder(res.Body).Decode(&ch)
	if ch["id"] != "c2" {
		t.Fatalf("id=%v", ch["id"])
	}
	if _, ok := ch["api_key"]; ok {
		t.Fatal("api_key leaked")
	}

	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/admin/model-aliases", bytes.NewBufferString(
		`{"alias":"gpt-new","channel_ids":["c1","c2"],"description":"demo"}`,
	))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("create alias %d", res2.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodDelete, ts.URL+"/api/admin/model-aliases/gpt-new", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res3, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res3.Body.Close()
	if res3.StatusCode != 200 {
		t.Fatalf("delete alias %d", res3.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodDelete, ts.URL+"/api/admin/channels/c2", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res4, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res4.Body.Close()
	if res4.StatusCode != 200 {
		t.Fatalf("delete channel %d", res4.StatusCode)
	}
}
