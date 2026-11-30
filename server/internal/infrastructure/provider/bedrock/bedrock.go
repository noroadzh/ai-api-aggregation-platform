package bedrock

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
)

// Client invokes Bedrock Runtime-compatible HTTP (local proxy / stub friendly).
// POST {base}/model/{model}/invoke with {"messages":[...]} JSON; expects OpenAI-like or {"content":"..."} response.
type Client struct {
	HTTP *http.Client
}

func New(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{HTTP: httpClient}
}

func (c *Client) Type() string { return "bedrock" }

func (c *Client) Chat(ctx context.Context, cred entity.ProviderCredential, req *entity.ChatRequest) (*entity.ChatResponse, error) {
	payload := map[string]any{"messages": req.Messages, "model": req.Model}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	url := strings.TrimRight(cred.BaseURL, "/") + "/model/" + req.Model + "/invoke"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if cred.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+cred.APIKey)
	}
	res, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		return nil, &HTTPError{StatusCode: res.StatusCode, Body: string(b)}
	}
	var openAI entity.ChatResponse
	if json.Unmarshal(b, &openAI) == nil && len(openAI.Choices) > 0 {
		return &openAI, nil
	}
	var simple struct {
		Content string `json:"content"`
	}
	_ = json.Unmarshal(b, &simple)
	return &entity.ChatResponse{
		ID: "bedrock", Object: "chat.completion", Model: req.Model,
		Choices: []entity.Choice{{Index: 0, Message: entity.Message{Role: "assistant", Content: simple.Content}, FinishReason: "stop"}},
	}, nil
}

func (c *Client) ChatStream(context.Context, entity.ProviderCredential, *entity.ChatRequest) (<-chan entity.StreamEvent, error) {
	return nil, errs.ErrStreamUnsupported
}

type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("bedrock upstream status %d: %s", e.StatusCode, e.Body)
}
func (e *HTTPError) Status() int { return e.StatusCode }
