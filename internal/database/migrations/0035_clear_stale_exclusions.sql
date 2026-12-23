-- Removing a track deletes its row, so a track at an excluded path was added
-- there again later and must not be skipped by scans.
DELETE FROM library_exclusions WHERE path IN (SELECT file_path FROM tracks);
