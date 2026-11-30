package routing_test

import (
	"math/rand"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/routing"
)

func TestUnknownModel(t *testing.T) {
	r := routing.New(nil, nil, rand.New(rand.NewSource(1)))
	if _, err := r.OrderForAttempt("nope"); err != errs.ErrInvalidModel {
		t.Fatalf("got %v", err)
	}
}

func TestPriorityPreferred(t *testing.T) {
	r := routing.New(
		[]entity.ModelAlias{{Alias: "m", Channels: []string{"low", "high"}}},
		[]entity.Channel{
			{ID: "low", Provider: "openai", Weight: 100, Priority: 1, Enabled: true},
			{ID: "high", Provider: "openai", Weight: 100, Priority: 10, Enabled: true},
		},
		rand.New(rand.NewSource(42)),
	)
	ord, err := r.OrderForAttempt("m")
	if err != nil {
		t.Fatal(err)
	}
	if ord[0].ID != "high" {
		t.Fatalf("got %s", ord[0].ID)
	}
}
