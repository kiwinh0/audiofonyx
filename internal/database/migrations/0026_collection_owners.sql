-- Legacy rows have no verified owner. Keep their data and entry IDs unchanged.
ALTER TABLE playlists ADD COLUMN owner_scope TEXT CHECK(owner_scope IN ('native', 'subsonic'));
ALTER TABLE playlists ADD COLUMN owner_id TEXT;
ALTER TABLE listen_history ADD COLUMN owner_scope TEXT CHECK(owner_scope IN ('native', 'subsonic'));
ALTER TABLE listen_history ADD COLUMN owner_id TEXT;

CREATE INDEX playlist_owner_idx ON playlists (owner_scope, owner_id);
CREATE INDEX listen_history_owner_idx ON listen_history (owner_scope, owner_id, played_at DESC, id DESC);

CREATE TRIGGER personal_collection_user_cleanup AFTER DELETE ON users BEGIN
    DELETE FROM playlists WHERE owner_scope = 'native' AND owner_id = OLD.id;
    DELETE FROM listen_history WHERE owner_scope = 'native' AND owner_id = OLD.id;
END;
