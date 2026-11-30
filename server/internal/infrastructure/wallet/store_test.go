package wallet_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/wallet"
)

// UT-WALLET-01
func TestCreateAndRedeem(t *testing.T) {
	s := wallet.New()
	codes, err := s.Create(1_000_000, "USD", "promo", 1)
	if err != nil || len(codes) != 1 {
		t.Fatalf("create: %v %#v", err, codes)
	}
	got, err := s.Redeem(codes[0].Code, "user")
	if err != nil {
		t.Fatal(err)
	}
	if got.AmountMicro != 1_000_000 {
		t.Fatalf("amount=%d", got.AmountMicro)
	}
	if _, err := s.Redeem(codes[0].Code, "user"); err == nil {
		t.Fatal("expected reuse failure")
	}
}

// UT-WALLET-02
func TestCreateInvalidAmount(t *testing.T) {
	s := wallet.New()
	if _, err := s.Create(0, "USD", "", 1); err == nil {
		t.Fatal("expected invalid_amount")
	}
}
