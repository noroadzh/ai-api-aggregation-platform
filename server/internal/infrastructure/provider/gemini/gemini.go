package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
)

// Client calls Google Gemini generateContent and maps to OpenAI-shaped ChatResponse.
type Client struct {
	HTTP *http.Client
}

func New(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{HTTP: httpClient}
}

func (c *Client) Type() string { return "gemini" }

type geminiReq struct {
	Contents []geminiContent `json:"contents"`
}
type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}
type geminiPart struct {
	Text string `json:"text"`
}
type geminiRes struct {
	Candidates []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	UsageMetadata *struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
	} `json:"usageMetadata"`
}

func (c *Client) Chat(ctx context.Context, cred entity.ProviderCredential, req *entity.ChatRequest) (*entity.ChatResponse, error) {
	var contents []geminiContent
	for _, m := range req.Messages {
		role := m.Role
		if role == "assistant" {
			role = "model"
		}
		contents = append(contents, geminiContent{Role: role, Parts: []geminiPart{{Text: m.Content}}})
	}
	body, err := json.Marshal(geminiReq{Contents: contents})
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(cred.BaseURL, "/") + "/v1beta/models/" + url.PathEscape(req.Model) + ":generateContent"
	if cred.APIKey != "" {
		endpoint += "?key=" + url.QueryEscape(cred.APIKey)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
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
	var gr geminiRes
	if err := json.Unmarshal(b, &gr); err != nil {
		return nil, err
	}
	text := ""
	if len(gr.Candidates) > 0 && len(gr.Candidates[0].Content.Parts) > 0 {
		text = gr.Candidates[0].Content.Parts[0].Text
	}
	out := &entity.ChatResponse{
		ID: "gemini", Object: "chat.completion", Model: req.Model,
		Choices: []entity.Choice{{Index: 0, Message: entity.Message{Role: "assistant", Content: text}, FinishReason: "stop"}},
	}
	if gr.UsageMetadata != nil {
		out.Usage = &entity.Usage{
			PromptTokens: gr.UsageMetadata.PromptTokenCount, CompletionTokens: gr.UsageMetadata.CandidatesTokenCount,
			TotalTokens: gr.UsageMetadata.PromptTokenCount + gr.UsageMetadata.CandidatesTokenCount,
		}
	}
	return out, nil
}

func (c *Client) ChatStream(context.Context, entity.ProviderCredential, *entity.ChatRequest) (<-chan entity.StreamEvent, error) {
	return nil, errs.ErrStreamUnsupported
}

type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("gemini upstream status %d: %s", e.StatusCode, e.Body)
}
func (e *HTTPError) Status() int { return e.StatusCode }
