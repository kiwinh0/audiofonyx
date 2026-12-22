ALTER TABLE tracks ADD COLUMN media_kind TEXT NOT NULL DEFAULT 'music'
    CHECK (media_kind IN ('music', 'podcast'));

-- Do not infer identity from tags or a folder basename. A downloaded episode
-- or recorded podcast source is canonical; otherwise use the deepest root.
WITH roots AS (
    SELECT rtrim(json_extract(item.value, '$.path'), '/') AS path,
           json_extract(item.value, '$.kind') AS kind
    FROM settings, json_each(CASE WHEN json_valid(settings.value) THEN settings.value ELSE '[]' END) AS item
    WHERE settings.key = 'library.directories' AND item.type = 'object'
)
UPDATE tracks SET media_kind = 'podcast'
WHERE EXISTS (SELECT 1 FROM podcast_episodes e WHERE e.track_id = tracks.id)
   OR EXISTS (SELECT 1 FROM track_sources s WHERE s.track_id = tracks.id AND s.provider = 'podcast')
   OR (
      SELECT roots.kind FROM roots
      WHERE substr(tracks.file_path, 1, length(roots.path) + 1) = roots.path || '/'
      ORDER BY length(roots.path) DESC LIMIT 1
   ) = 'podcasts';

CREATE INDEX podcast_episodes_track_idx ON podcast_episodes(track_id, id)
    WHERE track_id IS NOT NULL;
CREATE INDEX tracks_active_media_kind_idx ON tracks(media_kind) WHERE missing_at IS NULL;

CREATE VIEW music_tracks AS
SELECT * FROM tracks WHERE missing_at IS NULL AND media_kind = 'music';

CREATE TRIGGER mark_episode_track_on_insert AFTER INSERT ON podcast_episodes
WHEN NEW.track_id IS NOT NULL
BEGIN
    UPDATE tracks SET media_kind = 'podcast' WHERE id = NEW.track_id;
END;

CREATE TRIGGER mark_episode_track_on_link AFTER UPDATE OF track_id ON podcast_episodes
WHEN NEW.track_id IS NOT NULL
BEGIN
    UPDATE tracks SET media_kind = 'podcast' WHERE id = NEW.track_id;
END;

CREATE TRIGGER mark_podcast_source_track AFTER INSERT ON track_sources
WHEN NEW.provider = 'podcast'
BEGIN
    UPDATE tracks SET media_kind = 'podcast' WHERE id = NEW.track_id;
END;
