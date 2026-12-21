# 0006 — Library as the source of truth

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

A convenience music client can stream from a provider forever. That makes the provider the de facto owner of the experience: when the endpoint, the account or the catalogue changes, the user's "library" changes too. Audiofonyx is self-hosted by people who want ownership.

## Decision

- Tracks are played from files on disk. Providers are used for **acquisition only** and never become the playback source.
- The database indexes library files; it does not own them. User files are never moved, renamed or overwritten silently; future imports stage and commit atomically, record provenance, and offer undo/trash.
- Local tracks have stable internal IDs. External identities (MusicBrainz recording ID, ISRC, provider IDs, optional acoustic fingerprint) live in separate source rows with provenance and confidence. Never key user data by file path.
- **Metadata and audio are resolved separately**: metadata may come from an existing tag, MusicBrainz, Discogs or a link provider; audio comes from a provider chain. Recording both facts makes matching explainable and upgrades possible.
- A downloaded file is verified before it becomes visible in the library.

## Consequences

- Positive: playback works offline once a track is local; provider outages do not break the library; quality upgrades and deduplication become possible because identity and provenance are explicit.
- Negative: acquiring is not instant streaming; storage is the user's responsibility; more fields and a richer model than a simple "file index".
- The first implementation of scanning/lookup is a milestone, not part of the scaffold.
