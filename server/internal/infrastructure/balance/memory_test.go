package balance_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/balance"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

func TestMemoryBalance(t *testing.T) {
	m := balance.NewMemory([]conf.Tenant{{ID: "t1", BalanceMicro: 1000, Currency: "USD"}})
	if !m.Enabled() {
		t.Fatal("enabled")
	}
	if !m.HasCredit("t1") {
		t.Fatal("has credit")
	}
	m.Debit("t1", 1000)
	if m.HasCredit("t1") {
		t.Fatal("exhausted")
	}
	m.Debit("t1", 1) // go negative once
	micro, cur, ok := m.Get("t1")
	if !ok || cur != "USD" || micro != -1 {
		t.Fatalf("got %d %s %v", micro, cur, ok)
	}
	if m.HasCredit("unknown") {
		t.Fatal("unknown denied")
	}
}

func TestMemoryUnlimitedWhenEmpty(t *testing.T) {
	m := balance.NewMemory(nil)
	if m.Enabled() {
		t.Fatal("should be disabled")
	}
}
