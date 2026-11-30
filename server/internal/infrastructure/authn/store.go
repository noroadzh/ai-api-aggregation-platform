package authn

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

type Store struct {
	mu     sync.RWMutex
	byHash map[string]entity.Principal
	byID   map[string]string // key id -> hash (for revoke)
}

func NewStore(keys []conf.APIKeyPlain) *Store {
	s := &Store{
		byHash: make(map[string]entity.Principal, len(keys)),
		byID:   make(map[string]string, len(keys)),
	}
	for _, k := range keys {
		if k.Key == "" {
			continue
		}
		s.Register(k.ID, k.TenantID, k.Key, k.Prefix)
	}
	return s
}

func HashKey(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func (s *Store) Register(id, tenantID, plain, prefix string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := HashKey(plain)
	s.byHash[h] = entity.Principal{KeyID: id, TenantID: tenantID, Prefix: prefix}
	s.byID[id] = h
}

func (s *Store) Revoke(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h, ok := s.byID[id]; ok {
		delete(s.byHash, h)
		delete(s.byID, id)
	}
}

func (s *Store) AuthenticateBearer(header string) (entity.Principal, error) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return entity.Principal{}, errs.ErrInvalidAPIKey
	}
	plain := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	if plain == "" {
		return entity.Principal{}, errs.ErrInvalidAPIKey
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.byHash[HashKey(plain)]
	if !ok {
		return entity.Principal{}, errs.ErrInvalidAPIKey
	}
	return p, nil
}
