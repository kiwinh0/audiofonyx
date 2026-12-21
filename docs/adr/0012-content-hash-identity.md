# 0012 — Content-hash track identity across moves

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

Track IDs were random and tied to `file_path`; moving or renaming a file on disk produced a new track, losing playlists, favorites/star references, history and provenance references. A small self-hosted server should not depend on a filesystem path for identity.

## Decision

- Add `tracks.content_hash TEXT NOT NULL DEFAULT ''` plus an index (migration 0008). The scanner computes SHA-256 of the file bytes for every new or changed file.
- On a scan, when a file appears at a path with no catalogue row, the scanner looks for an existing row with the same hash whose old path no longer exists (`os.Stat` says not-exist). It reuses that track ID and updates the row's `file_path`; the old path is removed from the pending-missing set.
- If the old path still exists the same bytes are a duplicate copy and receive a separate ID.
- Unchanged rows with an empty hash get a lazy backfill so upgrades converge on the next scan. Metadata/probe stays as before (dhowden/tag + ffprobe).

## Consequences

- Positive: moved/renamed file keeps its ID and all ID-based references; duplicate copies stay distinct; no new dependency.
- Negative: the first scan after upgrade reads every track once to backfill; a move done before that first scan cannot be matched. The identity is exact bytes, not perceptual: re-encoding/converting creates a fresh track ID. Hash reading adds I/O proportional to new/changed files.
