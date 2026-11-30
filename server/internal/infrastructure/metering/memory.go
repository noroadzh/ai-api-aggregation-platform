package metering

import (
	"sync"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

type Memory struct {
	mu   sync.Mutex
	byID map[string]entity.UsageRecord
}

func NewMemory() *Memory {
	return &Memory{byID: make(map[string]entity.UsageRecord)}
}

func (m *Memory) Emit(r entity.UsageRecord) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byID[r.RequestID] = r
}

func (m *Memory) Get(requestID string) (entity.UsageRecord, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.byID[requestID]
	return r, ok
}

func (m *Memory) List(tenantID string) []entity.UsageRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]entity.UsageRecord, 0, len(m.byID))
	for _, r := range m.byID {
		if tenantID == "" || r.TenantID == tenantID {
			out = append(out, r)
		}
	}
	return out
}
