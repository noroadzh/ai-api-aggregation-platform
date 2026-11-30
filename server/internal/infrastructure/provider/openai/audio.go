package openai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

// TranscriptionResponse is the OpenAI-compatible JSON body for audio transcriptions.
type TranscriptionResponse struct {
	Text string `json:"text"`
}

// Transcribe proxies a multipart/form-data request to upstream /v1/audio/transcriptions (A-06).
func (c *Client) Transcribe(ctx context.Context, cred entity.ProviderCredential, contentType string, body io.Reader) (*TranscriptionResponse, error) {
	url := strings.TrimRight(cred.BaseURL, "/") + "/v1/audio/transcriptions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", contentType)
	httpReq.Header.Set("Authorization", "Bearer "+cred.APIKey)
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
	var out TranscriptionResponse
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
