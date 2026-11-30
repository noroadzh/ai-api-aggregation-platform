package controlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/infrastructure/secrets"
)

// AttachPersistence enables optional PG write-through for keys metadata, invoices, channel secrets.
func (m *Memory) AttachPersistence(db *sql.DB, box *secrets.Box) error {
	m.mu.Lock()
	m.db = db
	m.box = box
	m.mu.Unlock()
	if db == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := m.loadInvoices(ctx); err != nil {
		return err
	}
	if err := m.loadKeyViews(ctx); err != nil {
		return err
	}
	if box != nil {
		if err := m.loadChannelSecrets(ctx, box); err != nil {
			return err
		}
	}
	// Seed channel secrets from in-memory plaintext if table empty and box set.
	if box != nil {
		_ = m.seedChannelSecrets(ctx, box)
	}
	return nil
}

func (m *Memory) persistInvoice(inv entity.Invoice) {
	if m.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = m.db.ExecContext(ctx, `
INSERT INTO invoices (id, tenant_id, period, currency, total_micro, status)
VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (id) DO UPDATE SET
  total_micro=EXCLUDED.total_micro, status=EXCLUDED.status, currency=EXCLUDED.currency`,
		inv.ID, inv.TenantID, inv.Period, inv.Currency, inv.AmountMicro, inv.Status,
	)
}

func (m *Memory) loadInvoices(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx, `
SELECT id, tenant_id, period, currency, total_micro, status FROM invoices ORDER BY period DESC`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var loaded []entity.Invoice
	for rows.Next() {
		var inv entity.Invoice
		if err := rows.Scan(&inv.ID, &inv.TenantID, &inv.Period, &inv.Currency, &inv.AmountMicro, &inv.Status); err != nil {
			return err
		}
		loaded = append(loaded, inv)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(loaded) > 0 {
		m.mu.Lock()
		m.invoices = loaded
		m.mu.Unlock()
	}
	return nil
}

func (m *Memory) loadKeyViews(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx, `
SELECT id, tenant_id, name, prefix, status, created_at FROM api_keys ORDER BY created_at DESC`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var loaded []entity.APIKeyView
	for rows.Next() {
		var (
			k       entity.APIKeyView
			created time.Time
		)
		if err := rows.Scan(&k.ID, &k.TenantID, &k.Name, &k.Prefix, &k.Status, &created); err != nil {
			return err
		}
		k.CreatedAt = created.UTC().Format(time.RFC3339)
		loaded = append(loaded, k)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(loaded) > 0 {
		m.mu.Lock()
		m.keys = loaded
		m.mu.Unlock()
	}
	return nil
}

func (m *Memory) persistChannelSecret(channelID, apiKey string) error {
	if m.db == nil || m.box == nil || apiKey == "" {
		return nil
	}
	sealed, err := m.box.Seal(apiKey)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = m.db.ExecContext(ctx, `
INSERT INTO channel_secrets (channel_id, ciphertext, kek_version)
VALUES ($1, $2::bytea, 'v1')
ON CONFLICT (channel_id) DO UPDATE SET ciphertext=EXCLUDED.ciphertext, kek_version=EXCLUDED.kek_version`,
		channelID, []byte(sealed),
	)
	return err
}

func (m *Memory) persistChannelMeta(id, name, provider, baseURL string, weight, priority int, enabled bool) error {
	if m.db == nil {
		return nil
	}
	status := "enabled"
	if !enabled {
		status = "disabled"
	}
	cfg, _ := json.Marshal(map[string]any{"name": name})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := m.db.ExecContext(ctx, `
INSERT INTO channels (id, name, provider, base_url, weight, priority, status, config_json)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb)
ON CONFLICT (id) DO UPDATE SET
  name=EXCLUDED.name, provider=EXCLUDED.provider, base_url=EXCLUDED.base_url,
  weight=EXCLUDED.weight, priority=EXCLUDED.priority, status=EXCLUDED.status, config_json=EXCLUDED.config_json`,
		id, name, provider, baseURL, weight, priority, status, string(cfg),
	)
	return err
}

func (m *Memory) loadChannelSecrets(ctx context.Context, box *secrets.Box) error {
	rows, err := m.db.QueryContext(ctx, `SELECT channel_id, ciphertext FROM channel_secrets`)
	if err != nil {
		return err
	}
	defer rows.Close()
	secretsMap := map[string]string{}
	for rows.Next() {
		var id string
		var ct []byte
		if err := rows.Scan(&id, &ct); err != nil {
			return err
		}
		plain, err := box.Open(string(ct))
		if err != nil {
			return fmt.Errorf("decrypt channel %s: %w", id, err)
		}
		secretsMap[id] = plain
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(secretsMap) == 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.channels {
		if plain, ok := secretsMap[m.channels[i].ID]; ok {
			m.channels[i].APIKey = plain
		}
	}
	return nil
}

func (m *Memory) seedChannelSecrets(ctx context.Context, box *secrets.Box) error {
	var n int
	if err := m.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM channel_secrets`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	m.mu.RLock()
	chs := append([]entity.Channel(nil), m.channels...)
	m.mu.RUnlock()
	for _, ch := range chs {
		if ch.APIKey == "" {
			continue
		}
		if err := m.persistChannelSecret(ch.ID, ch.APIKey); err != nil {
			return err
		}
		_ = m.persistChannelMeta(ch.ID, ch.ID, ch.Provider, ch.BaseURL, ch.Weight, ch.Priority, ch.Enabled)
	}
	return nil
}
