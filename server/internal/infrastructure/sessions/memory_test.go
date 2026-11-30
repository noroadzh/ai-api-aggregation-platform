package sessions

import (
	"testing"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

func TestMemoryPutGetExpire(t *testing.T) {
	m := NewMemory()
	sess := entity.Session{
		Token: "tok1", Role: entity.RoleAdmin, Username: "admin",
		ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := m.Put(sess); err != nil {
		t.Fatal(err)
	}
	got, ok := m.Get("tok1")
	if !ok || got.Username != "admin" {
		t.Fatalf("get: ok=%v got=%+v", ok, got)
	}
	_ = m.Put(entity.Session{Token: "old", ExpiresAt: time.Now().Add(-time.Second)})
	if _, ok := m.Get("old"); ok {
		t.Fatal("expected expired miss")
	}
	_ = m.Delete("tok1")
	if _, ok := m.Get("tok1"); ok {
		t.Fatal("expected deleted miss")
	}
}
