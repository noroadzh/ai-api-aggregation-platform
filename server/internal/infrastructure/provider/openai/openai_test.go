package openai_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/openai"
)

func TestChatSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "chatcmpl-1", "object": "chat.completion", "created": 1, "model": "gpt-demo",
			"choices": []map[string]any{{
				"index": 0,
				"message": map[string]string{"role": "assistant", "content": "hi"},
				"finish_reason": "stop",
			}},
			"usage": map[string]int{"prompt_tokens": 3, "completion_tokens": 1, "total_tokens": 4},
		})
	}))
	defer srv.Close()

	c := openai.New(srv.Client())
	res, err := c.Chat(context.Background(), entity.ProviderCredential{BaseURL: srv.URL, APIKey: "k"}, &entity.ChatRequest{
		Model:    "gpt-demo",
		Messages: []entity.Message{{Role: "user", Content: "hello"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Choices[0].Message.Content != "hi" {
		t.Fatalf("got %+v", res)
	}
	if res.Usage == nil || res.Usage.PromptTokens != 3 {
		t.Fatalf("usage %+v", res.Usage)
	}
}
