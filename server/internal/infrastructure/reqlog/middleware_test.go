package reqlog

import "testing"

func TestRedact(t *testing.T) {
	if Redact("secret-payload-here", 0) != "[redacted]" {
		t.Fatal("expected full redact")
	}
	got := Redact("abcdefghij", 4)
	if got != "abcd…" {
		t.Fatalf("got %q", got)
	}
}
