package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

type SpeechRequest struct {
	Model          string  `json:"model"`
	Input          string  `json:"input"`
	Voice          string  `json:"voice,omitempty"`
	ResponseFormat string  `json:"response_format,omitempty"`
	Speed          float64 `json:"speed,omitempty"`
}

// Speech proxies JSON to upstream /v1/audio/speech and returns raw audio bytes (A-06).
func (c *Client) Speech(ctx context.Context, cred entity.ProviderCredential, req SpeechRequest) (data []byte, contentType string, err error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, "", err
	}
	url := strings.TrimRight(cred.BaseURL, "/") + "/v1/audio/speech"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+cred.APIKey)
	res, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, "", err
	}
	if res.StatusCode >= 300 {
		return nil, "", &HTTPError{StatusCode: res.StatusCode, Body: string(b)}
	}
	ct := res.Header.Get("Content-Type")
	if ct == "" {
		ct = "audio/mpeg"
	}
	return b, ct, nil
}
