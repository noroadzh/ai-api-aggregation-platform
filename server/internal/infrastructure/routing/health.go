package routing

import (
	"sync"
	"time"
)

// Health opens a channel circuit after consecutive failures for a cooldown window.
// Successful/failed calls feed EWMA latency and success-rate samples for stability ordering.
type Health struct {
	mu          sync.Mutex
	fails       map[string]int
	openUntil   map[string]time.Time
	latencyEWMA map[string]float64
	okCount     map[string]int
	failCount   map[string]int
	threshold   int
	cooldown    time.Duration
	now         func() time.Time
}

func NewHealth(threshold int, cooldown time.Duration) *Health {
	if threshold <= 0 {
		threshold = 3
	}
	if cooldown <= 0 {
		cooldown = 60 * time.Second
	}
	return &Health{
		fails:       make(map[string]int),
		openUntil:   make(map[string]time.Time),
		latencyEWMA: make(map[string]float64),
		okCount:     make(map[string]int),
		failCount:   make(map[string]int),
		threshold:   threshold,
		cooldown:    cooldown,
		now:         time.Now,
	}
}

func (h *Health) Fail(channelID string) {
	if h == nil || channelID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.failCount[channelID]++
	h.fails[channelID]++
	if h.fails[channelID] >= h.threshold {
		h.openUntil[channelID] = h.now().Add(h.cooldown)
		h.fails[channelID] = 0
	}
}

func (h *Health) OK(channelID string) {
	if h == nil || channelID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.okCount[channelID]++
	delete(h.fails, channelID)
	delete(h.openUntil, channelID)
}

func (h *Health) ObserveLatency(channelID string, ms int) {
	if h == nil || channelID == "" || ms < 0 {
		return
	}
	const alpha = 0.3
	h.mu.Lock()
	defer h.mu.Unlock()
	prev, ok := h.latencyEWMA[channelID]
	if !ok {
		h.latencyEWMA[channelID] = float64(ms)
		return
	}
	h.latencyEWMA[channelID] = alpha*float64(ms) + (1-alpha)*prev
}

// LatencyMs returns EWMA latency in ms, or 0 if unknown.
func (h *Health) LatencyMs(channelID string) float64 {
	if h == nil || channelID == "" {
		return 0
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.latencyEWMA[channelID]
}

// SuccessRate returns ok/(ok+fail) in [0,1], or -1 if no samples.
func (h *Health) SuccessRate(channelID string) float64 {
	if h == nil || channelID == "" {
		return -1
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	ok, fail := h.okCount[channelID], h.failCount[channelID]
	total := ok + fail
	if total == 0 {
		return -1
	}
	return float64(ok) / float64(total)
}

func (h *Health) Open(channelID string) bool {
	if h == nil || channelID == "" {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	until, ok := h.openUntil[channelID]
	if !ok {
		return false
	}
	if h.now().After(until) {
		delete(h.openUntil, channelID)
		return false
	}
	return true
}
