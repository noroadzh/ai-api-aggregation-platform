package controlstore_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/controlstore"
)

// UT-CONTROLSTORE-01
func TestChannelCRUD(t *testing.T) {
	cfg := &conf.File{}
	auth := authn.NewStore(nil)
	m := controlstore.NewMemory(cfg, auth, nil)
	view, err := m.UpsertChannel(controlstore.ChannelInput{
		ID: "c9", Name: "N", Provider: "openai", BaseURL: "http://x", APIKey: "secret", Weight: 1, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if view.ID != "c9" {
		t.Fatalf("%+v", view)
	}
	list := m.ListChannels()
	found := false
	for _, ch := range list {
		if ch.ID == "c9" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("not listed")
	}
	if !m.DeleteChannel("c9") {
		t.Fatal("delete")
	}
}

// UT-CONTROLSTORE-02
func TestAliasCRUD(t *testing.T) {
	m := controlstore.NewMemory(&conf.File{
		Channels: []conf.Channel{{ID: "c1", Provider: "openai", BaseURL: "http://x", Enabled: true, Weight: 1}},
	}, authn.NewStore(nil), nil)
	if _, err := m.UpsertAlias(controlstore.AliasInput{Alias: "m1", ChannelIDs: []string{"c1"}, Description: "d"}); err != nil {
		t.Fatal(err)
	}
	if !m.DeleteAlias("m1") {
		t.Fatal("delete alias")
	}
	aliases, _ := m.Snapshot()
	for _, a := range aliases {
		if a.Alias == "m1" {
			t.Fatal("still present")
		}
	}
}
