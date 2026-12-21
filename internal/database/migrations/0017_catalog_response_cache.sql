CREATE TABLE catalog_response_cache (
    provider TEXT NOT NULL,
    request_key TEXT NOT NULL,
    body BLOB NOT NULL,
    stored_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL,
    PRIMARY KEY (provider, request_key)
);
CREATE INDEX catalog_response_cache_eviction ON catalog_response_cache (provider, stored_at);
