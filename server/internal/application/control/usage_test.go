package control

import "testing"

func TestInDateRange(t *testing.T) {
	if !inDateRange("2026-11-30T12:00:00Z", "", "") {
		t.Fatal("empty bounds")
	}
	if !inDateRange("2026-11-30T12:00:00Z", "2026-11-01", "2026-11-30") {
		t.Fatal("inclusive")
	}
	if inDateRange("2026-10-31T23:00:00Z", "2026-11-01", "2026-11-30") {
		t.Fatal("before")
	}
	if inDateRange("2026-12-01T00:00:00Z", "2026-11-01", "2026-11-30") {
		t.Fatal("after")
	}
}
