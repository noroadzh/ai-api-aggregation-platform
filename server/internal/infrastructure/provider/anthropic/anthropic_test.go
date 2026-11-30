package anthropic_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/provider/anthropic"
)

func TestChatMapsToOpenAIShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Fatalf("path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-demo",
			"content":     []map[string]string{{"type": "text", "text": "bonjour"}},
			"stop_reason": "end_turn",
			"usage":       map[string]int{"input_tokens": 2, "output_tokens": 1},
		})
	}))
	defer srv.Close()

	c := anthropic.New(srv.Client())
	res, err := c.Chat(context.Background(), entity.ProviderCredential{BaseURL: srv.URL, APIKey: "k"}, &entity.ChatRequest{
		Model:    "claude-demo",
		Messages: []entity.Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Object != "chat.completion" || res.Choices[0].Message.Content != "bonjour" {
		t.Fatalf("got %+v", res)
	}
	if res.Usage.PromptTokens != 2 || res.Usage.CompletionTokens != 1 {
		t.Fatalf("usage %+v", res.Usage)
	}
}
