-- What the catalogue knows about a song when it is asked for, so that the
-- downloads page can show it before the file arrives.
ALTER TABLE wanted_tracks ADD COLUMN cover_url TEXT NOT NULL DEFAULT '';
ALTER TABLE wanted_tracks ADD COLUMN year TEXT NOT NULL DEFAULT '';
ALTER TABLE music_requests ADD COLUMN cover_url TEXT NOT NULL DEFAULT '';
ALTER TABLE music_requests ADD COLUMN year TEXT NOT NULL DEFAULT '';
