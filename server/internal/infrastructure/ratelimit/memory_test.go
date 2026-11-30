package ratelimit_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/ratelimit"
)

func TestMemoryRPM(t *testing.T) {
	m := ratelimit.NewMemory(2, 10000)
	if !m.Allow("k1") || !m.Allow("k1") {
		t.Fatal("first two should pass")
	}
	if m.Allow("k1") {
		t.Fatal("third should fail")
	}
	if !m.Allow("k2") {
		t.Fatal("other key ok")
	}
}

func TestMemoryTPM(t *testing.T) {
	m := ratelimit.NewMemory(100, 1000)
	if !m.ReserveTPM("k1", 600) {
		t.Fatal("600 should pass")
	}
	if m.ReserveTPM("k1", 500) {
		t.Fatal("500 more should fail")
	}
	if !m.ReserveTPM("k1", 400) {
		t.Fatal("400 more should pass")
	}
	m.AddTPM("k1", 50)
}
