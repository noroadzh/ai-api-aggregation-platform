package azure

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

// Client talks Azure OpenAI Chat Completions (api-key header + deployments path).
type Client struct {
	HTTP       *http.Client
	APIVersion string
}

func New(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{HTTP: httpClient, APIVersion: "2024-02-15-preview"}
}

func (c *Client) Type() string { return "azure" }

func (c *Client) chatURL(base, deployment string) string {
	u := strings.TrimRight(base, "/") + "/openai/deployments/" + url.PathEscape(deployment) + "/chat/completions"
	v := c.APIVersion
	if v == "" {
		v = "2024-02-15-preview"
	}
	return u + "?api-version=" + url.QueryEscape(v)
}

func (c *Client) Chat(ctx context.Context, cred entity.ProviderCredential, req *entity.ChatRequest) (*entity.ChatResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.chatURL(cred.BaseURL, req.Model), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("api-key", cred.APIKey)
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
	var out entity.ChatResponse
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ChatStream(ctx context.Context, cred entity.ProviderCredential, req *entity.ChatRequest) (<-chan entity.StreamEvent, error) {
	streamReq := *req
	streamReq.Stream = true
	body, err := json.Marshal(streamReq)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.chatURL(cred.BaseURL, req.Model), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("api-key", cred.APIKey)
	httpReq.Header.Set("Accept", "text/event-stream")
	res, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return nil, &HTTPError{StatusCode: res.StatusCode, Body: string(b)}
	}
	ch := make(chan entity.StreamEvent)
	go func() {
		defer close(ch)
		defer res.Body.Close()
		sc := bufio.NewScanner(res.Body)
		for sc.Scan() {
			line := sc.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if payload == "[DONE]" {
				ch <- entity.StreamEvent{Done: true}
				return
			}
			ch <- entity.StreamEvent{Data: []byte(payload)}
		}
	}()
	return ch, nil
}

type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("azure upstream status %d: %s", e.StatusCode, e.Body)
}
func (e *HTTPError) Status() int { return e.StatusCode }
