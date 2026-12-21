-- Existing global starred_items have no recoverable account provenance.
-- Retain them as-is, but do not copy them into the new scoped favorites.
CREATE TABLE account_starred_items (
    owner_scope TEXT NOT NULL CHECK (owner_scope IN ('native', 'subsonic')),
    owner_id    TEXT NOT NULL CHECK (owner_id <> ''),
    item_type   TEXT NOT NULL CHECK (item_type IN ('track', 'album', 'artist')),
    item_id     TEXT NOT NULL,
    starred_at TEXT NOT NULL,
    PRIMARY KEY (owner_scope, owner_id, item_type, item_id)
) STRICT;

CREATE INDEX account_starred_items_media_idx ON account_starred_items (item_type, item_id);

CREATE TRIGGER account_starred_user_cleanup AFTER DELETE ON users BEGIN
    DELETE FROM account_starred_items WHERE owner_scope = 'native' AND owner_id = OLD.id;
END;
CREATE TRIGGER account_starred_track_cleanup AFTER DELETE ON tracks BEGIN
    DELETE FROM account_starred_items WHERE item_type = 'track' AND item_id = OLD.id;
END;
CREATE TRIGGER account_starred_album_cleanup AFTER DELETE ON albums BEGIN
    DELETE FROM account_starred_items WHERE item_type = 'album' AND item_id = OLD.id;
END;
CREATE TRIGGER account_starred_artist_cleanup AFTER DELETE ON artists BEGIN
    DELETE FROM account_starred_items WHERE item_type = 'artist' AND item_id = OLD.id;
END;
