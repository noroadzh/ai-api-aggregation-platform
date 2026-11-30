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
	if err := m.loadProjects(ctx); err != nil {
		return err
	}
	if err := m.loadDepartments(ctx); err != nil {
		return err
	}
	if err := m.loadKeyViews(ctx); err != nil {
		return err
	}
	if err := m.loadChannelsMeta(ctx); err != nil {
		return err
	}
	if err := m.loadAliasesMeta(ctx); err != nil {
		return err
	}
	if box != nil {
		if err := m.loadChannelSecrets(ctx, box); err != nil {
			return err
		}
	}
	if err := m.seedChannelsAndAliases(ctx); err != nil {
		return err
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

func (m *Memory) persistProject(p entity.Project) {
	if m.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = m.db.ExecContext(ctx, `
INSERT INTO projects (id, tenant_id, name, max_requests, max_tokens, department_id)
VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (id) DO UPDATE SET
  name=EXCLUDED.name, max_requests=EXCLUDED.max_requests, max_tokens=EXCLUDED.max_tokens,
  department_id=EXCLUDED.department_id`,
		p.ID, p.TenantID, p.Name, p.MaxRequests, p.MaxTokens, p.DepartmentID,
	)
}

func (m *Memory) loadProjects(ctx context.Context) error {
	withDept := true
	rows, err := m.db.QueryContext(ctx, `
SELECT id, tenant_id, name, max_requests, max_tokens, created_at, COALESCE(department_id,'')
FROM projects ORDER BY created_at DESC`)
	if err != nil {
		withDept = false
		rows, err = m.db.QueryContext(ctx, `
SELECT id, tenant_id, name, max_requests, max_tokens, created_at FROM projects ORDER BY created_at DESC`)
		if err != nil {
			// Column/table may be missing before migration 006 — ignore.
			return nil
		}
	}
	defer rows.Close()
	var loaded []entity.Project
	for rows.Next() {
		var (
			p       entity.Project
			created time.Time
		)
		if withDept {
			if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.MaxRequests, &p.MaxTokens, &created, &p.DepartmentID); err != nil {
				return err
			}
		} else if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.MaxRequests, &p.MaxTokens, &created); err != nil {
			return err
		}
		p.CreatedAt = created.UTC().Format(time.RFC3339)
		loaded = append(loaded, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(loaded) > 0 {
		m.mu.Lock()
		m.projects = loaded
		m.mu.Unlock()
		if m.onBudget != nil {
			for _, p := range loaded {
				if p.MaxRequests > 0 || p.MaxTokens > 0 {
					m.onBudget("project:"+p.ID, p.MaxRequests, p.MaxTokens, 0)
				}
			}
		}
	}
	return nil
}

func (m *Memory) persistDepartment(d entity.Department) {
	if m.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = m.db.ExecContext(ctx, `
INSERT INTO departments (id, tenant_id, name, max_requests, max_tokens) VALUES ($1,$2,$3,$4,$5)
ON CONFLICT (id) DO UPDATE SET
  name=EXCLUDED.name, max_requests=EXCLUDED.max_requests, max_tokens=EXCLUDED.max_tokens`,
		d.ID, d.TenantID, d.Name, d.MaxRequests, d.MaxTokens,
	)
}

func (m *Memory) deleteDepartment(id string) {
	if m.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = m.db.ExecContext(ctx, `DELETE FROM departments WHERE id=$1`, id)
}

func (m *Memory) loadDepartments(ctx context.Context) error {
	withQuota := true
	rows, err := m.db.QueryContext(ctx, `
SELECT id, tenant_id, name, created_at, COALESCE(max_requests,0), COALESCE(max_tokens,0)
FROM departments ORDER BY created_at DESC`)
	if err != nil {
		withQuota = false
		rows, err = m.db.QueryContext(ctx, `
SELECT id, tenant_id, name, created_at FROM departments ORDER BY created_at DESC`)
		if err != nil {
			return nil
		}
	}
	defer rows.Close()
	var loaded []entity.Department
	for rows.Next() {
		var (
			d       entity.Department
			created time.Time
		)
		if withQuota {
			if err := rows.Scan(&d.ID, &d.TenantID, &d.Name, &created, &d.MaxRequests, &d.MaxTokens); err != nil {
				return err
			}
		} else if err := rows.Scan(&d.ID, &d.TenantID, &d.Name, &created); err != nil {
			return err
		}
		d.CreatedAt = created.UTC().Format(time.RFC3339)
		loaded = append(loaded, d)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(loaded) > 0 {
		m.mu.Lock()
		m.departments = loaded
		m.mu.Unlock()
		if m.onBudget != nil {
			for _, d := range loaded {
				if d.MaxRequests > 0 || d.MaxTokens > 0 {
					m.onBudget("department:"+d.ID, d.MaxRequests, d.MaxTokens, 0)
				}
			}
		}
	}
	return nil
}

func (m *Memory) loadKeyViews(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx, `
SELECT id, tenant_id, COALESCE(project_id,''), name, prefix, status, created_at,
  COALESCE(max_requests,0), COALESCE(max_tokens,0), COALESCE(max_amount_micro,0),
  COALESCE(allowed_models::text,'[]'), COALESCE(allowed_ips::text,'[]'), expires_at
FROM api_keys ORDER BY created_at DESC`)
	if err != nil {
		rows, err = m.db.QueryContext(ctx, `
SELECT id, tenant_id, COALESCE(project_id,''), name, prefix, status, created_at FROM api_keys ORDER BY created_at DESC`)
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
			if err := rows.Scan(&k.ID, &k.TenantID, &k.ProjectID, &k.Name, &k.Prefix, &k.Status, &created); err != nil {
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
	defer rows.Close()
	var loaded []entity.APIKeyView
	for rows.Next() {
		var (
			k                 entity.APIKeyView
			created           time.Time
			modelsJSON, ipsJSON string
			exp               sql.NullTime
		)
		if err := rows.Scan(&k.ID, &k.TenantID, &k.ProjectID, &k.Name, &k.Prefix, &k.Status, &created,
			&k.MaxRequests, &k.MaxTokens, &k.MaxAmountMicro, &modelsJSON, &ipsJSON, &exp); err != nil {
			return err
		}
		k.CreatedAt = created.UTC().Format(time.RFC3339)
		_ = json.Unmarshal([]byte(modelsJSON), &k.AllowedModels)
		_ = json.Unmarshal([]byte(ipsJSON), &k.AllowedIPs)
		if exp.Valid {
			k.ExpiresAt = exp.Time.UTC().Format(time.RFC3339)
		}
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

func (m *Memory) persistChannelMeta(ch entity.Channel) error {
	if m.db == nil {
		return nil
	}
	name := m.names[ch.ID]
	if name == "" {
		name = ch.ID
	}
	status := "enabled"
	if !ch.Enabled {
		status = "disabled"
	}
	cfg, _ := json.Marshal(map[string]any{
		"name": name, "group": ch.Group, "capabilities": ch.Capabilities,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := m.db.ExecContext(ctx, `
INSERT INTO channels (id, name, provider, base_url, weight, priority, status, config_json)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb)
ON CONFLICT (id) DO UPDATE SET
  name=EXCLUDED.name, provider=EXCLUDED.provider, base_url=EXCLUDED.base_url,
  weight=EXCLUDED.weight, priority=EXCLUDED.priority, status=EXCLUDED.status, config_json=EXCLUDED.config_json`,
		ch.ID, name, ch.Provider, ch.BaseURL, ch.Weight, ch.Priority, status, string(cfg),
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

func (m *Memory) loadChannelsMeta(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx, `
SELECT id, name, provider, base_url, weight, priority, status, config_json FROM channels`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var (
		chs   []entity.Channel
		names = map[string]string{}
	)
	for rows.Next() {
		var (
			ch     entity.Channel
			name   string
			status string
			cfgRaw []byte
		)
		if err := rows.Scan(&ch.ID, &name, &ch.Provider, &ch.BaseURL, &ch.Weight, &ch.Priority, &status, &cfgRaw); err != nil {
			return err
		}
		ch.Enabled = status != "disabled"
		if len(cfgRaw) > 0 {
			var cfg struct {
				Group        string   `json:"group"`
				Capabilities []string `json:"capabilities"`
			}
			_ = json.Unmarshal(cfgRaw, &cfg)
			ch.Group = cfg.Group
			ch.Capabilities = cfg.Capabilities
		}
		names[ch.ID] = name
		chs = append(chs, ch)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(chs) == 0 {
		return nil
	}
	m.mu.Lock()
	// Keep API keys from prior memory until secrets load overlays them.
	keyByID := map[string]string{}
	for _, c := range m.channels {
		keyByID[c.ID] = c.APIKey
	}
	for i := range chs {
		if k, ok := keyByID[chs[i].ID]; ok {
			chs[i].APIKey = k
		}
	}
	m.channels = chs
	m.names = names
	m.mu.Unlock()
	return nil
}

func (m *Memory) loadAliasesMeta(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx, `
SELECT alias, channel_ids, description FROM model_aliases`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var (
		aliases []entity.ModelAlias
		meta    = map[string]string{}
	)
	for rows.Next() {
		var (
			alias, desc string
			raw         []byte
		)
		if err := rows.Scan(&alias, &raw, &desc); err != nil {
			return err
		}
		var ids []string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &ids)
		}
		aliases = append(aliases, entity.ModelAlias{Alias: alias, Channels: ids})
		meta[alias] = desc
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(aliases) == 0 {
		return nil
	}
	m.mu.Lock()
	m.aliases = aliases
	m.aliasMeta = meta
	m.mu.Unlock()
	return nil
}

func (m *Memory) persistAlias(in AliasInput) error {
	if m.db == nil {
		return nil
	}
	raw, _ := json.Marshal(in.ChannelIDs)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = m.db.ExecContext(ctx, `INSERT INTO tenants (id, name) VALUES ('platform', 'platform') ON CONFLICT (id) DO NOTHING`)
	id := "ma_" + in.Alias
	_, err := m.db.ExecContext(ctx, `
INSERT INTO model_aliases (id, tenant_id, alias, channel_ids, description)
VALUES ($1, 'platform', $2, $3::jsonb, $4)
ON CONFLICT (tenant_id, alias) DO UPDATE SET
  channel_ids = EXCLUDED.channel_ids,
  description = EXCLUDED.description`,
		id, in.Alias, string(raw), in.Description,
	)
	return err
}

func (m *Memory) deleteChannelDB(id string) {
	if m.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = m.db.ExecContext(ctx, `DELETE FROM channels WHERE id=$1`, id)
}

func (m *Memory) deleteAliasDB(alias string) {
	if m.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = m.db.ExecContext(ctx, `DELETE FROM model_aliases WHERE alias=$1 AND tenant_id='platform'`, alias)
}

func (m *Memory) seedChannelsAndAliases(ctx context.Context) error {
	var n int
	if err := m.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM channels`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		m.mu.RLock()
		chs := append([]entity.Channel(nil), m.channels...)
		names := map[string]string{}
		for k, v := range m.names {
			names[k] = v
		}
		m.mu.RUnlock()
		for _, ch := range chs {
			if err := m.persistChannelMeta(ch); err != nil {
				return err
			}
		}
	}
	if err := m.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM model_aliases`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		m.mu.RLock()
		aliases := append([]entity.ModelAlias(nil), m.aliases...)
		meta := map[string]string{}
		for k, v := range m.aliasMeta {
			meta[k] = v
		}
		m.mu.RUnlock()
		for _, a := range aliases {
			if err := m.persistAlias(AliasInput{Alias: a.Alias, ChannelIDs: a.Channels, Description: meta[a.Alias]}); err != nil {
				return err
			}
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
		_ = m.persistChannelMeta(ch)
	}
	return nil
}
