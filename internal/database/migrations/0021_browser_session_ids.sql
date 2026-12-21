-- Public references are independent of session credentials.
ALTER TABLE sessions ADD COLUMN public_id TEXT NOT NULL DEFAULT '';
UPDATE sessions SET public_id = 'ses_' || lower(hex(randomblob(16)));
CREATE UNIQUE INDEX sessions_public_id_idx ON sessions(public_id);
