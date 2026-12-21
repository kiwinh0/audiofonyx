-- 0002_library: catalogue tables plus the full-text index used by search.

CREATE TABLE artists (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    name_key   TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL
) STRICT;

CREATE TABLE albums (
    id         TEXT PRIMARY KEY,
    title      TEXT NOT NULL,
    title_key  TEXT NOT NULL,
    artist_id  TEXT NOT NULL REFERENCES artists(id),
    year       TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    UNIQUE (artist_id, title_key)
) STRICT;

CREATE TABLE tracks (
    id           TEXT PRIMARY KEY,
    file_path    TEXT NOT NULL UNIQUE,
    file_size    INTEGER NOT NULL,
    file_mtime   INTEGER NOT NULL,
    title        TEXT NOT NULL,
    artist_id    TEXT NOT NULL REFERENCES artists(id),
    album_id     TEXT NOT NULL REFERENCES albums(id),
    track_number INTEGER NOT NULL DEFAULT 0,
    disc_number  INTEGER NOT NULL DEFAULT 0,
    year         TEXT NOT NULL DEFAULT '',
    duration_ms  INTEGER NOT NULL DEFAULT 0,
    codec        TEXT NOT NULL DEFAULT '',
    bitrate      INTEGER NOT NULL DEFAULT 0,
    sample_rate  INTEGER NOT NULL DEFAULT 0,
    channels     INTEGER NOT NULL DEFAULT 0,
    has_cover    INTEGER NOT NULL DEFAULT 0,
    added_at     TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    missing_at   TEXT
) STRICT;

CREATE INDEX tracks_album_idx ON tracks (album_id);
CREATE INDEX tracks_artist_idx ON tracks (artist_id);
CREATE INDEX tracks_missing_idx ON tracks (missing_at);

CREATE VIRTUAL TABLE tracks_fts USING fts5(
    track_id UNINDEXED,
    title,
    artist,
    album,
    tokenize = 'unicode61 remove_diacritics 2'
);
