-- Store only the resized, re-encoded image; deleting a user removes their avatar.
CREATE TABLE user_avatars (
    user_id TEXT PRIMARY KEY NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    png     BLOB NOT NULL
) STRICT;
