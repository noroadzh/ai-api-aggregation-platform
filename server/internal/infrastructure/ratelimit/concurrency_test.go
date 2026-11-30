package ratelimit

import "testing"

func TestConcurrencyAcquireRelease(t *testing.T) {
	c := NewConcurrency(1)
	if !c.Acquire("k") {
		t.Fatal("first")
	}
	if c.Acquire("k") {
		t.Fatal("should block")
	}
	c.Release("k")
	if !c.Acquire("k") {
		t.Fatal("after release")
	}
}
