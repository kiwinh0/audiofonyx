# 0008 — Acquisition pipeline: scored candidates and a durable single-worker state machine

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

Audiofonyx should acquire music without becoming a thin wrapper around one provider. Decisions must be explainable ("why this candidate?"), interrupted jobs must not disappear, and the only unavoidable external pieces are `yt-dlp`, a JavaScript runtime, `ffmpeg` and `ffprobe`.

## Decision

The first acquisition spine lives in `internal/acquisition` and runs as **one durable job per wanted item** in SQLite:

- Tables: `wanted_tracks` (item + job state), `acquisition_candidates` (decision audit), `acquisition_events` (state history), `track_sources` (provenance).
- States: `queued → resolving → searching → downloading → verifying → tagging → importing → ready`, plus `failed`/`cancelled`. Interrupted pipeline stages reset to `queued` on startup. One in-process worker processes one item at a time.
- Text requests use a provider chain: **YouTube Music** flat shortlist with bounded full metadata checks first, **YouTube** flat search and **SoundCloud** as fallbacks. YouTube Music accepts no flat result in automatic acquisition: up to six flat hits and two serial watch lookups share a 10-second budget. Incomplete checks fall through and are retryable if no fallback succeeds. Manual provider previews are unchanged. Direct track URLs are resolved with a yt-dlp `--dump-single-json` lookup. The provider boundary is a `SearchProvider` interface; `yt-dlp` is the first implementation.
- Candidate scoring is deterministic: 65% title, 25% artist, 10% duration. Variant signals (live, cover, karaoke, remix, acoustic, sped up, slowed, etc.) reject a candidate unless requested; duration gaps over 30 s are rejected. Every candidate stores its score, accepted flag and Spanish reasons. First provider with an accepted candidate wins; the highest score is chosen.
- Download runs `yt-dlp` with `--js-runtimes quickjs`, `bestaudio[ext=m4a]/bestaudio`, extracts to m4a, parses `--progress-template` lines and kills the whole process group on cancellation. Progress updates are throttled.
- Verification uses `ffprobe`; tagging uses `ffmpeg -c copy` and metadata; import copies to a `.part` file and renames, then calls `library.Scanner.IndexFile`, then records the source. Destination is `first-library-folder/Artist/Album/Title.m4a`.
- Failures retry up to 3 attempts (exponential backoff, base 15 s, cap 5 min); permanent errors skip retry. Cancel and manual retry are explicit API actions.
- SSE (`GET /api/v1/acquisition/events`) emits the latest snapshot per change. It is a live view, not an exactly-once event log; the UI reloads the list on reconnect.

## Consequences

- Positive: state survives restarts; candidate decisions are inspectable; adding a provider does not change the job machine; the same import path is used for YT Music and URL requests.
- Negative: only one acquisition at a time; no quality picker; acquired files are always AAC `.m4a`; no artwork embedding yet; a failed import after the file move can leave an orphan file on a later retry (a follow-up is to store a content signature/provenance on the moved file before retrying).
- `yt-dlp`, QuickJS and ffmpeg must be on `PATH` until the toolchain manager (ADR 0004) lands.

## Alternatives considered

- A synchronous HTTP handler doing search+download: no recovery, no cancel, poor UX. Rejected.
- Shelling out through `sh -c`: injection and quoting risk. Rejected; argument arrays only.
- Reimplementing download in Go/Rust: permanent cat-and-mouse maintenance. Rejected.
- Downloading without scoring when a text query is provided: wrong versions. Rejected.
- Parallel downloads from day one: more complexity; serialized single worker is enough to validate the spine.
