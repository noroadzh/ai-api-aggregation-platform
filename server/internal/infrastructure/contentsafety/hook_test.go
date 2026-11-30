package contentsafety

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHookDisabledAllows(t *testing.T) {
	h := New(false, "")
	if err := h.Check(context.Background(), "t", "k", "m", []string{"hi"}); err != nil {
		t.Fatal(err)
	}
}

func TestHookBlocks(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"allow": false, "reason": "policy"})
	}))
	defer ts.Close()
	h := New(true, ts.URL)
	if err := h.Check(context.Background(), "t", "k", "m", []string{"bad"}); err == nil {
		t.Fatal("expected block")
	}
}
