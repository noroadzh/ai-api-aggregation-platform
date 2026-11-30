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
