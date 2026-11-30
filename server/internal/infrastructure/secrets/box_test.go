package secrets_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/secrets"
)

func TestBoxRoundTrip(t *testing.T) {
	b, err := secrets.NewBox("dev-kek")
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := b.Seal("sk-secret")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := b.Open(sealed)
	if err != nil || plain != "sk-secret" {
		t.Fatalf("got %q err=%v", plain, err)
	}
}
