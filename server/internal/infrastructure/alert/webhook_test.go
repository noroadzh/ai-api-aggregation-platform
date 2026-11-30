package alert_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/alert"
)

func TestWebhookNotify(t *testing.T) {
	var mu sync.Mutex
	var got entity.AlertEvent
	done := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		_ = json.Unmarshal(b, &got)
		mu.Unlock()
		w.WriteHeader(204)
	}))
	defer ts.Close()

	alert.NewWebhook(ts.URL).Notify(entity.AlertEvent{Type: "insufficient_quota", Severity: "critical", TenantID: "t1"})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout")
	}
	mu.Lock()
	defer mu.Unlock()
	if got.Type != "insufficient_quota" || got.TenantID != "t1" {
		t.Fatalf("%+v", got)
	}
}
