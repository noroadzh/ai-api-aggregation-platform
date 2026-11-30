package routing

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

func TestSuccessRatePrefersStable(t *testing.T) {
	h := NewHealth(10, 0)
	for i := 0; i < 9; i++ {
		h.OK("good")
	}
	h.Fail("good")
	for i := 0; i < 5; i++ {
		h.OK("bad")
		h.Fail("bad")
	}
	r := New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"bad", "good"}}},
		[]entity.Channel{
			{ID: "bad", Weight: 1, Priority: 1, Enabled: true, Group: "official"},
			{ID: "good", Weight: 1, Priority: 1, Enabled: true, Group: "official"},
		},
		nil,
	)
	r.SetHealth(h)
	r.SetStrategy("stability")
	ord, err := r.OrderForAttempt("m")
	if err != nil {
		t.Fatal(err)
	}
	if ord[0].ID != "good" {
		t.Fatalf("want good first, got %#v", ord)
	}
}

func TestAliasStrategyOverrides(t *testing.T) {
	r := New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"cheap", "dear"}}},
		[]entity.Channel{
			{ID: "dear", Weight: 1, Priority: 1, Enabled: true, Group: "official", CostPromptMicroPer1K: 100},
			{ID: "cheap", Weight: 1, Priority: 1, Enabled: true, Group: "official", CostPromptMicroPer1K: 1},
		},
		nil,
	)
	r.SetStrategy("weight")
	r.SetScopedStrategies(map[string]string{"m": "cost"}, nil)
	if r.StrategyFor("m", "t1") != "cost" {
		t.Fatal(r.StrategyFor("m", "t1"))
	}
	ord, err := r.OrderForAttemptScoped("m", "t1")
	if err != nil {
		t.Fatal(err)
	}
	if ord[0].ID != "cheap" {
		t.Fatalf("got %#v", ord)
	}
}

func TestWeightedCredentialKey(t *testing.T) {
	ch := entity.Channel{APIKeys: []string{"a", "b"}, KeyWeights: []int{9, 1}}
	counts := map[string]int{}
	for i := 0; i < 100; i++ {
		counts[ch.CredentialKey(i)]++
	}
	if counts["a"] < 80 || counts["b"] > 20 {
		t.Fatalf("counts=%v", counts)
	}
}
