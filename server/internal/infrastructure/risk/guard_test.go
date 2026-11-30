package risk

import (
	"testing"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

type memAlert struct{ n int }

func (m *memAlert) Notify(entity.AlertEvent) { m.n++ }

func TestGuardErrorRate(t *testing.T) {
	a := &memAlert{}
	g := NewGuard(a)
	g.minN = 4
	g.errRatio = 0.5
	now := time.Unix(1000, 0)
	g.now = func() time.Time { return now }
	for i := 0; i < 2; i++ {
		g.Observe("t", "k", true)
	}
	for i := 0; i < 3; i++ {
		g.Observe("t", "k", false)
	}
	if a.n != 1 {
		t.Fatalf("alerts=%d", a.n)
	}
}
