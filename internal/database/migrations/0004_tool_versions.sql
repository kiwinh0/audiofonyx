-- Record exactly which media tool versions an acquisition attempt used.
ALTER TABLE wanted_tracks ADD COLUMN tool_versions TEXT NOT NULL DEFAULT '';
