package metering

import (
	"context"
	"database/sql"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

type Postgres struct {
	db *sql.DB
}

func NewPostgres(db *sql.DB) *Postgres {
	return &Postgres{db: db}
}

func (m *Postgres) Emit(r entity.UsageRecord) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	curr := r.Currency
	if curr == "" {
		curr = "USD"
	}
	_, _ = m.db.ExecContext(ctx, `
INSERT INTO usage_records (
  request_id, tenant_id, key_id, model_alias, channel_id,
  prompt_tokens, completion_tokens, status, sell_micro, sell_currency, fx_rate_id, latency_ms
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
ON CONFLICT (request_id) DO UPDATE SET
  tenant_id = EXCLUDED.tenant_id,
  key_id = EXCLUDED.key_id,
  model_alias = EXCLUDED.model_alias,
  channel_id = EXCLUDED.channel_id,
  prompt_tokens = EXCLUDED.prompt_tokens,
  completion_tokens = EXCLUDED.completion_tokens,
  status = EXCLUDED.status,
  sell_micro = EXCLUDED.sell_micro,
  sell_currency = EXCLUDED.sell_currency,
  fx_rate_id = EXCLUDED.fx_rate_id,
  latency_ms = EXCLUDED.latency_ms
`, r.RequestID, r.TenantID, r.KeyID, r.ModelAlias, nullStr(r.ChannelID),
		r.PromptTokens, r.CompletionTokens, r.Status, r.SellMicro, curr, r.FxRateID, r.LatencyMs)
}

func (m *Postgres) Get(requestID string) (entity.UsageRecord, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var r entity.UsageRecord
	var ch sql.NullString
	var created time.Time
	err := m.db.QueryRowContext(ctx, `
SELECT request_id, tenant_id, key_id, model_alias, channel_id, prompt_tokens, completion_tokens, status,
       sell_micro, sell_currency, COALESCE(fx_rate_id,''), COALESCE(latency_ms,0), created_at
FROM usage_records WHERE request_id = $1
`, requestID).Scan(&r.RequestID, &r.TenantID, &r.KeyID, &r.ModelAlias, &ch, &r.PromptTokens, &r.CompletionTokens, &r.Status,
		&r.SellMicro, &r.Currency, &r.FxRateID, &r.LatencyMs, &created)
	if err != nil {
		return entity.UsageRecord{}, false
	}
	if ch.Valid {
		r.ChannelID = ch.String
	}
	r.CreatedAt = created.UTC().Format(time.RFC3339)
	r.UsageSource = "upstream"
	return r, true
}

func (m *Postgres) List(tenantID string) []entity.UsageRecord {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	q := `
SELECT request_id, tenant_id, key_id, model_alias, channel_id, prompt_tokens, completion_tokens, status,
       sell_micro, sell_currency, COALESCE(fx_rate_id,''), COALESCE(latency_ms,0), created_at
FROM usage_records`
	args := []any{}
	if tenantID != "" {
		q += ` WHERE tenant_id = $1`
		args = append(args, tenantID)
	}
	q += ` ORDER BY created_at DESC LIMIT 500`
	rows, err := m.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []entity.UsageRecord
	for rows.Next() {
		var r entity.UsageRecord
		var ch sql.NullString
		var created time.Time
		if err := rows.Scan(&r.RequestID, &r.TenantID, &r.KeyID, &r.ModelAlias, &ch, &r.PromptTokens, &r.CompletionTokens, &r.Status,
			&r.SellMicro, &r.Currency, &r.FxRateID, &r.LatencyMs, &created); err != nil {
			continue
		}
		if ch.Valid {
			r.ChannelID = ch.String
		}
		r.CreatedAt = created.UTC().Format(time.RFC3339)
		out = append(out, r)
	}
	return out
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
