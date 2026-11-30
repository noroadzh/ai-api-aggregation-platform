package alert_test

import (
	"sync/atomic"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/alert"
)

type countAlerter struct{ n atomic.Int32 }

func (c *countAlerter) Notify(entity.AlertEvent) { c.n.Add(1) }

func TestRulesThreshold(t *testing.T) {
	a := &countAlerter{}
	r := alert.NewRules(3, a)
	r.ChannelFailed("c1")
	r.ChannelFailed("c1")
	if a.n.Load() != 0 {
		t.Fatal("too early")
	}
	r.ChannelFailed("c1")
	if a.n.Load() != 1 {
		t.Fatalf("n=%d", a.n.Load())
	}
	r.ChannelOK("c1", 0)
	r.ChannelFailed("c1")
	if a.n.Load() != 1 {
		t.Fatal("reset failed")
	}
}
