package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

// ResponseCache stores non-stream chat completions by request fingerprint (E-02).
type ResponseCache struct {
	mu  sync.Mutex
	ttl time.Duration
	m   map[string]entry
}

type entry struct {
	resp entity.ChatResponse
	exp  time.Time
}

func New(ttl time.Duration) *ResponseCache {
	if ttl <= 0 {
		return nil
	}
	return &ResponseCache{ttl: ttl, m: make(map[string]entry)}
}

func (c *ResponseCache) Key(tenantID string, req entity.ChatRequest) string {
	b, _ := json.Marshal(struct {
		Tenant string             `json:"t"`
		Model  string             `json:"m"`
		Msgs   []entity.Message   `json:"msgs"`
	}{Tenant: tenantID, Model: req.Model, Msgs: req.Messages})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (c *ResponseCache) Get(key string) (*entity.ChatResponse, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok || time.Now().After(e.exp) {
		if ok {
			delete(c.m, key)
		}
		return nil, false
	}
	cp := e.resp
	return &cp, true
}

func (c *ResponseCache) Put(key string, resp *entity.ChatResponse) {
	if c == nil || resp == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key] = entry{resp: *resp, exp: time.Now().Add(c.ttl)}
}
