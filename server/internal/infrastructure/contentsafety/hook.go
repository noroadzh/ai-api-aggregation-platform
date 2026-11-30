package contentsafety

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Hook calls an external content-safety service when enabled (S-05).
type Hook struct {
	Enabled bool
	URL     string
	Client  *http.Client
}

type request struct {
	TenantID string   `json:"tenant_id"`
	KeyID    string   `json:"key_id"`
	Model    string   `json:"model"`
	Texts    []string `json:"texts"`
}

type response struct {
	Allow  bool   `json:"allow"`
	Reason string `json:"reason"`
}

func New(enabled bool, url string) *Hook {
	return &Hook{
		Enabled: enabled,
		URL:     url,
		Client:  &http.Client{Timeout: 3 * time.Second},
	}
}

// Check returns nil if allowed. When disabled or URL empty, always allow.
func (h *Hook) Check(ctx context.Context, tenantID, keyID, model string, texts []string) error {
	if h == nil || !h.Enabled {
		return nil
	}
	if h.URL == "" {
		return fmt.Errorf("content_safety enabled but webhook_url empty")
	}
	body, err := json.Marshal(request{TenantID: tenantID, KeyID: keyID, Model: model, Texts: texts})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := h.Client.Do(req)
	if err != nil {
		return fmt.Errorf("content_safety unreachable: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("content_safety status %d", res.StatusCode)
	}
	var out response
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return err
	}
	if !out.Allow {
		if out.Reason == "" {
			out.Reason = "blocked by content safety"
		}
		return fmt.Errorf("%s", out.Reason)
	}
	return nil
}
