package ratelimit

import (
	"testing"
	"time"
)

func TestWaitConcurrencyQueues(t *testing.T) {
	w := NewWaitConcurrency(1, 200*time.Millisecond, 4)
	if !w.Acquire("k") {
		t.Fatal("first")
	}
	done := make(chan bool, 1)
	go func() {
		done <- w.Acquire("k")
	}()
	time.Sleep(20 * time.Millisecond)
	w.Release("k")
	ok := <-done
	if !ok {
		t.Fatal("queued acquire failed")
	}
	w.Release("k")
}

func TestWaitConcurrencyTimeout(t *testing.T) {
	w := NewWaitConcurrency(1, 30*time.Millisecond, 4)
	if !w.Acquire("k") {
		t.Fatal("first")
	}
	start := time.Now()
	if w.Acquire("k") {
		t.Fatal("should timeout")
	}
	if time.Since(start) < 25*time.Millisecond {
		t.Fatal("returned too fast")
	}
}
