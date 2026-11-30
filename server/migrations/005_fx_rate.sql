-- B-02b: bind fx_rate_id on usage when sell currency converted
ALTER TABLE usage_records ADD COLUMN IF NOT EXISTS fx_rate_id TEXT NOT NULL DEFAULT '';
