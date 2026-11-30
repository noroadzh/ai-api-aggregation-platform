package pricebook

import (
	"context"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

func TestNilStoreNoop(t *testing.T) {
	var s *Store
	if _, ok, err := s.Load(context.Background(), "pb"); err != nil || ok {
		t.Fatalf("nil load ok=%v err=%v", ok, err)
	}
	if err := s.Save(context.Background(), entity.PriceBook{ID: "pb"}); err != nil {
		t.Fatal(err)
	}
	if New(nil) != nil {
		t.Fatal("New(nil) should be nil")
	}
}
