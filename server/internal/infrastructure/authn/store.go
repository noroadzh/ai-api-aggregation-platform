package authn

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/errs"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/conf"
)

type Store struct {
	mu         sync.RWMutex
	byHash     map[string]entity.Principal
	byID       map[string]string    // key id -> current hash
	status     map[string]string    // key id -> active|disabled|revoked
	prevHash   map[string]string    // key id -> previous hash (grace)
	graceUntil map[string]time.Time // key id -> when previous hash expires
	db         *sql.DB
}

func NewStore(keys []conf.APIKeyPlain) *Store {
	s := &Store{
		byHash:     make(map[string]entity.Principal, len(keys)),
		byID:       make(map[string]string, len(keys)),
		status:     make(map[string]string, len(keys)),
		prevHash:   make(map[string]string),
		graceUntil: make(map[string]time.Time),
	}
	for _, k := range keys {
		if k.Key == "" {
			continue
		}
		s.RegisterFull(k)
	}
	return s
}

func (s *Store) RegisterFull(k conf.APIKeyPlain) {
	p := entity.Principal{
		KeyID: k.ID, TenantID: k.TenantID, Prefix: k.Prefix,
		ProjectID: k.ProjectID, AllowedModels: append([]string(nil), k.AllowedModels...),
		AllowedIPs: append([]string(nil), k.AllowedIPs...),
	}
	if k.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, k.ExpiresAt); err == nil {
			p.ExpiresAt = t
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	h := HashKey(k.Key)
	s.byHash[h] = p
	s.byID[k.ID] = h
	s.status[k.ID] = "active"
}

func HashKey(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func (s *Store) Register(id, tenantID, plain, prefix string) {
	s.RegisterPrincipal(entity.Principal{KeyID: id, TenantID: tenantID, Prefix: prefix}, plain, "active")
}

func (s *Store) RegisterWithProject(id, tenantID, projectID, plain, prefix string) {
	s.RegisterPrincipal(entity.Principal{KeyID: id, TenantID: tenantID, ProjectID: projectID, Prefix: prefix}, plain, "active")
}

func (s *Store) RegisterPrincipal(p entity.Principal, plain, status string) {
	if status == "" {
		status = "active"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	h := HashKey(plain)
	s.byID[p.KeyID] = h
	s.status[p.KeyID] = status
	if status == "active" {
		s.byHash[h] = p
	} else {
		delete(s.byHash, h)
	}
}

func (s *Store) RegisterHash(id, tenantID, projectID, hash, prefix string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byHash[hash] = entity.Principal{KeyID: id, TenantID: tenantID, ProjectID: projectID, Prefix: prefix}
	s.byID[id] = hash
	s.status[id] = "active"
}

// PutPrincipal updates in-memory principal fields for an existing key id.
func (s *Store) PutPrincipal(p entity.Principal, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.byID[p.KeyID]
	if !ok {
		return
	}
	if status == "" {
		status = s.status[p.KeyID]
	}
	if status == "" {
		status = "active"
	}
	s.status[p.KeyID] = status
	if status == "active" {
		s.byHash[h] = p
	} else {
		delete(s.byHash, h)
	}
}

func (s *Store) SetStatus(id, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.byID[id]
	if !ok {
		return
	}
	s.status[id] = status
	if status == "active" {
		// principal must already be in byID; restore requires principal copy — caller uses PutPrincipal
		_ = h
	} else {
		delete(s.byHash, h)
	}
}

func (s *Store) Revoke(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h, ok := s.byID[id]; ok {
		delete(s.byHash, h)
		delete(s.byID, id)
	}
	if ph, ok := s.prevHash[id]; ok {
		delete(s.byHash, ph)
		delete(s.prevHash, id)
		delete(s.graceUntil, id)
	}
	s.status[id] = "revoked"
	if s.db != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = s.db.ExecContext(ctx, `UPDATE api_keys SET status='revoked', previous_key_hash=NULL, grace_until=NULL WHERE id=$1`, id)
	}
}

// Rotate replaces the current secret; old hash remains valid until grace ends (S-01).
func (s *Store) Rotate(p entity.Principal, newPlain string, grace time.Duration) (prefix string, err error) {
	if p.KeyID == "" || newPlain == "" {
		return "", fmt.Errorf("invalid_rotate")
	}
	if grace <= 0 {
		grace = 24 * time.Hour
	}
	newHash := HashKey(newPlain)
	prefix = newPlain
	if len(prefix) > 7 {
		prefix = prefix[:7]
	}
	p.Prefix = prefix
	until := time.Now().UTC().Add(grace)

	s.mu.Lock()
	defer s.mu.Unlock()
	if st := s.status[p.KeyID]; st != "" && st != "active" {
		return "", fmt.Errorf("key_not_active")
	}
	oldHash, ok := s.byID[p.KeyID]
	if !ok {
		return "", fmt.Errorf("not_found")
	}
	// Drop any prior grace secret immediately.
	if ph, ok := s.prevHash[p.KeyID]; ok {
		delete(s.byHash, ph)
	}
	s.prevHash[p.KeyID] = oldHash
	s.graceUntil[p.KeyID] = until
	s.byID[p.KeyID] = newHash
	s.byHash[newHash] = p
	// Keep old hash pointing at same principal during grace.
	s.byHash[oldHash] = p
	s.status[p.KeyID] = "active"

	if s.db != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = s.db.ExecContext(ctx, `
UPDATE api_keys SET key_hash=$2, prefix=$3, previous_key_hash=$4, grace_until=$5 WHERE id=$1`,
			p.KeyID, newHash, prefix, oldHash, until)
	}
	return prefix, nil
}

// SweepGrace removes expired previous hashes.
func (s *Store) SweepGrace(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, until := range s.graceUntil {
		if now.After(until) {
			if ph := s.prevHash[id]; ph != "" {
				// Only delete if it is not the current hash.
				if s.byID[id] != ph {
					delete(s.byHash, ph)
				}
			}
			delete(s.prevHash, id)
			delete(s.graceUntil, id)
			if s.db != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				_, _ = s.db.ExecContext(ctx, `UPDATE api_keys SET previous_key_hash=NULL, grace_until=NULL WHERE id=$1`, id)
				cancel()
			}
		}
	}
}

func (s *Store) PersistKey(id, tenantID, name, plain, prefix, status string) error {
	return s.PersistKeyWithProject(id, tenantID, "", name, plain, prefix, status)
}

func (s *Store) PersistKeyWithProject(id, tenantID, projectID, name, plain, prefix, status string) error {
	view := entity.APIKeyView{
		ID: id, TenantID: tenantID, ProjectID: projectID, Name: name, Prefix: prefix, Status: status,
	}
	return s.PersistAPIKey(view, plain)
}

func (s *Store) PersistAPIKey(view entity.APIKeyView, plain string) error {
	if s.db == nil {
		return nil
	}
	if view.Status == "" {
		view.Status = "active"
	}
	models, _ := json.Marshal(view.AllowedModels)
	if view.AllowedModels == nil {
		models = []byte("[]")
	}
	ips, _ := json.Marshal(view.AllowedIPs)
	if view.AllowedIPs == nil {
		ips = []byte("[]")
	}
	var exp any
	if view.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, view.ExpiresAt); err == nil {
			exp = t.UTC()
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := s.db.ExecContext(ctx, `
INSERT INTO api_keys (
  id, tenant_id, project_id, name, key_hash, prefix, status,
  max_requests, max_tokens, max_amount_micro, allowed_models, allowed_ips, expires_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
ON CONFLICT (id) DO UPDATE SET
  tenant_id=EXCLUDED.tenant_id, project_id=EXCLUDED.project_id, name=EXCLUDED.name,
  key_hash=COALESCE(NULLIF(EXCLUDED.key_hash,''), api_keys.key_hash),
  prefix=EXCLUDED.prefix, status=EXCLUDED.status,
  max_requests=EXCLUDED.max_requests, max_tokens=EXCLUDED.max_tokens,
  max_amount_micro=EXCLUDED.max_amount_micro,
  allowed_models=EXCLUDED.allowed_models, allowed_ips=EXCLUDED.allowed_ips,
  expires_at=EXCLUDED.expires_at`,
		view.ID, view.TenantID, nullIfEmpty(view.ProjectID), view.Name,
		func() string {
			if plain == "" {
				return ""
			}
			return HashKey(plain)
		}(),
		view.Prefix, view.Status,
		view.MaxRequests, view.MaxTokens, view.MaxAmountMicro, models, ips, exp,
	)
	return err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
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
SELECT id, tenant_id, COALESCE(project_id,''), key_hash, prefix, status,
  COALESCE(max_requests,0), COALESCE(max_tokens,0), COALESCE(max_amount_micro,0),
  COALESCE(allowed_models::text,'[]'), COALESCE(allowed_ips::text,'[]'), expires_at
FROM api_keys WHERE status IN ('active','disabled')`)
	if err != nil {
		// Fallback for pre-007 schemas
		rows, err = db.QueryContext(ctx, `
SELECT id, tenant_id, COALESCE(project_id,''), key_hash, prefix FROM api_keys WHERE status='active'`)
		if err != nil {
			return fmt.Errorf("load api_keys: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id, tenantID, projectID, hash, prefix string
			if err := rows.Scan(&id, &tenantID, &projectID, &hash, &prefix); err != nil {
				return err
			}
			s.RegisterHash(id, tenantID, projectID, hash, prefix)
		}
		return rows.Err()
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id, tenantID, projectID, hash, prefix, status string
			maxReq, maxTok, maxAmt                        int64
			modelsJSON, ipsJSON                           string
			exp                                           sql.NullTime
		)
		if err := rows.Scan(&id, &tenantID, &projectID, &hash, &prefix, &status,
			&maxReq, &maxTok, &maxAmt, &modelsJSON, &ipsJSON, &exp); err != nil {
			return err
		}
		p := entity.Principal{KeyID: id, TenantID: tenantID, ProjectID: projectID, Prefix: prefix}
		_ = json.Unmarshal([]byte(modelsJSON), &p.AllowedModels)
		_ = json.Unmarshal([]byte(ipsJSON), &p.AllowedIPs)
		if exp.Valid {
			p.ExpiresAt = exp.Time.UTC()
		}
		s.mu.Lock()
		s.byID[id] = hash
		s.status[id] = status
		if status == "active" {
			s.byHash[hash] = p
		}
		s.mu.Unlock()
		_ = maxReq
		_ = maxTok
		_ = maxAmt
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
	s.SweepGrace(time.Now().UTC())
	s.mu.RLock()
	defer s.mu.RUnlock()
	h := HashKey(plain)
	p, ok := s.byHash[h]
	if !ok {
		return entity.Principal{}, errs.ErrInvalidAPIKey
	}
	if st := s.status[p.KeyID]; st != "" && st != "active" {
		return entity.Principal{}, errs.ErrInvalidAPIKey
	}
	// Previous hash past grace should already be swept; double-check.
	if ph := s.prevHash[p.KeyID]; ph != "" && ph == h {
		if until, ok := s.graceUntil[p.KeyID]; ok && time.Now().UTC().After(until) {
			return entity.Principal{}, errs.ErrInvalidAPIKey
		}
	}
	if !p.ExpiresAt.IsZero() && time.Now().After(p.ExpiresAt) {
		return entity.Principal{}, errs.ErrInvalidAPIKey
	}
	return p, nil
}

// AllowModel returns false when the key has an allow-list that excludes model.
func AllowModel(p entity.Principal, model string) bool {
	if len(p.AllowedModels) == 0 {
		return true
	}
	for _, m := range p.AllowedModels {
		if m == model {
			return true
		}
	}
	return false
}

// AllowIP returns false when the key has an IP allow-list that excludes ip.
func AllowIP(p entity.Principal, ip string) bool {
	if len(p.AllowedIPs) == 0 {
		return true
	}
	ip = strings.TrimSpace(ip)
	for _, a := range p.AllowedIPs {
		if a == ip || a == "*" {
			return true
		}
	}
	return false
}
