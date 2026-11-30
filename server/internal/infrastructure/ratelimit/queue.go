package ratelimit

import (
	"sync"
	"time"
)

// WaitConcurrency wraps Concurrency with a bounded wait queue (R-07).
type WaitConcurrency struct {
	Inner      *Concurrency
	Timeout    time.Duration
	MaxWaiting int

	mu      sync.Mutex
	waiting map[string]int
}

func NewWaitConcurrency(maxInflight int, timeout time.Duration, maxWaiting int) *WaitConcurrency {
	if maxWaiting <= 0 {
		maxWaiting = 64
	}
	return &WaitConcurrency{
		Inner: NewConcurrency(maxInflight), Timeout: timeout, MaxWaiting: maxWaiting,
		waiting: make(map[string]int),
	}
}

func (w *WaitConcurrency) Acquire(keyID string) bool {
	if w.Inner.Acquire(keyID) {
		return true
	}
	if w.Timeout <= 0 {
		return false
	}
	w.mu.Lock()
	if w.waiting[keyID] >= w.MaxWaiting {
		w.mu.Unlock()
		return false
	}
	w.waiting[keyID]++
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		if w.waiting[keyID] > 0 {
			w.waiting[keyID]--
		}
		w.mu.Unlock()
	}()

	deadline := time.Now().Add(w.Timeout)
	for time.Now().Before(deadline) {
		if w.Inner.Acquire(keyID) {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

func (w *WaitConcurrency) Release(keyID string) {
	w.Inner.Release(keyID)
}
