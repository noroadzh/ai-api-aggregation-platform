package sessions

import (
	"sync"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

type Memory struct {
	mu   sync.RWMutex
	byTok map[string]entity.Session
}

func NewMemory() *Memory {
	return &Memory{byTok: make(map[string]entity.Session)}
}

func (m *Memory) Put(sess entity.Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byTok[sess.Token] = sess
	return nil
}

func (m *Memory) Get(token string) (entity.Session, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.byTok[token]
	if !ok || time.Now().After(s.ExpiresAt) {
		return entity.Session{}, false
	}
	return s, true
}

func (m *Memory) Delete(token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.byTok, token)
	return nil
}
