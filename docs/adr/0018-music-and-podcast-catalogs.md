# 0018 — Separate music discovery from playable podcast tracks

- **Status:** Accepted
- **Date:** 2026-12-22

RSS episodes remain direct, playable tracks with stable IDs, as in ADR 0009.
They do not belong in the music artist, album, search, discovery, facet or
random-song projections. Preserve existing file associations, favorites,
playlist entries and listening history. Existing mixed collections remain
playable; upgrading does not retag, rewrite or relocate any files.

Migration 0027 backfills media kind from established RSS episode links and
podcast provenance, then the deepest configured folder when the file is
unlinked. Scans keep provenance-backed classifications on moves; an unlinked
file is classified by its current folder. A playlist or history response uses
the same track identity and metadata as direct access.

Native track JSON exposes `media_kind` (`music` or `podcast`), with optional
`podcast_id`, `episode_id`, and `podcast_title` for known RSS associations.
Podcast subscriptions and ready-episode playback still use the dedicated RSS
API; the episode track ID identifies the same authenticated stream.

Artist and search paging is opt-in via `limit` / `offset` and returns
`paginated: true` alongside the existing response fields. Search applies
the offset separately to each ordered result group. Legacy artist callers
without pagination parameters continue receiving the complete directory.
