package userstore_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/userstore"
)

// UT-USERSTORE-01
func TestRegisterLoginSession(t *testing.T) {
	m := userstore.NewMemory(&conf.File{Auth: conf.Auth{AllowRegister: true, RegisterBonusMicro: 1000}})
	u, err := m.Register("alice", "secret12", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	got, err := m.Authenticate("alice", "secret12")
	if err != nil || got.ID != u.ID {
		t.Fatalf("%v %+v", err, got)
	}
	if _, err := m.Authenticate("alice", "bad"); err == nil {
		t.Fatal("expected auth fail")
	}
	sess, err := m.IssueSession(got)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m.Session(sess.Token); !ok {
		t.Fatal("session missing")
	}
}

// UT-USERSTORE-02
func TestCreditAndAdjust(t *testing.T) {
	m := userstore.NewMemory(&conf.File{
		Users: []conf.SeedUser{{Username: "u1", Password: "p", Role: "user", TenantID: "t1", BalanceMicro: 0}},
	})
	u, err := m.CreditUser("u1", 5_000_000)
	if err != nil || u.BalanceMicro != 5_000_000 {
		t.Fatalf("%v %+v", err, u)
	}
	u2, err := m.AdjustBalance(u.ID, -1_000_000)
	if err != nil || u2.BalanceMicro != 4_000_000 {
		t.Fatalf("%v %+v", err, u2)
	}
}

// UT-USERSTORE-03
func TestEmailVerifyGate(t *testing.T) {
	m := userstore.NewMemory(&conf.File{Auth: conf.Auth{AllowRegister: true, RequireEmailVerify: true}})
	u, err := m.Register("bob", "secret12", "Bob")
	if err != nil {
		t.Fatal(err)
	}
	if u.Status != "pending" {
		t.Fatalf("status=%s", u.Status)
	}
	if _, err := m.Authenticate("bob", "secret12"); err == nil || err.Error() != "email_unverified" {
		t.Fatalf("got %v", err)
	}
	tok := m.PeekVerifyToken("bob")
	if tok == "" {
		t.Fatal("empty token")
	}
	if _, err := m.VerifyEmail(tok); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Authenticate("bob", "secret12"); err != nil {
		t.Fatal(err)
	}
}
