# 0009 — Podcasts as ordinary library tracks

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

Podcasts are the first explicitly non-music source. They can be fetched from public RSS feeds without a music provider or yt-dlp, but the product still needs download progress, durable state, retry, playback and a UI.

## Decision

- Subscriptions (`podcasts`) and episodes (`podcast_episodes`) are new SQLite tables. Feed identity is the unique feed URL; episode identity inside a feed is the GUID (with link/enclosure fallbacks). Refreshes upsert by `(podcast_id, guid)` and never reset a downloaded episode's state, progress, attempts or track link.
- RSS 2.0 only for now. Descriptions are stripped to plain text; feed fetch is capped at 8 MiB with a 30 s window. Auth/private feeds, Atom and chapters are not supported.
- Downloads go directly from the enclosure URL (no yt-dlp, no provider chain) through a second single-worker in-process queue. States: `new → queued → downloading → importing → ready` with `failed`. Interrupted work is requeued on startup. Downloads are capped at 1 GiB. The UI polls the detail endpoint while work is pending; there is no podcast SSE stream.
- After ffprobe verification and ffmpeg metadata remux, the file is atomically imported to `<first-library-folder>/Podcasts/<podcast>/<episode>.<ext>`, indexed by `library.Scanner.IndexFile`, and recorded in `track_sources` with provider `podcast`, provider id = GUID and the enclosure URL.
- The episode becomes an ordinary library track (artist = album = podcast title), so search, album pages, Subsonic and the existing player work with no parallel playback path. The `/podcasts` page is the dedicated management and download UI.

## Consequences

- Positive: simple, no provider dependency, durable, reuse of the library/import/player stack, playlist/Subsonic compatibility for free.
- Negative: podcast episodes appear as albums/artists in the music catalogue, with no kind filter, cover ingestion or chapters yet. Unsubscribe/delete, automatic new-episode downloads and authenticated feeds are follow-ups. Feed/enclosure URLs are user-supplied; the API remains loopback-only until auth/SSRF protection lands.
