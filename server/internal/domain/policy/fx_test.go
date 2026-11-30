package policy_test

import (
	"testing"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/policy"
)

func TestConvertMicroUSDToCNY(t *testing.T) {
	rates := []entity.FXRate{{
		ID: "fx_usd_cny", Source: "USD", Target: "CNY",
		RateE6: 7_200_000, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}}
	got, id, ok := policy.ConvertMicro(1_000_000, "USD", "CNY", rates, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	if !ok || id != "fx_usd_cny" {
		t.Fatalf("ok=%v id=%s", ok, id)
	}
	if got != 7_200_000 {
		t.Fatalf("got %d want 7200000", got)
	}
}

func TestConvertMicroSameCurrency(t *testing.T) {
	got, id, ok := policy.ConvertMicro(100, "USD", "USD", nil, time.Now())
	if !ok || id != "" || got != 100 {
		t.Fatalf("got=%d id=%q ok=%v", got, id, ok)
	}
}
