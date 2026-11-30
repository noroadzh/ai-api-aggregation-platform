package httpserver_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/balance"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	openaiadapter "github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/ratelimit"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/interfaces/httpserver"
)

func build(t *testing.T, upstreamURL string, client *http.Client) (*httpserver.Server, *metering.Memory) {
	t.Helper()
	cfg := &conf.File{
		APIKeys:      []conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-test", Prefix: "sk-te"}},
		ModelAliases: []conf.ModelAlias{{Alias: "gpt-demo", Channels: []string{"c1"}}, {Alias: "m", Channels: []string{"a", "b"}}},
		Channels: []conf.Channel{
			{ID: "c1", Provider: "openai", BaseURL: upstreamURL, APIKey: "up", Weight: 1, Priority: 1, Enabled: true},
			{ID: "a", Provider: "openai", BaseURL: upstreamURL, APIKey: "up", Weight: 1, Priority: 10, Enabled: true},
			{ID: "b", Provider: "openai", BaseURL: upstreamURL, APIKey: "up", Weight: 1, Priority: 1, Enabled: true},
		},
	}
	auth := authn.NewStore(cfg.APIKeys)
	router := routing.New(cfg.DomainAliases(), cfg.DomainChannels(), nil)
	reg := provider.NewRegistry(openaiadapter.New(client))
	meter := metering.NewMemory()
	chatSvc := chat.New(router, reg, meter, cfg.DomainPriceBook())
	catalogSvc := catalog.New(cfg.DomainAliases())
	return httpserver.New(auth, chatSvc, catalogSvc, meter, nil, nil), meter
}

func TestHealthzNoAuth(t *testing.T) {
	srv, _ := build(t, "http://example.invalid", http.DefaultClient)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	res, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("%d", res.StatusCode)
	}
}

func TestChatE2EWithStubUpstream(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "chatcmpl-x", "object": "chat.completion", "created": 1, "model": "gpt-demo",
			"choices": []map[string]any{{"index": 0, "message": map[string]string{"role": "assistant", "content": "pong"}, "finish_reason": "stop"}},
			"usage":   map[string]int{"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
		})
	}))
	defer upstream.Close()
	gw, meter := build(t, upstream.URL, upstream.Client())
	ts := httptest.NewServer(gw.Handler())
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", strings.NewReader(`{"model":"gpt-demo","messages":[{"role":"user","content":"ping"}]}`))
	req.Header.Set("Authorization", "Bearer sk-test")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("%d %s", res.StatusCode, b)
	}
	rid := res.Header.Get("X-Request-Id")
	rec, ok := meter.Get(rid)
	if !ok || rec.Status != "success" || rec.UsageSource != "upstream" {
		t.Fatalf("%+v", rec)
	}
	if rec.SellMicro <= 0 {
		t.Fatalf("expected priced sell_micro, got %+v", rec)
	}
	_ = entity.UsageRecord{}
}

func TestInsufficientQuota(t *testing.T) {
	gw, _ := build(t, "http://example.invalid", http.DefaultClient)
	gw.SetBalance(balance.NewMemory([]conf.Tenant{{ID: "t1", BalanceMicro: 0, Currency: "USD"}}))
	ts := httptest.NewServer(gw.Handler())
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", strings.NewReader(`{"model":"gpt-demo","messages":[{"role":"user","content":"ping"}]}`))
	req.Header.Set("Authorization", "Bearer sk-test")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusPaymentRequired {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("%d %s", res.StatusCode, b)
	}
}

func TestTPMExceeded(t *testing.T) {
	gw, _ := build(t, "http://example.invalid", http.DefaultClient)
	rl := ratelimit.NewMemory(1000, 10)
	gw.RateLimit = rl
	ts := httptest.NewServer(gw.Handler())
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", strings.NewReader(`{"model":"gpt-demo","messages":[{"role":"user","content":"ping"}]}`))
	req.Header.Set("Authorization", "Bearer sk-test")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusTooManyRequests {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("%d %s", res.StatusCode, b)
	}
}

func TestChatUnauthorized(t *testing.T) {
	gw, _ := build(t, "http://example.invalid", http.DefaultClient)
	ts := httptest.NewServer(gw.Handler())
	defer ts.Close()
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", bytes.NewReader([]byte(`{}`)))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("%d", res.StatusCode)
	}
}

func TestFailover(t *testing.T) {
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(500)
			_, _ = w.Write([]byte(`{"error":"boom"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "ok", "object": "chat.completion", "created": 1, "model": "m",
			"choices": []map[string]any{{"index": 0, "message": map[string]string{"role": "assistant", "content": "ok"}, "finish_reason": "stop"}},
		})
	}))
	defer upstream.Close()
	gw, _ := build(t, upstream.URL, upstream.Client())
	ts := httptest.NewServer(gw.Handler())
	defer ts.Close()
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", strings.NewReader(`{"model":"m","messages":[{"role":"user","content":"x"}]}`))
	req.Header.Set("Authorization", "Bearer sk-test")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || calls < 2 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("status=%d calls=%d body=%s", res.StatusCode, calls, b)
	}
}
