package alert

import (
	"sync"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/port"
)

// Rules tracks consecutive channel failures and fires webhook when threshold hit.
type Rules struct {
	mu        sync.Mutex
	fails     map[string]int
	threshold int
	alerter   port.Alerter
}

func NewRules(threshold int, alerter port.Alerter) *Rules {
	if threshold <= 0 {
		threshold = 3
	}
	return &Rules{fails: make(map[string]int), threshold: threshold, alerter: alerter}
}

func (r *Rules) ChannelFailed(channelID string) {
	if channelID == "" || r == nil {
		return
	}
	r.mu.Lock()
	r.fails[channelID]++
	n := r.fails[channelID]
	fire := n >= r.threshold
	if fire {
		r.fails[channelID] = 0
	}
	r.mu.Unlock()
	if fire && r.alerter != nil {
		r.alerter.Notify(entity.AlertEvent{
			Type: "channel_consecutive_failures", Severity: "critical",
			Message: "channel consecutive failures threshold reached",
			Target:  channelID,
			Meta:    map[string]any{"threshold": r.threshold, "count": n},
		})
	}
}

func (r *Rules) ChannelOK(channelID string, _ int) {
	if channelID == "" || r == nil {
		return
	}
	r.mu.Lock()
	delete(r.fails, channelID)
	r.mu.Unlock()
}

func (r *Rules) Failures(channelID string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.fails[channelID]
}
