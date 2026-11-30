-- Price book persistence + departments (F-04 deepen)

CREATE TABLE IF NOT EXISTS price_book_meta (
  id TEXT PRIMARY KEY,
  version TEXT NOT NULL DEFAULT 'v1',
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS price_book_items (
  book_id TEXT NOT NULL REFERENCES price_book_meta(id) ON DELETE CASCADE,
  model_alias TEXT NOT NULL,
  currency TEXT NOT NULL DEFAULT 'USD',
  prompt_micro_per_1k BIGINT NOT NULL DEFAULT 0,
  completion_micro_per_1k BIGINT NOT NULL DEFAULT 0,
  cost_prompt_micro_per_1k BIGINT NOT NULL DEFAULT 0,
  cost_completion_micro_per_1k BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (book_id, model_alias)
);

CREATE TABLE IF NOT EXISTS departments (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL,
  name TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_departments_tenant ON departments(tenant_id);

ALTER TABLE users ADD COLUMN IF NOT EXISTS department_id TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN IF NOT EXISTS department_id TEXT NOT NULL DEFAULT '';
