package ratelimit

import "sync"

// Concurrency limits in-flight requests per key (R-06).
type Concurrency struct {
	mu  sync.Mutex
	max int
	cur map[string]int
}

func NewConcurrency(max int) *Concurrency {
	if max <= 0 {
		max = 32
	}
	return &Concurrency{max: max, cur: make(map[string]int)}
}

func (c *Concurrency) Acquire(keyID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cur[keyID] >= c.max {
		return false
	}
	c.cur[keyID]++
	return true
}

func (c *Concurrency) Release(keyID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cur[keyID] > 0 {
		c.cur[keyID]--
	}
}
