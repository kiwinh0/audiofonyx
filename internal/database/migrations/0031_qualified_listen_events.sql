-- Keep only opaque replay receipts, even if history is cleared.
CREATE TABLE qualified_listen_events (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_id TEXT NOT NULL,
    payload_digest BLOB NOT NULL CHECK (length(payload_digest) = 32),
    PRIMARY KEY (user_id, event_id)
) STRICT;
