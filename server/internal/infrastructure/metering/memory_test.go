package metering_test

import (
	"testing"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/metering"
)

func TestMemoryEmitList(t *testing.T) {
	m := metering.NewMemory()
	m.Emit(entity.UsageRecord{RequestID: "r1", TenantID: "t1", Status: "success"})
	m.Emit(entity.UsageRecord{RequestID: "r2", TenantID: "t2", Status: "success"})
	if len(m.List("t1")) != 1 {
		t.Fatalf("list=%d", len(m.List("t1")))
	}
	if len(m.List("")) != 2 {
		t.Fatalf("all=%d", len(m.List("")))
	}
}
