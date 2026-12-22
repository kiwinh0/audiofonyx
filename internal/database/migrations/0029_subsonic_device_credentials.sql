CREATE TABLE subsonic_device_credentials (
    id                 TEXT PRIMARY KEY NOT NULL,
    user_id            TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    username           TEXT NOT NULL UNIQUE,
    label              TEXT NOT NULL,
    encrypted_password TEXT NOT NULL,
    created_at         TEXT NOT NULL
) STRICT;

CREATE INDEX subsonic_device_user_idx ON subsonic_device_credentials(user_id);
