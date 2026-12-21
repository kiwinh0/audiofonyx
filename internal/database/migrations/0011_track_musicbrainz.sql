ALTER TABLE wanted_tracks ADD COLUMN musicbrainz_recording_id TEXT NOT NULL DEFAULT '';
ALTER TABLE wanted_tracks ADD COLUMN musicbrainz_release_id TEXT NOT NULL DEFAULT '';
ALTER TABLE wanted_tracks ADD COLUMN musicbrainz_release_group_id TEXT NOT NULL DEFAULT '';
ALTER TABLE wanted_tracks ADD COLUMN musicbrainz_artist_id TEXT NOT NULL DEFAULT '';
