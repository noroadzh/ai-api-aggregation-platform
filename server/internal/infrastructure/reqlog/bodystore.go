package reqlog

import (
	"sync"
	"time"
)

// BodyStore holds redacted request/response body snippets by request_id with TTL.
type BodyStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	entries map[string]bodyEntry
}

type bodyEntry struct {
	body    string
	expires time.Time
}

func NewBodyStore(ttl time.Duration) *BodyStore {
	if ttl <= 0 {
		return nil
	}
	return &BodyStore{ttl: ttl, entries: make(map[string]bodyEntry)}
}

func (s *BodyStore) Put(requestID, body string) {
	if s == nil || requestID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purgeLocked(time.Now())
	s.entries[requestID] = bodyEntry{body: body, expires: time.Now().Add(s.ttl)}
}

func (s *BodyStore) Get(requestID string) (string, bool) {
	if s == nil || requestID == "" {
		return "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.purgeLocked(now)
	e, ok := s.entries[requestID]
	if !ok || now.After(e.expires) {
		delete(s.entries, requestID)
		return "", false
	}
	return e.body, true
}

func (s *BodyStore) purgeLocked(now time.Time) {
	for k, e := range s.entries {
		if now.After(e.expires) {
			delete(s.entries, k)
		}
	}
}
