package balance

import (
	"sync"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

type entry struct {
	micro    int64
	currency string
}

// Memory holds optional per-tenant balances. Empty book => disabled (unlimited).
type Memory struct {
	mu   sync.Mutex
	byID map[string]*entry
}

func NewMemory(tenants []conf.Tenant) *Memory {
	m := &Memory{byID: make(map[string]*entry, len(tenants))}
	for _, t := range tenants {
		if t.ID == "" {
			continue
		}
		cur := t.Currency
		if cur == "" {
			cur = "USD"
		}
		m.byID[t.ID] = &entry{micro: t.BalanceMicro, currency: cur}
	}
	return m
}

func (m *Memory) Enabled() bool {
	return len(m.byID) > 0
}

func (m *Memory) HasCredit(tenantID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.byID[tenantID]
	if !ok {
		// Unknown tenant while book is enabled: deny to avoid free ride.
		return false
	}
	return e.micro > 0
}

func (m *Memory) Debit(tenantID string, micro int64) {
	if micro == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.byID[tenantID]
	if !ok {
		return
	}
	e.micro -= micro
}

func (m *Memory) Get(tenantID string) (int64, string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.byID[tenantID]
	if !ok {
		return 0, "", false
	}
	return e.micro, e.currency, true
}
