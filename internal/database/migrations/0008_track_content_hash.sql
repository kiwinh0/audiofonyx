-- 0008_track_content_hash: identify a track by content so a moved file keeps
-- its ID and library references.
ALTER TABLE tracks ADD COLUMN content_hash TEXT NOT NULL DEFAULT '';
CREATE INDEX tracks_content_hash_idx ON tracks (content_hash);
