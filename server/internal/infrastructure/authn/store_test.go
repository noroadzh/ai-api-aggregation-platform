package authn_test

import (
	"testing"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/authn"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

// UT-AUTHN-01
func TestAuthenticateBearer(t *testing.T) {
	store := authn.NewStore([]conf.APIKeyPlain{{ID: "k1", TenantID: "t1", Key: "sk-secret", Prefix: "sk-sec"}})
	p, err := store.AuthenticateBearer("Bearer sk-secret")
	if err != nil {
		t.Fatal(err)
	}
	if p.KeyID != "k1" {
		t.Fatalf("%+v", p)
	}
	if _, err := store.AuthenticateBearer("Bearer wrong"); err != errs.ErrInvalidAPIKey {
		t.Fatalf("got %v", err)
	}
}

// UT-AUTHN-02
func TestRevoke(t *testing.T) {
	store := authn.NewStore(nil)
	store.Register("k2", "t1", "sk-live", "sk-li")
	store.Revoke("k2")
	if _, err := store.AuthenticateBearer("Bearer sk-live"); err != errs.ErrInvalidAPIKey {
		t.Fatalf("got %v", err)
	}
}

func TestRotateGrace(t *testing.T) {
	store := authn.NewStore(nil)
	store.Register("k3", "t1", "sk-old-secret-aaaaaaaa", "sk-old")
	prefix, err := store.Rotate(entity.Principal{KeyID: "k3", TenantID: "t1"}, "sk-new-secret-bbbbbbbb", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if prefix == "" {
		t.Fatal("empty prefix")
	}
	if _, err := store.AuthenticateBearer("Bearer sk-new-secret-bbbbbbbb"); err != nil {
		t.Fatalf("new key: %v", err)
	}
	if _, err := store.AuthenticateBearer("Bearer sk-old-secret-aaaaaaaa"); err != nil {
		t.Fatalf("old key in grace: %v", err)
	}
	store.SweepGrace(time.Now().UTC().Add(2 * time.Hour))
	if _, err := store.AuthenticateBearer("Bearer sk-old-secret-aaaaaaaa"); err != errs.ErrInvalidAPIKey {
		t.Fatalf("old after grace: %v", err)
	}
	if _, err := store.AuthenticateBearer("Bearer sk-new-secret-bbbbbbbb"); err != nil {
		t.Fatalf("new after grace: %v", err)
	}
}
