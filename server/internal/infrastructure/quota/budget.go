package quota

import (
	"sync"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

// Budget enforces optional per-tenant / per-project / per-key caps (B-03, F-04, key governance).
type Budget struct {
	mu   sync.Mutex
	byID map[string]*tenantBudget
}

type tenantBudget struct {
	maxReq, maxTok, maxAmt   int64
	usedReq, usedTok, usedAmt int64
}

func NewBudget(tenants []conf.Tenant) *Budget {
	b := &Budget{byID: make(map[string]*tenantBudget)}
	for _, t := range tenants {
		if t.ID == "" {
			continue
		}
		if t.MaxRequests <= 0 && t.MaxTokens <= 0 {
			continue
		}
		b.byID[t.ID] = &tenantBudget{maxReq: t.MaxRequests, maxTok: t.MaxTokens}
	}
	return b
}

// ScopeID returns the budget key for a principal (project overrides tenant).
func ScopeID(tenantID, projectID string) string {
	if projectID != "" {
		return "project:" + projectID
	}
	return tenantID
}

func KeyScope(keyID string) string {
	if keyID == "" {
		return ""
	}
	return "key:" + keyID
}

func (b *Budget) Enabled() bool {
	return b != nil && len(b.byID) > 0
}

// SetLimits configures caps for a scope (tenant id, project:ID, or key:ID).
func (b *Budget) SetLimits(scopeID string, maxReq, maxTok int64) {
	b.SetLimitsFull(scopeID, maxReq, maxTok, 0)
}

func (b *Budget) SetLimitsFull(scopeID string, maxReq, maxTok, maxAmt int64) {
	if b == nil || scopeID == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if maxReq <= 0 && maxTok <= 0 && maxAmt <= 0 {
		delete(b.byID, scopeID)
		return
	}
	if t, ok := b.byID[scopeID]; ok {
		t.maxReq, t.maxTok, t.maxAmt = maxReq, maxTok, maxAmt
		return
	}
	b.byID[scopeID] = &tenantBudget{maxReq: maxReq, maxTok: maxTok, maxAmt: maxAmt}
}

// Allow checks whether one more request with estimated tokens is within budget.
func (b *Budget) Allow(scopeID string, estimateTokens int) bool {
	if b == nil {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	t, ok := b.byID[scopeID]
	if !ok {
		return true
	}
	if t.maxReq > 0 && t.usedReq >= t.maxReq {
		return false
	}
	if t.maxTok > 0 && t.usedTok+int64(estimateTokens) > t.maxTok {
		return false
	}
	if t.maxAmt > 0 && t.usedAmt >= t.maxAmt {
		return false
	}
	return true
}

// Commit records a completed request. actualTokens should be prompt+completion (or estimate).
func (b *Budget) Commit(scopeID string, actualTokens int) {
	b.CommitFull(scopeID, actualTokens, 0)
}

func (b *Budget) CommitFull(scopeID string, actualTokens int, amountMicro int64) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	t, ok := b.byID[scopeID]
	if !ok {
		return
	}
	t.usedReq++
	if actualTokens > 0 {
		t.usedTok += int64(actualTokens)
	}
	if amountMicro > 0 {
		t.usedAmt += amountMicro
	}
}

func (b *Budget) Snapshot(scopeID string) (usedReq, maxReq, usedTok, maxTok int64, ok bool) {
	if b == nil {
		return 0, 0, 0, 0, false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	t, found := b.byID[scopeID]
	if !found {
		return 0, 0, 0, 0, false
	}
	return t.usedReq, t.maxReq, t.usedTok, t.maxTok, true
}
