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
