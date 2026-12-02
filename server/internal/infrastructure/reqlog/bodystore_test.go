package reqlog_test

import (
	"testing"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/reqlog"
)

func TestBodyStoreTTL(t *testing.T) {
	s := reqlog.NewBodyStore(20 * time.Millisecond)
	s.Put("r1", "hello")
	if got, ok := s.Get("r1"); !ok || got != "hello" {
		t.Fatalf("got %q ok=%v", got, ok)
	}
	time.Sleep(30 * time.Millisecond)
	if _, ok := s.Get("r1"); ok {
		t.Fatal("expected expired")
	}
}

func TestBodyStoreDisabled(t *testing.T) {
	if reqlog.NewBodyStore(0) != nil {
		t.Fatal("ttl=0 must be nil store")
	}
}
