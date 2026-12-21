CREATE TABLE passkey_users (
    rp_id TEXT NOT NULL,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_handle BLOB NOT NULL CHECK (length(user_handle) = 64),
    PRIMARY KEY (rp_id, user_id),
    UNIQUE (rp_id, user_handle)
) STRICT;

CREATE TABLE passkey_credentials (
    rp_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    credential_id BLOB NOT NULL,
    label TEXT NOT NULL,
    credential_json BLOB NOT NULL,
    created_unix INTEGER NOT NULL,
    last_used_unix INTEGER,
    PRIMARY KEY (rp_id, credential_id),
    FOREIGN KEY (rp_id, user_id) REFERENCES passkey_users(rp_id, user_id) ON DELETE CASCADE
) STRICT;
CREATE INDEX passkey_credentials_user_idx ON passkey_credentials(rp_id, user_id);
