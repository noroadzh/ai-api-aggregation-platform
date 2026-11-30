package userstore_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
)

func TestAttachDBNilNoop(t *testing.T) {
	m := userstore.NewMemory(&conf.File{})
	if err := m.AttachDB(nil); err != nil {
		t.Fatal(err)
	}
	if len(m.List()) == 0 {
		t.Fatal("expected seeded users")
	}
}
