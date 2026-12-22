ALTER TABLE api_tokens ADD COLUMN scope TEXT NOT NULL DEFAULT 'legacy' CHECK (scope IN ('legacy','media'));
ALTER TABLE api_tokens ADD COLUMN expires_at TEXT;
