package risk

import "testing"

func TestFindSecretLeak(t *testing.T) {
	if _, ok := FindSecretLeak("hello world"); ok {
		t.Fatal("no leak")
	}
	kind, ok := FindSecretLeak("use sk-abcdefghijklmnopqrstuvwxyz1234 please")
	if !ok || kind != "openai_sk" {
		t.Fatalf("kind=%s ok=%v", kind, ok)
	}
	kind, ok = FindSecretLeak(`{"key":"sk-ant-api03-abcdefghijklmnopqrst"}`)
	if !ok || kind != "anthropic_sk" {
		t.Fatalf("kind=%s ok=%v", kind, ok)
	}
}
