package routing

import (
	"testing"
	"time"
)

func TestHealthOpensAndRecovers(t *testing.T) {
	h := NewHealth(2, time.Minute)
	now := time.Unix(1000, 0)
	h.now = func() time.Time { return now }

	h.Fail("c1")
	if h.Open("c1") {
		t.Fatal("should not open after 1 fail")
	}
	h.Fail("c1")
	if !h.Open("c1") {
		t.Fatal("expected open")
	}
	h.OK("c1")
	if h.Open("c1") {
		t.Fatal("expected closed after OK")
	}
}
