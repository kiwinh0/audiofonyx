CREATE TABLE user_playback (
    user_id        TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id      TEXT NOT NULL,
    track_ids      TEXT NOT NULL,
    current_id     TEXT NOT NULL,
    now_playing_id TEXT NOT NULL,
    position_ms    INTEGER NOT NULL CHECK (position_ms >= 0),
    revision       INTEGER NOT NULL CHECK (revision > 0),
    updated_at     TEXT NOT NULL,
    PRIMARY KEY (user_id, device_id)
) STRICT;

CREATE TABLE user_podcast_progress (
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    episode_id  TEXT NOT NULL REFERENCES podcast_episodes(id) ON DELETE CASCADE,
    position_ms INTEGER NOT NULL CHECK (position_ms >= 0),
    completed   INTEGER NOT NULL CHECK (completed IN (0, 1)),
    revision    INTEGER NOT NULL CHECK (revision > 0),
    updated_at  TEXT NOT NULL,
    PRIMARY KEY (user_id, episode_id)
) STRICT;
