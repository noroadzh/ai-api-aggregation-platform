package openai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

// ImageEdits proxies multipart/form-data to upstream /v1/images/edits (A-06).
func (c *Client) ImageEdits(ctx context.Context, cred entity.ProviderCredential, contentType string, body io.Reader) (*ImageResponse, error) {
	url := strings.TrimRight(cred.BaseURL, "/") + "/v1/images/edits"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		httpReq.Header.Set("Content-Type", contentType)
	}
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
	var out ImageResponse
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
