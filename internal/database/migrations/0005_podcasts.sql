-- 0005_podcasts: RSS subscriptions and downloaded episodes.

CREATE TABLE podcasts (
    id              TEXT PRIMARY KEY,
    feed_url        TEXT NOT NULL UNIQUE,
    title           TEXT NOT NULL,
    author          TEXT NOT NULL DEFAULT '',
    description     TEXT NOT NULL DEFAULT '',
    site_url        TEXT NOT NULL DEFAULT '',
    image_url       TEXT NOT NULL DEFAULT '',
    last_checked_at TEXT,
    last_error      TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL
) STRICT;

CREATE TABLE podcast_episodes (
    id            TEXT PRIMARY KEY,
    podcast_id    TEXT NOT NULL REFERENCES podcasts(id) ON DELETE CASCADE,
    guid          TEXT NOT NULL,
    title         TEXT NOT NULL,
    description   TEXT NOT NULL DEFAULT '',
    enclosure_url TEXT NOT NULL,
    mime_type     TEXT NOT NULL DEFAULT '',
    duration_ms   INTEGER NOT NULL DEFAULT 0,
    published_at  TEXT,
    state         TEXT NOT NULL DEFAULT 'new',
    progress      REAL NOT NULL DEFAULT 0,
    error         TEXT NOT NULL DEFAULT '',
    attempts      INTEGER NOT NULL DEFAULT 0,
    track_id      TEXT REFERENCES tracks(id) ON DELETE SET NULL,
    file_path     TEXT NOT NULL DEFAULT '',
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL,
    UNIQUE (podcast_id, guid)
) STRICT;

CREATE INDEX podcast_episodes_podcast_idx ON podcast_episodes (podcast_id, published_at DESC);
CREATE INDEX podcast_episodes_state_idx ON podcast_episodes (state, updated_at);
