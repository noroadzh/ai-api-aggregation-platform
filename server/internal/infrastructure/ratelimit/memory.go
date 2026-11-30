package ratelimit

import (
	"sync"
	"time"
)

// Memory is a simple fixed-window RPM+TPM limiter per key.
type Memory struct {
	mu       sync.Mutex
	rpmLimit int
	tpmLimit int
	window   time.Duration
	buckets  map[string]*bucket
}

type bucket struct {
	reqs   int
	tokens int
	start  time.Time
}

func NewMemory(rpm, tpm int) *Memory {
	if rpm <= 0 {
		rpm = 60
	}
	if tpm <= 0 {
		tpm = 200_000
	}
	return &Memory{rpmLimit: rpm, tpmLimit: tpm, window: time.Minute, buckets: make(map[string]*bucket)}
}

func (m *Memory) bucketLocked(keyID string, now time.Time) *bucket {
	b, ok := m.buckets[keyID]
	if !ok || now.Sub(b.start) >= m.window {
		b = &bucket{start: now}
		m.buckets[keyID] = b
	}
	return b
}

func (m *Memory) Allow(keyID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.bucketLocked(keyID, time.Now())
	if b.reqs >= m.rpmLimit {
		return false
	}
	b.reqs++
	return true
}

func (m *Memory) ReserveTPM(keyID string, tokens int) bool {
	if tokens < 0 {
		tokens = 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.bucketLocked(keyID, time.Now())
	if b.tokens+tokens > m.tpmLimit {
		return false
	}
	b.tokens += tokens
	return true
}

func (m *Memory) AddTPM(keyID string, tokens int) {
	if tokens <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.bucketLocked(keyID, time.Now())
	b.tokens += tokens
}
