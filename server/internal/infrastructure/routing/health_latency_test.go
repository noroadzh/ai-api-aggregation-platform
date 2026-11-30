package routing

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

func TestHealthLatencyEWMA(t *testing.T) {
	h := NewHealth(3, 0)
	h.ObserveLatency("c1", 100)
	if h.LatencyMs("c1") != 100 {
		t.Fatalf("got %v", h.LatencyMs("c1"))
	}
	h.ObserveLatency("c1", 200)
	got := h.LatencyMs("c1")
	// 0.3*200 + 0.7*100 = 130
	if got < 129 || got > 131 {
		t.Fatalf("ewma=%v", got)
	}
}

func TestSortByStabilityUsesLatency(t *testing.T) {
	h := NewHealth(3, 0)
	h.ObserveLatency("slow", 500)
	h.ObserveLatency("fast", 50)
	r := New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"slow", "fast"}}},
		[]entity.Channel{
			{ID: "slow", Weight: 1, Priority: 1, Enabled: true, Group: "official"},
			{ID: "fast", Weight: 1, Priority: 1, Enabled: true, Group: "official"},
		},
		nil,
	)
	r.SetHealth(h)
	r.SetStrategy("stability")
	order, err := r.OrderForAttempt("m")
	if err != nil {
		t.Fatal(err)
	}
	if len(order) < 2 || order[0].ID != "fast" {
		t.Fatalf("want fast first, got %#v", order)
	}
}
