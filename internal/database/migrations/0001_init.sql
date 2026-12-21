-- 0001_init: bootstrap the settings key/value store.
-- Keys are namespaced (for example "server.name"); values hold serialized
-- configuration. Feature tables are added by later migrations.
CREATE TABLE settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL
) STRICT;
