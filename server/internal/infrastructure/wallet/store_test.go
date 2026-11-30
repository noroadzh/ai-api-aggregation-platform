package wallet_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/wallet"
)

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
