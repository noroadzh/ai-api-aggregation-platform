package authn

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

type Store struct {
	byHash map[string]entity.Principal
}

func NewStore(keys []conf.APIKeyPlain) *Store {
	s := &Store{byHash: make(map[string]entity.Principal, len(keys))}
	for _, k := range keys {
		if k.Key == "" {
			continue
		}
		s.byHash[HashKey(k.Key)] = entity.Principal{KeyID: k.ID, TenantID: k.TenantID, Prefix: k.Prefix}
	}
	return s
}

func HashKey(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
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
	p, ok := s.byHash[HashKey(plain)]
	if !ok {
		return entity.Principal{}, errs.ErrInvalidAPIKey
	}
	return p, nil
}
