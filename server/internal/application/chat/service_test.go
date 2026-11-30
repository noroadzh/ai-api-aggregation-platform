package chat_test

import (
	"context"
	"errors"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/chat"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
)

type stubProv struct {
	fail bool
}

func (s stubProv) Type() string { return "openai" }
func (s stubProv) Chat(_ context.Context, _ entity.ProviderCredential, req *entity.ChatRequest) (*entity.ChatResponse, error) {
	if s.fail {
		return nil, errors.New("upstream")
	}
	return &entity.ChatResponse{
		ID: "x", Object: "chat.completion", Model: req.Model,
		Choices: []entity.Choice{{Index: 0, Message: entity.Message{Role: "assistant", Content: "ok"}, FinishReason: "stop"}},
		Usage:   &entity.Usage{PromptTokens: 1, CompletionTokens: 1, TotalTokens: 2},
	}, nil
}
func (s stubProv) ChatStream(context.Context, entity.ProviderCredential, *entity.ChatRequest) (<-chan entity.StreamEvent, error) {
	return nil, errors.New("no stream")
}

type streamProv struct {
	payload string // empty = no usage in chunks
}

func (s streamProv) Type() string { return "openai" }
func (s streamProv) Chat(context.Context, entity.ProviderCredential, *entity.ChatRequest) (*entity.ChatResponse, error) {
	return nil, errors.New("no chat")
}
func (s streamProv) ChatStream(context.Context, entity.ProviderCredential, *entity.ChatRequest) (<-chan entity.StreamEvent, error) {
	ch := make(chan entity.StreamEvent, 3)
	go func() {
		defer close(ch)
		ch <- entity.StreamEvent{Data: []byte(`{"choices":[{"delta":{"content":"hi"}}]}`)}
		if s.payload != "" {
			ch <- entity.StreamEvent{Data: []byte(s.payload)}
		}
		ch <- entity.StreamEvent{Done: true}
	}()
	return ch, nil
}

type obs struct{ fails, oks int }

func (o *obs) ChannelFailed(string)    { o.fails++ }
func (o *obs) ChannelOK(string, int)   { o.oks++ }

type leakStub struct {
	n    int
	last entity.AlertEvent
}

func (l *leakStub) Notify(ev entity.AlertEvent) { l.n++; l.last = ev }

type leakProv struct{}

func (leakProv) Type() string { return "openai" }
func (leakProv) Chat(_ context.Context, _ entity.ProviderCredential, req *entity.ChatRequest) (*entity.ChatResponse, error) {
	return &entity.ChatResponse{
		ID: "x", Object: "chat.completion", Model: req.Model,
		Choices: []entity.Choice{{Index: 0, Message: entity.Message{Role: "assistant", Content: "here sk-abcdefghijklmnopqrstuvwxyz12"}, FinishReason: "stop"}},
		Usage:   &entity.Usage{PromptTokens: 1, CompletionTokens: 1, TotalTokens: 2},
	}, nil
}
func (leakProv) ChatStream(context.Context, entity.ProviderCredential, *entity.ChatRequest) (<-chan entity.StreamEvent, error) {
	return nil, errors.New("no stream")
}

func TestCompleteLeakScan(t *testing.T) {
	router := routing.New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"c1"}}},
		[]entity.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "k", Weight: 1, Priority: 1, Enabled: true}},
		nil,
	)
	meter := metering.NewMemory()
	svc := chat.New(router, provider.NewRegistry(leakProv{}), meter, entity.PriceBook{})
	al := &leakStub{}
	svc.SetLeakNotifier(al)
	_, err := svc.Complete(context.Background(), entity.Principal{KeyID: "k1", TenantID: "t1"}, "req-leak", entity.ChatRequest{
		Model: "m", Messages: []entity.Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if al.n != 1 || al.last.Type != "key_leak_suspected" {
		t.Fatalf("%+v", al)
	}
}

// UT-CHAT-01
func TestCompleteSuccessEmitsUsage(t *testing.T) {
	router := routing.New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"c1"}}},
		[]entity.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "k", Weight: 1, Priority: 1, Enabled: true}},
		nil,
	)
	meter := metering.NewMemory()
	svc := chat.New(router, provider.NewRegistry(stubProv{}), meter, entity.PriceBook{})
	res, err := svc.Complete(context.Background(), entity.Principal{KeyID: "k1", TenantID: "t1"}, "req1", entity.ChatRequest{
		Model: "m", Messages: []entity.Message{{Role: "user", Content: "hi"}},
	})
	if err != nil || res == nil {
		t.Fatalf("%v %+v", err, res)
	}
	rec, ok := meter.Get("req1")
	if !ok || rec.Status != "success" {
		t.Fatalf("%v %+v", ok, rec)
	}
}

func TestCompleteAppliesFXToBillingCurrency(t *testing.T) {
	router := routing.New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"c1"}}},
		[]entity.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "k", Weight: 1, Priority: 1, Enabled: true}},
		nil,
	)
	meter := metering.NewMemory()
	prices := entity.PriceBook{Items: []entity.PriceItem{{
		ModelAlias: "m", Currency: "USD", PromptMicroPer1K: 1_000_000, CompletionMicroPer1K: 1_000_000,
	}}}
	svc := chat.New(router, provider.NewRegistry(stubProv{}), meter, prices)
	svc.SetFX([]entity.FXRate{{ID: "fx1", Source: "USD", Target: "CNY", RateE6: 7_000_000}})
	svc.SetTenantCurrency(func(string) string { return "CNY" })
	_, err := svc.Complete(context.Background(), entity.Principal{KeyID: "k1", TenantID: "t1"}, "req-fx", entity.ChatRequest{
		Model: "m", Messages: []entity.Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec, ok := meter.Get("req-fx")
	if !ok || rec.Currency != "CNY" || rec.FxRateID != "fx1" {
		t.Fatalf("%+v", rec)
	}
	// 1+1 tokens → 2 * 1e6 / 1000 = 2000 USD micro → *7 = 14000 CNY micro
	if rec.SellMicro != 14_000 {
		t.Fatalf("sell=%d", rec.SellMicro)
	}
}

func TestCredentialKeyRoundRobin(t *testing.T) {
	ch := entity.Channel{APIKeys: []string{"a", "b"}}
	if ch.CredentialKey(0) != "a" || ch.CredentialKey(1) != "b" || ch.CredentialKey(2) != "a" {
		t.Fatal(ch.CredentialKey(0), ch.CredentialKey(1), ch.CredentialKey(2))
	}
}

// UT-CHAT-02
func TestCompleteFailureNotifiesObserver(t *testing.T) {
	router := routing.New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"c1"}}},
		[]entity.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "k", Weight: 1, Priority: 1, Enabled: true}},
		nil,
	)
	meter := metering.NewMemory()
	svc := chat.New(router, provider.NewRegistry(stubProv{fail: true}), meter, entity.PriceBook{})
	o := &obs{}
	svc.SetObserver(o)
	_, err := svc.Complete(context.Background(), entity.Principal{KeyID: "k1", TenantID: "t1"}, "req2", entity.ChatRequest{
		Model: "m", Messages: []entity.Message{{Role: "user", Content: "hi"}},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if o.fails == 0 {
		t.Fatal("observer not called")
	}
}

// UT-CHAT-03 B-07 stream estimate when upstream omits usage
func TestStreamMetersEstimateWhenNoUsage(t *testing.T) {
	router := routing.New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"c1"}}},
		[]entity.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "k", Weight: 1, Priority: 1, Enabled: true}},
		nil,
	)
	meter := metering.NewMemory()
	svc := chat.New(router, provider.NewRegistry(streamProv{}), meter, entity.PriceBook{})
	out, err := svc.Stream(context.Background(), entity.Principal{KeyID: "k1", TenantID: "t1", ProjectID: "p1"}, "req-stream", entity.ChatRequest{
		Model: "m", Messages: []entity.Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for range out.Events {
	}
	rec, ok := meter.Get("req-stream")
	if !ok || rec.UsageSource != "estimate" || rec.ProjectID != "p1" {
		t.Fatalf("%v %+v", ok, rec)
	}
	if rec.PromptTokens+rec.CompletionTokens < 1 {
		t.Fatalf("tokens %+v", rec)
	}
}

func TestStreamMetersUpstreamUsage(t *testing.T) {
	router := routing.New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"c1"}}},
		[]entity.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", APIKey: "k", Weight: 1, Priority: 1, Enabled: true}},
		nil,
	)
	meter := metering.NewMemory()
	svc := chat.New(router, provider.NewRegistry(streamProv{
		payload: `{"usage":{"prompt_tokens":3,"completion_tokens":5,"total_tokens":8}}`,
	}), meter, entity.PriceBook{})
	out, err := svc.Stream(context.Background(), entity.Principal{KeyID: "k1", TenantID: "t1"}, "req-up", entity.ChatRequest{
		Model: "m", Messages: []entity.Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for range out.Events {
	}
	rec, ok := meter.Get("req-up")
	if !ok || rec.UsageSource != "upstream" || rec.PromptTokens != 3 || rec.CompletionTokens != 5 {
		t.Fatalf("%v %+v", ok, rec)
	}
}
