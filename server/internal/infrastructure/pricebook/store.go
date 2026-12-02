package pricebook

import (
	"context"
	"database/sql"
	"time"

	"github.com/noroadzh/ai-api-aggregation-platform/server/internal/domain/entity"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	if db == nil {
		return nil
	}
	return &Store{db: db}
}

func (s *Store) Load(ctx context.Context, bookID string) (entity.PriceBook, bool, error) {
	if s == nil || s.db == nil {
		return entity.PriceBook{}, false, nil
	}
	if bookID == "" {
		bookID = "pb_default"
	}
	var ver string
	err := s.db.QueryRowContext(ctx, `SELECT version FROM price_book_meta WHERE id=$1`, bookID).Scan(&ver)
	if err == sql.ErrNoRows {
		return entity.PriceBook{}, false, nil
	}
	if err != nil {
		return entity.PriceBook{}, false, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT model_alias, COALESCE(channel_id,''), currency, prompt_micro_per_1k, completion_micro_per_1k,
       cost_prompt_micro_per_1k, cost_completion_micro_per_1k
FROM price_book_items WHERE book_id=$1 ORDER BY model_alias, channel_id`, bookID)
	if err != nil {
		return entity.PriceBook{}, false, err
	}
	defer rows.Close()
	pb := entity.PriceBook{ID: bookID, Version: ver}
	for rows.Next() {
		var it entity.PriceItem
		if err := rows.Scan(&it.ModelAlias, &it.ChannelID, &it.Currency, &it.PromptMicroPer1K, &it.CompletionMicroPer1K,
			&it.CostPromptMicroPer1K, &it.CostCompletionMicroPer1K); err != nil {
			return entity.PriceBook{}, false, err
		}
		pb.Items = append(pb.Items, it)
	}
	return pb, true, rows.Err()
}

func (s *Store) Save(ctx context.Context, pb entity.PriceBook) error {
	if s == nil || s.db == nil {
		return nil
	}
	if pb.ID == "" {
		pb.ID = "pb_default"
	}
	if pb.Version == "" {
		pb.Version = "v1"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, `
INSERT INTO price_book_meta (id, version, updated_at) VALUES ($1,$2,$3)
ON CONFLICT (id) DO UPDATE SET version=EXCLUDED.version, updated_at=EXCLUDED.updated_at`,
		pb.ID, pb.Version, time.Now().UTC())
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM price_book_items WHERE book_id=$1`, pb.ID)
	if err != nil {
		return err
	}
	for _, it := range pb.Items {
		cur := it.Currency
		if cur == "" {
			cur = "USD"
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO price_book_items (
  book_id, model_alias, channel_id, currency, prompt_micro_per_1k, completion_micro_per_1k,
  cost_prompt_micro_per_1k, cost_completion_micro_per_1k
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			pb.ID, it.ModelAlias, it.ChannelID, cur, it.PromptMicroPer1K, it.CompletionMicroPer1K,
			it.CostPromptMicroPer1K, it.CostCompletionMicroPer1K)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
