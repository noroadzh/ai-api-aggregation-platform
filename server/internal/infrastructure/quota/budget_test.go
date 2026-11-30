package quota

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

func TestBudgetRequestsAndTokens(t *testing.T) {
	b := NewBudget([]conf.Tenant{{ID: "t1", MaxRequests: 2, MaxTokens: 100}})
	if !b.Allow("t1", 40) {
		t.Fatal("first allow")
	}
	b.Commit("t1", 40)
	b.Commit("t1", 40)
	if b.Allow("t1", 1) {
		t.Fatal("request cap")
	}
	b2 := NewBudget([]conf.Tenant{{ID: "t2", MaxTokens: 50}})
	if !b2.Allow("t2", 40) {
		t.Fatal("tok ok")
	}
	b2.Commit("t2", 40)
	if b2.Allow("t2", 20) {
		t.Fatal("tok cap")
	}
}

func TestBudgetProjectScope(t *testing.T) {
	b := NewBudget(nil)
	scope := ScopeID("t1", "proj1")
	b.SetLimits(scope, 1, 0)
	if !b.Enabled() {
		t.Fatal("enabled after SetLimits")
	}
	if !b.Allow(scope, 10) {
		t.Fatal("first allow")
	}
	b.Commit(scope, 10)
	if b.Allow(scope, 1) {
		t.Fatal("project request cap")
	}
	// tenant scope unaffected
	if !b.Allow("t1", 100) {
		t.Fatal("tenant unlimited")
	}
}

func TestBudgetKeyAmountCap(t *testing.T) {
	b := NewBudget(nil)
	scope := KeyScope("k1")
	b.SetLimitsFull(scope, 0, 0, 1000)
	if !b.Allow(scope, 10) {
		t.Fatal("allow before spend")
	}
	b.CommitFull(scope, 10, 1000)
	if b.Allow(scope, 1) {
		t.Fatal("amount cap")
	}
}
