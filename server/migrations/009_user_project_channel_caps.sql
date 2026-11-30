-- F-04 project-scoped sub-accounts
ALTER TABLE users ADD COLUMN IF NOT EXISTS project_id TEXT NOT NULL DEFAULT '';
