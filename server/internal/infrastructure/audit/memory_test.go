package audit_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/audit"
)

func TestMemoryAppendListNewestFirst(t *testing.T) {
	m := audit.NewMemory()
	m.Append("a", "login", "console", "")
	m.Append("b", "key.create", "key_1", "sha")
	list := m.List(10)
	if len(list) != 2 {
		t.Fatalf("len=%d", len(list))
	}
	if list[0].Action != "key.create" || list[1].Action != "login" {
		t.Fatalf("%+v", list)
	}
}
