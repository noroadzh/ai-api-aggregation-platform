package policy_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/policy"
)

func TestSellMicro(t *testing.T) {
	item := entity.PriceItem{PromptMicroPer1K: 1_000_000, CompletionMicroPer1K: 2_000_000} // $1 / $2 per 1K
	got := policy.SellMicro(500, 250, item)
	// 500/1000*1e6 + 250/1000*2e6 = 500000 + 500000
	if got != 1_000_000 {
		t.Fatalf("got %d", got)
	}
}

func TestFindPriceChannelOverride(t *testing.T) {
	book := entity.PriceBook{Items: []entity.PriceItem{
		{ModelAlias: "gpt", PromptMicroPer1K: 100, CompletionMicroPer1K: 200},
		{ModelAlias: "gpt", ChannelID: "ch1", PromptMicroPer1K: 10, CompletionMicroPer1K: 20},
	}}
	it, ok := policy.FindPrice(book, "gpt", "ch1")
	if !ok || it.PromptMicroPer1K != 10 {
		t.Fatalf("override got %+v ok=%v", it, ok)
	}
	it, ok = policy.FindPrice(book, "gpt", "other")
	if !ok || it.PromptMicroPer1K != 100 || it.ChannelID != "" {
		t.Fatalf("fallback got %+v ok=%v", it, ok)
	}
}

func TestMicroToDisplayMinor(t *testing.T) {
	if got := policy.MicroToDisplayMinor(14_999); got != 1 {
		t.Fatalf("14999 -> %d want 1", got)
	}
	if got := policy.MicroToDisplayMinor(15_000); got != 2 {
		t.Fatalf("15000 -> %d want 2", got)
	}
	if got := policy.MicroToDisplayMinor(1_000_000); got != 100 {
		t.Fatalf("1e6 -> %d want 100", got)
	}
}
