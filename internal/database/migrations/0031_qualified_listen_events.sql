-- Keep replay receipts even if history is cleared or the track is removed.
CREATE TABLE qualified_listen_events (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_id TEXT NOT NULL,
    track_id TEXT NOT NULL,
    played_ms INTEGER NOT NULL,
    occurred_at TEXT NOT NULL,
    PRIMARY KEY (user_id, event_id)
);
