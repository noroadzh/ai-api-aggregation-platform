package alert

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

// Webhook posts JSON alerts asynchronously. Empty URL => no-op.
type Webhook struct {
	URL    string
	Client *http.Client
}

func NewWebhook(url string) *Webhook {
	return &Webhook{
		URL: url,
		Client: &http.Client{
			Timeout: 3 * time.Second,
		},
	}
}

func (w *Webhook) Notify(ev entity.AlertEvent) {
	if w == nil || w.URL == "" {
		return
	}
	go func() {
		body, err := json.Marshal(ev)
		if err != nil {
			return
		}
		req, err := http.NewRequest(http.MethodPost, w.URL, bytes.NewReader(body))
		if err != nil {
			log.Printf("alert webhook build: %v", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := w.Client.Do(req)
		if err != nil {
			log.Printf("alert webhook send: %v", err)
			return
		}
		_ = res.Body.Close()
		if res.StatusCode >= 300 {
			log.Printf("alert webhook status=%d", res.StatusCode)
		}
	}()
}

// Nop never sends.
type Nop struct{}

func (Nop) Notify(entity.AlertEvent) {}
