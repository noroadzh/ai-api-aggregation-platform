package risk

import (
	"sync"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
)

// Guard watches short-window error rates per key (S-04).
type Guard struct {
	mu        sync.Mutex
	window    time.Duration
	minN      int
	errRatio  float64
	byKey     map[string]*window
	alerter   port.Alerter
	now       func() time.Time
}

type window struct {
	start time.Time
	ok    int
	err   int
}

func NewGuard(alerter port.Alerter) *Guard {
	return &Guard{
		window:   time.Minute,
		minN:     20,
		errRatio: 0.5,
		byKey:    make(map[string]*window),
		alerter:  alerter,
		now:      time.Now,
	}
}

func (g *Guard) Observe(tenantID, keyID string, success bool) {
	if g == nil || keyID == "" {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	w := g.byKey[keyID]
	if w == nil || now.Sub(w.start) >= g.window {
		w = &window{start: now}
		g.byKey[keyID] = w
	}
	if success {
		w.ok++
	} else {
		w.err++
	}
	total := w.ok + w.err
	if total < g.minN || w.err == 0 {
		return
	}
	ratio := float64(w.err) / float64(total)
	if ratio < g.errRatio {
		return
	}
	// reset after fire to avoid spam
	g.byKey[keyID] = &window{start: now}
	if g.alerter != nil {
		g.alerter.Notify(entity.AlertEvent{
			Type: "anomalous_error_rate", Severity: "critical",
			Message:  "key error rate exceeded threshold in short window",
			TenantID: tenantID, KeyID: keyID,
			Meta: map[string]any{"ratio": ratio, "total": total, "window_s": int(g.window.Seconds())},
		})
	}
}

// NoteRPMBurst fires when RPM limiter denies repeatedly in a short span.
func (g *Guard) NoteRPMBurst(tenantID, keyID string, denies int) {
	if g == nil || g.alerter == nil || denies < 5 {
		return
	}
	g.alerter.Notify(entity.AlertEvent{
		Type: "anomalous_qps", Severity: "warning",
		Message:  "repeated RPM denials (possible scrape/abuse)",
		TenantID: tenantID, KeyID: keyID,
		Meta: map[string]any{"denies": denies},
	})
}
