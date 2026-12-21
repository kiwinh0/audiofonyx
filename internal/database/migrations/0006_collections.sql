-- 0006_collections: playlists, favorites and listen history.

CREATE TABLE playlists (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
) STRICT;

CREATE TABLE playlist_entries (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    playlist_id TEXT NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
    track_id    TEXT NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    position    INTEGER NOT NULL,
    added_at    TEXT NOT NULL
) STRICT;

CREATE INDEX playlist_entries_playlist_idx ON playlist_entries (playlist_id, position, id);

CREATE TABLE starred_items (
    item_type  TEXT NOT NULL CHECK (item_type IN ('track', 'album', 'artist')),
    item_id    TEXT NOT NULL,
    starred_at TEXT NOT NULL,
    PRIMARY KEY (item_type, item_id)
) STRICT;

CREATE TABLE listen_history (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    track_id   TEXT NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
    played_at  TEXT NOT NULL,
    submission INTEGER NOT NULL DEFAULT 1
) STRICT;

CREATE INDEX listen_history_played_idx ON listen_history (played_at DESC, id DESC);
