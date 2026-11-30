package routing

import (
	"sync"
	"time"
)

// Health opens a channel circuit after consecutive failures for a cooldown window.
type Health struct {
	mu        sync.Mutex
	fails     map[string]int
	openUntil map[string]time.Time
	threshold int
	cooldown  time.Duration
	now       func() time.Time
}

func NewHealth(threshold int, cooldown time.Duration) *Health {
	if threshold <= 0 {
		threshold = 3
	}
	if cooldown <= 0 {
		cooldown = 60 * time.Second
	}
	return &Health{
		fails:     make(map[string]int),
		openUntil: make(map[string]time.Time),
		threshold: threshold,
		cooldown:  cooldown,
		now:       time.Now,
	}
}

func (h *Health) Fail(channelID string) {
	if h == nil || channelID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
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
	delete(h.fails, channelID)
	delete(h.openUntil, channelID)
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
