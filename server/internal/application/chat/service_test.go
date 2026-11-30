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

type obs struct{ fails, oks int }

func (o *obs) ChannelFailed(string) { o.fails++ }
func (o *obs) ChannelOK(string)     { o.oks++ }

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
