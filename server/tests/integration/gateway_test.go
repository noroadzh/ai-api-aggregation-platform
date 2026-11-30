package integration_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// IT-GATEWAY-01
func TestITHealthAndModels(t *testing.T) {
	h := startHarness(t, "http://example.invalid", nil, nil)
	res, err := http.Get(h.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("health %d", res.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodGet, h.URL+"/v1/models", nil)
	req.Header.Set("Authorization", "Bearer sk-test")
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("models %d", res2.StatusCode)
	}
	var body map[string]any
	_ = json.NewDecoder(res2.Body).Decode(&body)
	data, _ := body["data"].([]any)
	if len(data) == 0 {
		t.Fatal("empty models")
	}
}

// IT-GATEWAY-02
func TestITChatCompletions(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "chatcmpl-x", "object": "chat.completion", "created": 1, "model": "gpt-demo",
			"choices": []map[string]any{{"index": 0, "message": map[string]string{"role": "assistant", "content": "pong"}, "finish_reason": "stop"}},
			"usage":   map[string]int{"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
		})
	}))
	defer upstream.Close()

	h := startHarness(t, upstream.URL, upstream.Client(), nil)
	req, _ := http.NewRequest(http.MethodPost, h.URL+"/v1/chat/completions",
		strings.NewReader(`{"model":"gpt-demo","messages":[{"role":"user","content":"ping"}]}`))
	req.Header.Set("Authorization", "Bearer sk-test")
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("chat %d %s", res.StatusCode, b)
	}

	req2, _ := http.NewRequest(http.MethodPost, h.URL+"/v1/chat/completions",
		strings.NewReader(`{"model":"gpt-demo","messages":[{"role":"user","content":"ping"}]}`))
	res2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 401 {
		t.Fatalf("no key want 401 got %d", res2.StatusCode)
	}
}
