package wallet

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Code struct {
	Code         string `json:"code"`
	AmountMicro  int64  `json:"amount_micro"`
	Currency     string `json:"currency"`
	Note         string `json:"note"`
	Status       string `json:"status"` // unused | redeemed
	RedeemedBy   string `json:"redeemed_by,omitempty"`
	RedeemedAt   string `json:"redeemed_at,omitempty"`
	CreatedAt    string `json:"created_at"`
}

type LedgerEntry struct {
	TenantID     string `json:"tenant_id"`
	UserID       string `json:"user_id,omitempty"`
	Kind         string `json:"kind"`
	DeltaMicro   int64  `json:"delta_micro"`
	BalanceAfter int64  `json:"balance_after"`
	Ref          string `json:"ref"`
	CreatedAt    string `json:"created_at"`
}

type Store struct {
	mu      sync.Mutex
	codes   map[string]*Code
	ledger  []LedgerEntry
	db      *sql.DB
}

func New() *Store {
	return &Store{codes: make(map[string]*Code)}
}

func (s *Store) AttachDB(db *sql.DB) error {
	if db == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.db = db
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	rows, err := db.QueryContext(ctx, `
SELECT code, amount_micro, currency, note, status, COALESCE(redeemed_by,''), redeemed_at, created_at
FROM redeem_codes`)
	if err != nil {
		return err
	}
	defer rows.Close()
	s.codes = make(map[string]*Code)
	for rows.Next() {
		var (
			c       Code
			redeemed sql.NullTime
			created time.Time
		)
		if err := rows.Scan(&c.Code, &c.AmountMicro, &c.Currency, &c.Note, &c.Status, &c.RedeemedBy, &redeemed, &created); err != nil {
			return err
		}
		c.CreatedAt = created.UTC().Format(time.RFC3339)
		if redeemed.Valid {
			c.RedeemedAt = redeemed.Time.UTC().Format(time.RFC3339)
		}
		s.codes[c.Code] = &c
	}
	return rows.Err()
}

func (s *Store) Create(amountMicro int64, currency, note string, count int) ([]Code, error) {
	if amountMicro <= 0 {
		return nil, fmt.Errorf("invalid_amount")
	}
	if count <= 0 {
		count = 1
	}
	if count > 50 {
		count = 50
	}
	if currency == "" {
		currency = "USD"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Code, 0, count)
	now := time.Now().UTC().Format(time.RFC3339)
	for i := 0; i < count; i++ {
		code, err := randomCode()
		if err != nil {
			return nil, err
		}
		c := &Code{
			Code: code, AmountMicro: amountMicro, Currency: currency,
			Note: note, Status: "unused", CreatedAt: now,
		}
		s.codes[code] = c
		if err := s.persistCode(c); err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, nil
}

func (s *Store) List() []Code {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Code, 0, len(s.codes))
	for _, c := range s.codes {
		out = append(out, *c)
	}
	return out
}

// Redeem marks code used and returns amount. Caller credits the user.
func (s *Store) Redeem(code, username string) (Code, error) {
	code = strings.TrimSpace(strings.ToUpper(code))
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.codes[code]
	if !ok || c.Status != "unused" {
		return Code{}, fmt.Errorf("invalid_code")
	}
	c.Status = "redeemed"
	c.RedeemedBy = username
	c.RedeemedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.persistCode(c); err != nil {
		return Code{}, err
	}
	return *c, nil
}

func (s *Store) AppendLedger(e LedgerEntry) {
	if e.CreatedAt == "" {
		e.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ledger = append(s.ledger, e)
	if s.db != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = s.db.ExecContext(ctx, `
INSERT INTO wallet_ledger (tenant_id, user_id, kind, delta_micro, balance_after, ref, created_at)
VALUES ($1,$2,$3,$4,$5,$6,$7::timestamptz)`,
			e.TenantID, e.UserID, e.Kind, e.DeltaMicro, e.BalanceAfter, e.Ref, e.CreatedAt)
	}
}

func (s *Store) ListLedger(limit int) []LedgerEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	if limit <= 0 || limit > len(s.ledger) {
		limit = len(s.ledger)
	}
	start := len(s.ledger) - limit
	if start < 0 {
		start = 0
	}
	out := make([]LedgerEntry, limit)
	copy(out, s.ledger[start:])
	return out
}

func (s *Store) persistCode(c *Code) error {
	if s.db == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var redeemedAt any
	if c.RedeemedAt != "" {
		redeemedAt = c.RedeemedAt
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO redeem_codes (code, amount_micro, currency, note, status, redeemed_by, redeemed_at, created_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8::timestamptz)
ON CONFLICT (code) DO UPDATE SET
  status = EXCLUDED.status,
  redeemed_by = EXCLUDED.redeemed_by,
  redeemed_at = EXCLUDED.redeemed_at`,
		c.Code, c.AmountMicro, c.Currency, c.Note, c.Status, nullEmpty(c.RedeemedBy), redeemedAt, c.CreatedAt,
	)
	return err
}

func nullEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func randomCode() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "RC" + strings.ToUpper(hex.EncodeToString(b[:])), nil
}
