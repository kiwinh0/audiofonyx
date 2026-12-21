-- 0009_track_genre: store the genre tag and index the main browse filters.
ALTER TABLE tracks ADD COLUMN genre TEXT NOT NULL DEFAULT '';
CREATE INDEX tracks_genre_idx ON tracks (genre);
CREATE INDEX tracks_year_idx ON tracks (year);
