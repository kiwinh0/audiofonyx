-- 0010_podcast_auto_download: opt-in automatic queueing of new episodes.
ALTER TABLE podcasts ADD COLUMN auto_download INTEGER NOT NULL DEFAULT 0;
