-- 0015_track_metadata_lock: manual metadata edits survive rescans.
ALTER TABLE tracks ADD COLUMN metadata_locked INTEGER NOT NULL DEFAULT 0;
