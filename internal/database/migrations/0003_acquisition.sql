-- 0003_acquisition: wanted tracks, candidates, audit events and provenance.

CREATE TABLE wanted_tracks (
    id              TEXT PRIMARY KEY,
    source_url      TEXT NOT NULL DEFAULT '',
    title           TEXT NOT NULL,
    artist          TEXT NOT NULL DEFAULT '',
    album           TEXT NOT NULL DEFAULT '',
    duration_ms     INTEGER NOT NULL DEFAULT 0,
    state           TEXT NOT NULL,
    progress        REAL NOT NULL DEFAULT 0,
    error           TEXT NOT NULL DEFAULT '',
    track_id        TEXT REFERENCES tracks(id),
    attempts        INTEGER NOT NULL DEFAULT 0,
    next_attempt_at INTEGER,
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL
) STRICT;

CREATE INDEX wanted_tracks_state_idx ON wanted_tracks (state, next_attempt_at, created_at);

CREATE TABLE acquisition_candidates (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    wanted_id   TEXT NOT NULL REFERENCES wanted_tracks(id) ON DELETE CASCADE,
    provider    TEXT NOT NULL,
    provider_id TEXT NOT NULL DEFAULT '',
    url         TEXT NOT NULL,
    title       TEXT NOT NULL,
    artist      TEXT NOT NULL DEFAULT '',
    album       TEXT NOT NULL DEFAULT '',
    uploader    TEXT NOT NULL DEFAULT '',
    duration_ms INTEGER NOT NULL DEFAULT 0,
    score       REAL NOT NULL DEFAULT 0,
    accepted    INTEGER NOT NULL DEFAULT 0,
    reasons     TEXT NOT NULL DEFAULT '[]',
    created_at  TEXT NOT NULL
) STRICT;

CREATE INDEX acquisition_candidates_wanted_idx ON acquisition_candidates (wanted_id);

CREATE TABLE acquisition_events (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    wanted_id  TEXT NOT NULL REFERENCES wanted_tracks(id) ON DELETE CASCADE,
    state      TEXT NOT NULL,
    message    TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
) STRICT;

CREATE INDEX acquisition_events_wanted_idx ON acquisition_events (wanted_id);

CREATE TABLE track_sources (
    track_id    TEXT NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    provider    TEXT NOT NULL,
    provider_id TEXT NOT NULL,
    url         TEXT NOT NULL,
    acquired_at TEXT NOT NULL,
    PRIMARY KEY (track_id, provider, provider_id)
) STRICT;
