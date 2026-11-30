package license

import (
	"testing"
	"time"
)

func TestLicenseExpiry(t *testing.T) {
	exp := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	info := Info{Mode: "instance", ExpiresAt: exp}
	if err := info.Valid(time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if err := info.Valid(time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("expected expired")
	}
	if !info.ExpiringSoon(time.Date(2026, 5, 20, 0, 0, 0, 0, time.UTC), 30*24*time.Hour) {
		t.Fatal("expected soon")
	}
}
