-- The artist a record belongs to, which in a compilation or a duet is not the
-- one of the song. Without it each guest got an album of their own.
ALTER TABLE wanted_tracks ADD COLUMN album_artist TEXT NOT NULL DEFAULT '';
ALTER TABLE music_requests ADD COLUMN album_artist TEXT NOT NULL DEFAULT '';
