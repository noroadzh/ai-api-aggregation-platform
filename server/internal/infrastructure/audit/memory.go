package audit

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

const maxEntries = 2000

type Memory struct {
	mu   sync.Mutex
	seq  atomic.Uint64
	ring []entity.AuditEntry
}

func NewMemory() *Memory {
	return &Memory{ring: make([]entity.AuditEntry, 0, 256)}
}

func (m *Memory) Append(actor, action, target, digest string) {
	e := entity.AuditEntry{
		ID:            fmt.Sprintf("aud_%d", m.seq.Add(1)),
		Actor:         actor,
		Action:        action,
		Target:        target,
		PayloadDigest: digest,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ring = append(m.ring, e)
	if len(m.ring) > maxEntries {
		m.ring = append([]entity.AuditEntry(nil), m.ring[len(m.ring)-maxEntries:]...)
	}
}

func (m *Memory) List(limit int) []entity.AuditEntry {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	n := len(m.ring)
	if n == 0 {
		return nil
	}
	start := 0
	if n > limit {
		start = n - limit
	}
	out := make([]entity.AuditEntry, n-start)
	// newest first
	for i := 0; i < len(out); i++ {
		out[i] = m.ring[n-1-i]
	}
	return out
}
