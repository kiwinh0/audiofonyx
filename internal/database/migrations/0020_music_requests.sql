CREATE TABLE music_requests (
    id TEXT PRIMARY KEY NOT NULL,
    requester_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    artist TEXT NOT NULL,
    album TEXT NOT NULL,
    source_url TEXT NOT NULL,
    duration_ms INTEGER NOT NULL,
    musicbrainz_recording_id TEXT NOT NULL,
    musicbrainz_release_id TEXT NOT NULL,
    musicbrainz_release_group_id TEXT NOT NULL,
    musicbrainz_artist_id TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
    wanted_id TEXT,
    created_at TEXT NOT NULL,
    reviewed_at TEXT
) STRICT;
CREATE INDEX music_requests_owner_idx ON music_requests(requester_id,created_at,id);
CREATE INDEX music_requests_review_idx ON music_requests(status,created_at,id);
