-- 0014_library_exclusions: paths removed from the catalogue without deleting the file.
CREATE TABLE library_exclusions (
    path       TEXT PRIMARY KEY,
    created_at TEXT NOT NULL
) STRICT;
