package authn

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

type Store struct {
	mu     sync.RWMutex
	byHash map[string]entity.Principal
	byID   map[string]string // key id -> hash (for revoke)
	db     *sql.DB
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
	s.RegisterHash(id, tenantID, HashKey(plain), prefix)
}

func (s *Store) RegisterHash(id, tenantID, hash, prefix string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byHash[hash] = entity.Principal{KeyID: id, TenantID: tenantID, Prefix: prefix}
	s.byID[id] = hash
}

func (s *Store) Revoke(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h, ok := s.byID[id]; ok {
		delete(s.byHash, h)
		delete(s.byID, id)
	}
	if s.db != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = s.db.ExecContext(ctx, `UPDATE api_keys SET status='revoked' WHERE id=$1`, id)
	}
}

func (s *Store) PersistKey(id, tenantID, name, plain, prefix, status string) error {
	if s.db == nil {
		return nil
	}
	if status == "" {
		status = "active"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := s.db.ExecContext(ctx, `
INSERT INTO api_keys (id, tenant_id, name, key_hash, prefix, status)
VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (id) DO UPDATE SET
  tenant_id=EXCLUDED.tenant_id, name=EXCLUDED.name, key_hash=EXCLUDED.key_hash,
  prefix=EXCLUDED.prefix, status=EXCLUDED.status`,
		id, tenantID, name, HashKey(plain), prefix, status,
	)
	return err
}

// AttachDB loads active api_keys into the authenticator (P10).
func (s *Store) AttachDB(db *sql.DB) error {
	if db == nil {
		return nil
	}
	s.mu.Lock()
	s.db = db
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	rows, err := db.QueryContext(ctx, `
SELECT id, tenant_id, key_hash, prefix FROM api_keys WHERE status='active'`)
	if err != nil {
		return fmt.Errorf("load api_keys: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, tenantID, hash, prefix string
		if err := rows.Scan(&id, &tenantID, &hash, &prefix); err != nil {
			return err
		}
		s.RegisterHash(id, tenantID, hash, prefix)
	}
	return rows.Err()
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
