-- 0016_track_lyrics: user-selected or hand-written lyrics win over the automatic match.
CREATE TABLE track_lyrics (
    track_id   TEXT PRIMARY KEY REFERENCES tracks(id) ON DELETE CASCADE,
    plain      TEXT NOT NULL DEFAULT '',
    synced     TEXT NOT NULL DEFAULT '',
    source     TEXT NOT NULL DEFAULT 'manual',
    updated_at TEXT NOT NULL
) STRICT;
