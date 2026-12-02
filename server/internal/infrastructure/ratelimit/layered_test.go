package ratelimit_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/ratelimit"
)

func TestTenantLayerBlocksAcrossKeys(t *testing.T) {
	tenant := ratelimit.NewMemory(1, 1000)
	if !tenant.Allow("tenant:t1") {
		t.Fatal("first allow")
	}
	if tenant.Allow("tenant:t1") {
		t.Fatal("second should block regardless of key")
	}
}
