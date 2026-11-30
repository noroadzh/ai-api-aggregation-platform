-- Department quotas (F-04 deepen)

ALTER TABLE departments ADD COLUMN IF NOT EXISTS max_requests BIGINT NOT NULL DEFAULT 0;
ALTER TABLE departments ADD COLUMN IF NOT EXISTS max_tokens BIGINT NOT NULL DEFAULT 0;
