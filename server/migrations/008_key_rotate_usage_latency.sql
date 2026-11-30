-- V1: key rotation grace + usage latency

ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS previous_key_hash TEXT;
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS grace_until TIMESTAMPTZ;

ALTER TABLE usage_records ADD COLUMN IF NOT EXISTS latency_ms INT NOT NULL DEFAULT 0;
