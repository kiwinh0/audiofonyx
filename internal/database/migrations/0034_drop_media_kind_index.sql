-- Nearly every track is active music, so this index selects the whole table.
-- SQLite still preferred it over the album and artist indexes.
DROP INDEX tracks_active_media_kind_idx;
