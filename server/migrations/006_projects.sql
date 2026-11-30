-- F-04 / X-03: projects + key binding

CREATE TABLE IF NOT EXISTS projects (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL REFERENCES tenants(id),
  name TEXT NOT NULL,
  max_requests BIGINT NOT NULL DEFAULT 0,
  max_tokens BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_projects_tenant ON projects (tenant_id);

ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS project_id TEXT REFERENCES projects(id);

ALTER TABLE usage_records ADD COLUMN IF NOT EXISTS project_id TEXT;
ALTER TABLE usage_records ADD COLUMN IF NOT EXISTS usage_source TEXT NOT NULL DEFAULT '';
