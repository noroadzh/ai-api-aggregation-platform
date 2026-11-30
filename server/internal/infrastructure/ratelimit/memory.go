package ratelimit

import (
	"sync"
	"time"
)

// Memory is a simple fixed-window RPM limiter per key (P4 MVP).
type Memory struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]*bucket
}

type bucket struct {
	count int
	start time.Time
}

func NewMemory(rpm int) *Memory {
	if rpm <= 0 {
		rpm = 60
	}
	return &Memory{limit: rpm, window: time.Minute, buckets: make(map[string]*bucket)}
}

func (m *Memory) Allow(keyID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	b, ok := m.buckets[keyID]
	if !ok || now.Sub(b.start) >= m.window {
		m.buckets[keyID] = &bucket{count: 1, start: now}
		return true
	}
	if b.count >= m.limit {
		return false
	}
	b.count++
	return true
}
