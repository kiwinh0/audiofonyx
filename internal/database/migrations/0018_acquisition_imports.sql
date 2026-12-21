CREATE TABLE acquisition_imports (
    wanted_id TEXT PRIMARY KEY REFERENCES wanted_tracks(id) ON DELETE CASCADE,
    destination TEXT NOT NULL,
    staged_name TEXT NOT NULL,
    digest TEXT NOT NULL,
    provider TEXT NOT NULL,
    provider_id TEXT NOT NULL,
    source_url TEXT NOT NULL
) STRICT;
