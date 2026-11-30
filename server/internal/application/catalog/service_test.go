package catalog_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/application/catalog"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

func TestReplace(t *testing.T) {
	s := catalog.New([]entity.ModelAlias{{Alias: "a", Channels: []string{"c1"}}})
	if len(s.ListAliases()) != 1 {
		t.Fatal("seed")
	}
	s.Replace([]entity.ModelAlias{{Alias: "b", Channels: []string{"c2"}}})
	got := s.ListAliases()
	if len(got) != 1 || got[0].Alias != "b" {
		t.Fatalf("%+v", got)
	}
}
