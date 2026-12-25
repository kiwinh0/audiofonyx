# Architecture

> This document describes the intended architecture. **Planned** sections are not implemented yet; the current state is listed at the end of each relevant section.

## 1. Goals and constraints

Audiofonyx is a self-hosted, music-first server. It should:

- stay **small at rest**: tens of MB for the server process, not hundreds;
- ship as **one deployable Go binary** with the admin SPA embedded;
- use **SQLite in-process** for state and jobs — no database or cache server to operate;
- treat **the library as the source of truth** and providers as an acquisition mechanism;
- keep **metadata sources and audio sources independent**;
- treat media tools as **versioned, verifiable external dependencies**;
- expose a first-party API and, as soon as practical, an **OpenSubsonic** compatibility layer;
- remain a **modular monolith** until there is measured evidence that something else is needed.

Non-goals for the first milestones: video, books, live TV, chat, visual automations, synchronized multi-device playback, a mobile client. Those can come later without changing the core.

## 2. Runtime shape

```mermaid
flowchart LR
    B[Browser: Svelte SPA] --> H[Go HTTP server]
    H --> API["/api/v1/*"]
    H --> W["Embedded web assets"]
    API --> C[Domain and application services]
    C --> DB[(SQLite WAL)]
    C --> Q[Persistent jobs table]
    Q --> T[Toolchain runners]
    T --> YT[yt-dlp]
    T --> JS[QuickJS-ng / Deno]
    T --> FF[ffmpeg / ffprobe]
    C --> LIB[(Music library on disk)]
```

One Go process owns the HTTP API, the SPA, the database and the workers. External programs are short-lived leaf processes, not services. There is no Node, Python, JVM or database server of our own at runtime.

### Runtime filesystem layout

```text
/usr/local/bin/audiofonyx     one static binary
/data/audiofonyx.db           SQLite database (+ -wal / -shm while open)
/data/cache/                  artwork, transcode cache, staging (planned)
/data/tools/<name>/<version>/ binary + manifest.json (name, version, asset, source, SHA-256, size)
/data/audiofonyx.db settings   active/pin/previous/latest pointers under toolchain.*
/music/                       your library; never owned by the database
```

`DataDir` is configurable with `AUDIOFONYX_DATA_DIR` (default `./data`). The server creates it on start.

## 3. Core principles

1. **The library is the source of truth.** Playback always reads local files. Providers are used to acquire; if a provider disappears, existing music still plays.
2. **Metadata ≠ audio.** A track may get its metadata from MusicBrainz, Discogs, a link provider or an existing tag, while its audio comes from YouTube Music, SoundCloud, Bandcamp or another adapter. Both facts are recorded separately.
3. **Acquisition is a durable state machine.** A job has persisted state, attempts and reason codes. Restarting the server must resume or fail it cleanly, never lose it silently.
4. **Imports are atomic and verified.** Download to staging → probe → verify → tag → atomic move → update the database. A partial file never appears as a library track.
5. **One writer for SQLite.** WAL mode, one connection in the current scaffold, short transactions. Add read pools only after profiling shows contention.
6. **Tools are versioned dependencies.** Tools have their own versions and can be pinned or rolled back. Server releases use a separate signed channel; the Linux service installs them itself, betas are a preference, and containers are never updated from the web interface.
7. **Capabilities, not versions of hope.** Feature availability is driven by an explicit capability contract, and unknown protocol versions fail clearly.
8. **Boring is a feature.** Fewer moving parts, explicit errors, structured logs, and a small operational surface.

## 4. Current implementation

Implemented in the current tree (foundation + local library + acquisition spine + toolchain + podcasts + collections/access/maintenance):

| Package | Responsibility |
| --- | --- |
| `cmd/audiofonyx` | flags, `--version`, signal handling, calls `app.Run` |
| `internal/app` | composition root: logger, data dir, DB, secret key, HTTP listener, graceful shutdown |
| `internal/config` | env-based configuration, validation, log level mapping |
| `internal/database` | `modernc.org/sqlite` connection, pragmas (WAL, foreign keys, busy timeout), embedded migrations, idempotent migrator |
| `internal/httpapi` | router, request IDs, structured access logs, recovery, security headers, library/collections, settings, acquisition, toolchain, podcast, maintenance, auth and OpenSubsonic-credential endpoints |
| `internal/library` | directory settings, dhowden/tag + ffprobe inspector, transactional scanner, persisted scan state, catalogue queries, FTS5, cached embedded covers, streaming metadata |
| `internal/acquisition` | wanted tracks, provider chain/search, explainable scoring, durable state machine, retries/cancel, SSE fan-out, ffmpeg tagging, atomic import and provenance |
| `internal/toolchain` | managed yt-dlp/QuickJS-ng versions, GitHub release lookup, SHA-256 download, active/pin/previous pointers, update checks, rollback and doctor |
| `internal/podcast` | RSS 2.0 subscriptions, episode upserts, the download queue, ffprobe/ffmpeg import, progress and podcast provenance |
| `internal/auth` | first-party users, PBKDF2-SHA256 passwords, hashed sessions/API tokens and roles |
| `internal/maintenance` | storage report, SQLite `VACUUM INTO` backups, backup files and WAL/optimizer maintenance |
| `internal/settings` | namespaced key/value settings on SQLite |
| `internal/secrets` | per-install AES-256-GCM keyring (`<data-dir>/secret.key`, 0600) |
| `internal/subsonic` | OpenSubsonic compatibility handler and encrypted single-account credential store |
| `internal/webui` | embedded SPA handler with history fallback, cache policy and clear 503 when no web build is embedded |
| `internal/buildinfo` | `Version`, `Commit`, `Date`, Go version, injected with `-ldflags` |
| `web/` | SvelteKit SPA: dashboard, library/browse/search, album detail, global player, wishlist, live download queue with decision detail, podcasts, collection, settings, login/access, maintenance, tools manager |

`0001_init.sql` creates the `settings` table. `0002_library.sql` adds artists, albums, tracks and
the FTS5 search table. `0003_acquisition.sql` adds `wanted_tracks`, `acquisition_candidates`,
`acquisition_events` and `track_sources`. `0004_tool_versions.sql` adds
`wanted_tracks.tool_versions`. `0005_podcasts.sql` adds `podcasts` and `podcast_episodes`.
`0006_collections.sql` adds `playlists`, `playlist_entries`, `starred_items` and
`listen_history`; `0007_users.sql` adds `users`, `sessions` and `api_tokens`;
`0008_track_content_hash.sql` adds `tracks.content_hash` and its index;
`0009_track_genre.sql` adds `tracks.genre` plus genre/year indexes. Future tables arrive with the
features that need them.

### Planned package boundaries

New packages will be added only when they own something real:

| Area | Responsibility |
| --- | --- |
| `internal/domain` | Artist, Release/Track, external source references, Wanted, Job, Playlist, identity rules |
| `internal/catalog` | Discovery catalogue: Deezer search (artwork/previews, relevance-ranked) plus MusicBrainz canonical identity (typed discography, releases, recordings). Acquisition stays in `acquisition`. |
| `internal/providers` | provider adapter contract and process-based adapters |
| `internal/media` | ffprobe-based verification, transcodes, Range serving, artwork processing |

Prefer keeping code in an existing package until a second consumer or a clear invariant justifies a new boundary.

## 5. Acquisition pipeline (initial implementation)

The pipeline is the product's core. It must produce an explainable decision for every track.

Implemented now in `internal/acquisition`:

- One in-process worker processes one wanted item at a time. Stages persist as
  `queued → resolving → searching → downloading → verifying → tagging → importing → ready`, plus
  `failed` and `cancelled`. `RecoverInterrupted` resets an interrupted pipeline stage to `queued` at
  startup.
- A URL request calls `YTDLP.Resolve` (yt-dlp lookup); a text request searches the provider chain
  YouTube Music (flat shortlist, then verified metadata), YouTube (flat results), then SoundCloud
  (`scsearch6`). Automatic YouTube Music searches shortlist at most six flat results, then
  check at most two watch pages serially under one 10-second budget. Flat metadata is never
  selected for this provider. A timeout or incomplete check falls through to the next provider
  and remains retryable if none yields a match. Manual preview still uses full metadata. Direct URL
  providers are labelled ytmusic/youtube/soundcloud/bandcamp/archive-org/direct from the host.
  Candidate choices, scores and reasons are stored per wanted item; `acquisition_events` keeps
  the state history.
- Scoring is deterministic: 65% title similarity, 25% artist similarity, 10% duration closeness.
  It rejects variant signals (live, cover, karaoke, remix, acoustic, sped up, slowed, etc.) unless
  the request itself contains them, and rejects duration gaps above 30 s. Every candidate keeps
  human-readable reasons in Spanish.
- Download runs `yt-dlp` with the QuickJS runtime, `bestaudio[ext=m4a]/bestaudio`, extracts to m4a
  and parses `PROGRESS downloaded total` lines for throttled progress updates and SSE. The whole
  process group is killed on context cancellation.
- Verification runs ffprobe (duration must exist, codec must be known, duration must be within
  30 s of the request when one was given). Tagging uses ffmpeg remux with `-c copy` and metadata
  title/artist/album/album_artist.
- Import copies to a `.part` file and renames; destination is the first configured **music** folder,
  `Artist/Album/Title.m4a` (sanitized, collision suffix). The file is indexed with
  `library.Scanner.IndexFile`, the source is recorded in `track_sources`, and `wanted_tracks.track_id`
  points at the imported track.
- Failures retry up to 3 attempts (attempts count failures) with 15 s exponential backoff capped at
  5 minutes; permanent failures (no acceptable candidate, no library folder) go straight to
  `failed`. A user can cancel a queued/running item and manually retry a failed/cancelled one.
- An active acquisition attempt has a 15-minute default deadline, set with
  `AUDIOFONYX_ACQUISITION_ATTEMPT_TIMEOUT` (for example `30m`). A deadline uses the same durable
  retry/backoff as a transient error. A user cancellation or server shutdown is not a timeout.
  External commands are canceled; the deadline cannot interrupt a blocked kernel filesystem call.
- SSE is `GET /api/v1/acquisition/events`, emitting `event: wanted` with the latest snapshot
  (throttled progress, stage and terminal changes). The queue page reloads the list first and then
  applies snapshots by id.

Not implemented yet: acquiring whole playlists, Spotify/other metadata resolvers, MusicBrainz/ISRC identity,
quality/format selection, embedding downloaded artwork, configurable provider priority, parallel
acquisitions, and re-search from the UI.

```mermaid
stateDiagram-v2
    [*] --> queued
    queued --> resolving
    resolving --> searching
    searching --> downloading
    downloading --> verifying
    verifying --> tagging
    tagging --> importing
    importing --> ready
    resolving --> failed
    searching --> failed
    downloading --> failed
    verifying --> rejected
    importing --> failed
    queued --> cancelled
```

1. Create a **Wanted** item from a pasted link, a search or a missing album track.
2. Resolve metadata independently (link provider / MusicBrainz / existing tags).
3. Ask each configured audio provider in order for candidates.
4. Score candidates: title and artist similarity, duration delta, album match, version rejection (live, cover, karaoke, sped-up, remix unless the source is one), and provider priority. Persist the candidates and **why** each was accepted or rejected.
5. Download the chosen candidate to `/data/cache/staging/`. Use argument arrays — never a shell. Enforce timeouts and process-group cleanup.
6. Verify: file exists, `ffprobe` succeeds, duration is within tolerance, codec is accepted, optional fingerprint match.
7. Tag with Go audio-metadata libraries (ID3, Vorbis comments, MP4 atoms) and fall back to `ffmpeg -c copy` when a format cannot be written safely.
8. Import atomically: create destination directories, move with rename, then record the file and provenance in the same database transaction.
9. Keep the audit trail: provider, URL, tool versions, hash, probe result, timestamps and decisions.

Jobs and attempts live in SQLite. Workers run in-process with bounded concurrency per provider and globally. On startup, previously `downloading` jobs are reconciled rather than assumed complete.

### Identity

A local track has an internal stable ID. Provider identities are rows in a separate `track_sources` table (`provider`, `provider_id`, `confidence`, metadata). Optional identifiers include MusicBrainz recording ID, ISRC and an acoustic fingerprint such as Chromaprint. Never key user data (offline files, likes, queue, history) by a file path.

## 6. Toolchain management (initial implementation)

Tools are external and versioned. The first implementation manages the two fast-moving pieces:

| Tool | Role | Current policy |
| --- | --- | --- |
| `yt-dlp` (standalone build) | search + extraction for YouTube/YouTube Music and other yt-dlp sites | install latest or an exact tag from official GitHub releases; manual or scheduled auto-update (opt-in); pin/rollback per tool |
| JS runtime — **QuickJS-ng** | required by `yt-dlp-ejs` to solve YouTube's JS challenge since yt-dlp 2025.11.12 | managed as a separate tool; the build hard-codes a recommended pair validated together |
| `ffmpeg` + `ffprobe` | probing, transcode, metadata remux | system baseline from `PATH`; the native system installer installs the distribution FFmpeg package when missing |
| `fpcalc` (optional) | Chromaprint fingerprinting | computed on scan/import when `fpcalc` is on `PATH`; stored in `tracks.fingerprint` |

Implemented in `internal/toolchain` + `/api/v1/tools` + `/tools`:

- Versions live under `<data-dir>/tools/<name>/<version>/`, with the executable and a
  `manifest.json` (`name`, `version`, `asset`, `source_url`, `sha256`, `size`, `installed_at`,
  `binary`). Active, pinned, previous, latest and latest-checked pointers live in the `settings`
  table under `toolchain.*.<tool>`.
- Asset selection is by `runtime.GOOS`/`GOARCH`: official yt-dlp standalone and QuickJS-ng release
  assets for macOS, Linux (x86_64/arm64) and Windows. The release metadata comes from the public
  GitHub Releases API; the SHA-256 digest is taken from GitHub's release-asset digest field.
  Download URLs must use an allowlisted host (`github.com` / GitHub release asset hosts), the
  response is streamed with a 512 MiB cap and hashed while written. Downloads go to a hidden
  staging directory, are chmodded, smoke-probed through `--version` (with the QuickJS help
  fallback) and only then renamed to the final version directory.
- `Status` lists every installed version (active/pinned flags, size, installation date, SHA-256),
  the active source (`managed`, `system` or `missing`), previous version, last update check and the
  recommended version for this build.
- `Install` accepts a tag or `latest`; `CheckUpdates` fetches latest tags for both managed tools;
  `Activate` switches the active pointer and records the previous one; `Pin` activates and locks;
  `Activate`/`Rollback` return a conflict while pinned; `Unpin` releases the lock; `Rollback`
  swaps to the previous pointer and pins it, so automatic updates do not undo it. Operations are serialized with a mutex; old versions are kept.
- Acquisition resolves the binary on every command: `yt-dlp` falls back to `PATH`, QuickJS-ng is
  passed to yt-dlp as `--js-runtimes quickjs:<managed path>`. Activating another version therefore
  takes effect on the next acquisition without restarting the server.
- `Doctor` runs locally (no network) and returns per-tool `ok`, `version`, `path`, `source` and
  `error` for yt-dlp, QuickJS-ng, ffmpeg and ffprobe. The app logs the report at startup and the UI
  can re-run it. The smoke test is a version-command probe, not a real extraction.

Current gaps: the recommendation and pin are per tool, not one atomic multi-tool lockfile;
`ffmpeg`/`ffprobe` and Deno are not managed; update checks are manual by default and can be
scheduled (opt-in background auto-update, never overrides pinned versions);
there is no detached-signature verification beyond the SHA-256 from the GitHub API; old versions
are pruned to the newest five plus the active/pinned/previous/latest pointers. Each acquisition
attempt stores a `tool_versions` snapshot (yt-dlp, QuickJS-ng,
ffmpeg, ffprobe) and writes it into the event trail. A managed tools directory must be executable
(beware `noexec` mounts). The UI is `/tools`; it is no longer a placeholder.

## 7. Podcasts (initial implementation)

- `0005_podcasts.sql` adds `podcasts` (unique `feed_url` plus feed metadata, last check/error) and
  `podcast_episodes` (unique `podcast_id + guid`, enclosure, duration, publication, download
  state/progress/attempts, optional library `track_id`, internal file path).
- `0010_podcast_auto_download.sql` adds `podcasts.auto_download`. `SetAutoDownload` stores it;
  episodes already listed stay `new`. `RefreshFeed` queues episodes it sees for the first time when the flag is on,
  and the worker's 15-minute ticker refreshes auto-download feeds in a goroutine.
- `internal/podcast/feed.go` parses RSS 2.0: channel title/author/description/site/image and item
  title/description/GUID/enclosure/`itunes:duration`/pubDate. Descriptions are reduced to plain
  text. Feed fetch requires http(s), is capped at 8 MiB and has a 30 s window. Atom, authenticated
  feeds and chapters are not supported.
- Subscribing fetches the feed synchronously and inserts every episode as `new`. Refreshing upserts
  by GUID and never resets state, progress, attempts, track link or file path; a failed refresh
  stores `last_error` without deleting known episodes.
- The download worker is a second in-process loop (one episode at a time). States are
  `new → queued → downloading → importing → ready`, with `failed`; `RecoverInterrupted` requeues
  `downloading`/`importing` at startup. Queueing a new/failed episode increments attempts; there
  is no automatic retry. The UI polls the detail endpoint once per second while work is pending.
- Downloads use the enclosure URL directly over HTTP(S) (no yt-dlp/provider). They are capped at
  1 GiB and staged under `data/staging/podcast-<episode>/`. After ffprobe verifies duration/codec,
  ffmpeg remuxes tags with title=episode, artist/album/album_artist=podcast title. The file is
  copied atomically to `<podcast>/<episode>.<ext>` in the first configured **podcast** folder, indexed
  with `library.Scanner.IndexFile`, and recorded in `track_sources` with provider `podcast`,
  provider id=GUID and the enclosure URL.
- Episodes become ordinary library tracks, so search, album detail, Subsonic and the global player
  work without a second playback path. There is no podcast-specific library filter, artwork
  ingestion, chapters/transcripts or automatic retry; unsubscribe is available unless an episode
  is active.
- The UI at `/podcasts` shows the subscription list and selected feed detail, refresh, per-episode
  download/progress/retry, an Auto-descargar checkbox and a Reproducir action once ready.

## 8. Collections, access and maintenance

### Collections and listen history

- `0006_collections.sql` adds `playlists` (name/description/timestamps), `playlist_entries`
  (ordered rows with unique entry ID, allowing duplicate tracks), `starred_items`
  (`track|album|artist` + item ID) and `listen_history` (track ID + `played_at`).
- `library.Store` exposes playlist CRUD/append/replace/remove-entry, `SetStarred`, `Starred`,
  `RecordListen` and `History`. The first-party API lives under `/api/v1/playlists`,
  `/api/v1/library/starred` and `/api/v1/library/history`; a play event is
  `POST /api/v1/library/tracks/{id}/played`.
- `PUT /api/v1/playlists/{id}/tracks` replaces the ordered entry list (used by the up/down
  controls); `DELETE /api/v1/library/history` clears history; podcast deletion refuses with 409
  while an episode is queued/downloading/importing and keeps imported tracks.
- The global PlayerBar calls the played endpoint once per track/play request. The `/collection`
  page has Playlists (create/rename/delete, add via library search, remove, play), Favoritos
  (track list, album cards, artist chips, star/unstar from search; albums and artists have
  favorite toggles on their own pages) and Historial (most recent listens with timestamps,
  playback and vaciar historial). `/collection` has a list aside, tabs and a main detail column.
- OpenSubsonic adds `getPlaylists`, `getPlaylist`, `createPlaylist` (name+songId or playlistId
  replace), `updatePlaylist` (name/comment/songIdToAdd/songIndexToRemove), `deletePlaylist`,
  `star`, `unstar`, `getStarred`, `getStarred2` and `scrobble`. It remains GET/HEAD only.
- The compatibility pass also serves legacy `getAlbumList`, `search`, `search2`, `getSong`,
  `getGenres` (counts from `Store.GenreStats`), `getSongsByGenre` (uses `TracksFiltered`) and
  `getRandomSongs` (genre/year filtered, up to 1000 candidates shuffled). `byYear` album ordering
  is supported; other unsupported sort types fall back to artist order.

Limits: playlist order can be changed with up/down controls (no drag-and-drop); album/artist
favorites can be toggled from their pages; history can be cleared; export/Last.fm are not
implemented.

### First-party access control

- `0007_users.sql` adds `users`, `sessions` and `api_tokens`. Passwords use PBKDF2-HMAC-SHA256
  (210,000 iterations, 16-byte salt); session and API token values are stored as SHA-256 hashes.
- Roles are `admin` and `listener`. Setup (`POST /api/v1/auth/setup`) is available only while no
  user exists and creates the first admin. Login creates a random 30-day session token stored in
  the `audiofonyx_session` cookie (`HttpOnly`, `SameSite=Lax`, `Secure` on TLS or
  `X-Forwarded-Proto: https`). Users can mint/revoke personal Bearer tokens (`Authorization:
  Bearer afx_...`) in `/access`; `/login` handles setup and login.
- The token a phone keeps (`media` scope) is for listening. Of its own account it reaches only the
  picture: password, two-factor access, sessions, tokens and credentials stay with the browser.
  `POST /api/v1/auth/logout` with that token revokes it.
- `/api` always requires a session cookie or Bearer token, also before the first user exists,
  except `/api/v1/health`, `/api/v1/system/info`, the `auth/status|setup|login|logout` endpoints
  and passkey sign-in. Listeners get read GET/HEAD plus user features; every call to
  `/api/v1/users`, `/api/v1/settings`, `/api/v1/tools`, `/api/v1/maintenance`,
  `/api/v1/acquisition/wanted`, `/api/v1/acquisition/queue` and `/api/v1/acquisition/events`, and changes to the library files
  or podcast subscriptions, require admin. `/rest` uses its own OpenSubsonic credentials: one per
  device, issued from `/access`, plus the single account in the settings.
- Two-factor authentication (TOTP) and passkeys are optional per user. A passkey replaces the
  password, not the second factor. The site it belongs to is read from each request (`Host` or
  `X-Forwarded-Host`, over HTTPS or on `localhost`), so there is nothing to configure; a sign-in or
  registration must finish at the same origin where it began.
- The UI hides its masthead and player on `/login`, redirects on any API 401 to
  `/login?next=...`, and exposes `/access` for session, token, user and remote-access guidance.
- `POST /api/v1/auth/password` verifies the current password, stores a new PBKDF2 hash, deletes
  all sessions for that user and issues a fresh cookie. Failed password and one-time code checks
  are throttled in memory (5 failures per 15 minutes per username and remote IP, 5-minute block);
  signing in, changing the password, disabling TOTP and re-authenticating share the same count.
  Checks still under way take a place in it, so guesses sent in parallel get no extra tries.
  The last use of an API token is recorded at most every 5 minutes.
- `GET /api/v1/auth/sessions` lists non-expired browser sessions as created/expires/current
  (no token hash). `POST /api/v1/auth/sessions/revoke-others` deletes all other non-expired
  sessions for the user, keeping the current cookie session.

Limits: no password reset/email flow, OAuth or distributed rate limit; roles are coarse;
`/health` and `/system/info` are public. Browser writes are protected by `SameSite=Lax` and a
same-origin check. `X-Forwarded-Proto` only decides whether the cookie is
`Secure`, and `X-Forwarded-For` is read only with `AUDIOFONYX_TRUST_PROXY`. Setup is open until
the first admin is created, so do not expose the port before that.

### Maintenance, backups and storage

- `internal/maintenance` reports library rows/bytes, DB/WAL/SHM sizes, tools/backups/staging
  bytes and backup metadata. `POST /api/v1/maintenance/backups` runs `VACUUM INTO
  <data-dir>/backups/audiofonyx-<UTC>.db`, computes its SHA-256 and prunes old snapshots to the
  newest 20; backups can be listed (with checksum), verified (`GET .../verify`), downloaded
  (Server attachment) and deleted. `POST /api/v1/maintenance/backups/{name}/restore` schedules a
  snapshot and `DELETE /api/v1/maintenance/restore-pending` cancels it; `ApplyPendingRestore`
  runs before the database opens at startup and keeps a `pre-restore-*.db` safety copy.
  Pruning keeps the snapshot scheduled for restore. If it is missing at startup, the request is
  logged and dropped and the server starts with its current database.
  Snapshots are written to `backups/.backup.partial` and renamed only when complete; empty files
  are not listed, and a file without the Audiofonyx schema fails verification and cannot be
  restored. A failed scheduled backup is logged and retried after an hour.
  `POST /api/v1/maintenance/optimize` runs `PRAGMA wal_checkpoint(TRUNCATE)` and `PRAGMA optimize`.
- `/maintenance` (the **Copias** tab of the server administration) shows what fills the disk, creates/verifies/downloads/
  deletes backups, schedules/cancels a restore and runs optimize. A frequency selector stores
  `maintenance.backup_interval_hours`; the startup/minute scheduler creates a snapshot when the
  newest one is older than that interval. A scheduled restore is applied on the next start.

Limits: backups are database-only snapshots (no music files); scheduling is optional and
minute-checked; restoring is staged (applied at next start). The storage report includes
filesystem free space and per-folder library usage.

## 9. HTTP API

Implemented now:

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | liveness + database ping; used by the container healthcheck |
| `GET` | `/api/v1/health` | same JSON health check for the UI |
| `GET` | `/api/v1/system/info` | name, version, commit, build date, Go version, API version |
| `GET` | `/api/v1/library/stats` | active tracks / albums / artists counts |
| `GET` | `/api/v1/library/artists` | artists of an active track or of its album, with counts of their albums and tracks |
| `DELETE` | `/api/v1/library/artists/{id}` | remove an artist, its albums and tracks (excluded unless `delete_files=1`); see the track route for files that cannot be deleted |
| `GET` | `/api/v1/library/albums?artist_id=&genre=&year=&sort=&limit=&offset=` | albums; artist (own albums and those with a track of theirs), genre and year filters, and artist/title/year/tracks/recent sort |
| `GET` | `/api/v1/library/albums/{id}` | album with tracks in disc/track order |
| `DELETE` | `/api/v1/library/albums/{id}` | remove an album and its tracks; `?delete_files=1` also deletes the files |
| `GET` | `/api/v1/library/albums/{id}/cover` | embedded album artwork from the disk cache (fallback read on demand); `?size=` asks for a smaller copy |
| `GET` | `/api/v1/library/tracks?artist_id=&album_id=&genre=&year=&sort=&limit=&offset=` | paged track browser (artist/title/album/year/recent/duration sort) |
| `DELETE` | `/api/v1/library/tracks/{id}` | remove a track; without `delete_files=1` the path goes to `library_exclusions` so rescans skip it; with it, a file that cannot be deleted keeps its track and answers `409 file_delete_failed` |
| `PATCH` | `/api/v1/library/tracks/{id}` | edit title/artist/album/year/genre/track/disc; sets `metadata_locked` so rescans keep the edit |
| `GET` | `/api/v1/library/facets` | distinct non-empty genres and years for filter dropdowns |
| `GET` | `/api/v1/library/tracks/{id}/stream` | audio file with HTTP Range support |
| `GET` | `/api/v1/library/tracks/{id}/cover` | embedded track artwork; accepts `?size=` too |
| `GET` | `/api/v1/library/tracks/{id}/lyrics` | plain + synced lyrics (user override first, then LRCLIB) |
| `GET` | `/api/v1/library/tracks/{id}/lyrics/search` | LRCLIB candidates to disambiguate (same title can exist in several languages) |
| `POST` | `/api/v1/library/tracks/{id}/lyrics` | save a chosen candidate or hand-written lyrics |
| `DELETE` | `/api/v1/library/tracks/{id}/lyrics` | drop the override and return to the automatic match |
| `POST` | `/api/v1/playback/now-playing` | record the current track id (shared with OpenSubsonic `getNowPlaying`) |
| `POST` | `/api/v1/playback/queue` | record the current queue/current track ids (shared with OpenSubsonic play queue) |
| `GET` | `/api/v1/library/search?q=&genre=&year=&limit=` | FTS5 track search by the beginning of words plus artist/album/playlist matches, all ignoring accents; genre/year scope; albums expose `is_compilation` |
| `GET` | `/api/v1/library/catalog` | full capped index (artists, up to 500 albums, up to 1000 tracks) for owned/missing matching |
| `GET` | `/api/v1/search/remote?source=&q=` | read-only discovery preview from ytmusic / youtube / soundcloud (90 s timeout) |
| `GET` | `/api/v1/catalog/search?q=&limit=` | Deezer-backed structured artists/albums/tracks, relevance-ranked |
| `GET` | `/api/v1/catalog/artists/{id}` | artist picture, full discography with release types and top tracks |
| `GET` | `/api/v1/catalog/albums/{id}` | album metadata, full track list, labels, genres and 30 s preview URLs |
| `GET` | `/api/v1/catalog/musicbrainz/search?q=&limit=` | MusicBrainz structured artists/release-groups/recordings, relevance-ranked |
| `GET` | `/api/v1/catalog/musicbrainz/artists/{mbid}` | canonical artist + full typed release-group discography |
| `GET` | `/api/v1/catalog/musicbrainz/release-groups/{mbid}` | release-group with its editions (releases) |
| `GET` | `/api/v1/catalog/musicbrainz/releases/{mbid}` | release track list, labels and genres |
| `GET` | `/api/v1/catalog/discovery?limit=` | Deezer global charts (top tracks/albums/artists) for the discovery home |
| `GET` / `POST` | `/api/v1/library/scan` | persisted scan status / start a background scan |
| `GET` / `PUT` | `/api/v1/settings/library` | typed folders: `{path, kind: music|podcasts, automatic}`. At startup, content without any folder gets one inside `<data-dir>`. Downloads go to the first folder of each kind. |
| `GET` / `PUT` | `/api/v1/settings/subsonic` | OpenSubsonic username / encrypted password |
| `GET` / `POST` | `/api/v1/acquisition/wanted` | list wanted items and whether the queue is `paused` (`each=status` applies `limit` to each status) / create a wanted item, with an optional `year`, a `cover_url` of the catalogues and an `album_artist` when the record is not by the artist of the song |
| `DELETE` | `/api/v1/acquisition/wanted` | clear finished download history, or only `state=ready`, `failed` or `cancelled` |
| `GET` | `/api/v1/acquisition/wanted/{id}` | wanted item + candidates + event history |
| `DELETE` | `/api/v1/acquisition/wanted/{id}` | delete a terminal wanted item |
| `POST` | `/api/v1/acquisition/wanted/{id}/cancel` | cancel a queued/running item |
| `POST` | `/api/v1/acquisition/wanted/{id}/retry` | reset a failed/cancelled item to queued |
| `PUT` | `/api/v1/acquisition/queue` | `{"paused": true}` keeps the queue from starting another song, also after a restart; the one under way is finished |
| `GET` | `/api/v1/acquisition/events` | SSE stream of wanted snapshots (`event: wanted`), with bytes and speed during a download, and of the pause (`event: queue`) |
| `GET` | `/api/v1/acquisition/requests?mine=1&limit=` | music requests, pending first: a listener sees their own and an administrator everyone's; `mine=1` limits both to their own. Each carries its cover, year and length and, once approved, where the download stands (never why it failed) |
| `GET` | `/api/v1/tools` | toolchain status: installed/active/pinned versions, latest check, doctor-visible state |
| `POST` | `/api/v1/tools/check` | query latest release tags for managed tools |
| `GET` | `/api/v1/tools/doctor` | local version-command health report for yt-dlp, QuickJS-ng, ffmpeg, ffprobe |
| `POST` | `/api/v1/tools/{name}/install` | body `{"version":"latest"|"<tag>","activate":bool}`; download, verify, smoke, optionally activate |
| `POST` | `/api/v1/tools/{name}/activate` | body `{"version":"<tag>"}` |
| `POST` | `/api/v1/tools/{name}/pin` / `/unpin` | pin a version (activates it) / release the pin |
| `POST` | `/api/v1/tools/{name}/rollback` | switch to the previous active version and pin it |
| `GET` / `POST` | `/api/v1/podcasts` | list subscriptions / subscribe to an RSS feed (`{"feed_url":"..."}`) |
| `GET` | `/api/v1/podcasts/search?q=` | podcast directory search (iTunes Search API, no key) |
| `GET` | `/api/v1/podcasts/{id}` | subscription detail with episodes (newest first) |
| `GET` | `/api/v1/podcasts/progress` | what the signed-in user has heard of every episode, the latest first |
| `DELETE` | `/api/v1/podcasts/{id}` | unsubscribe; refuses while an episode is active; imported tracks stay |
| `POST` | `/api/v1/podcasts/{id}/refresh` | refetch the feed and upsert episodes without resetting state |
| `PUT` | `/api/v1/podcasts/{id}/auto-download` | toggle automatic downloads of episodes found from now on |
| `POST` | `/api/v1/podcasts/episodes/{id}/download` | queue a `new`/`failed` episode for download; one whose file or track is gone reads as `new` again |
| `GET` / `POST` | `/api/v1/playlists` | list / create playlists (`name`, `description`, `track_ids`) |
| `GET` / `PUT` / `DELETE` | `/api/v1/playlists/{id}` | detail / rename+description / delete |
| `POST` / `PUT` | `/api/v1/playlists/{id}/tracks` | append `track_ids` / replace the ordered list |
| `GET` | `/api/v1/playlists/{id}/export` | playlist as an M3U (EXTM3U/EXTINF, absolute file paths) |
| `DELETE` | `/api/v1/playlists/{id}/entries/{entryID}` | remove one playlist entry |
| `GET` | `/api/v1/library/starred` | starred tracks, albums and artists |
| `PUT` / `DELETE` | `/api/v1/library/starred/{kind}/{id}` | star / unstar `track|album|artist` |
| `GET` | `/api/v1/library/history?limit=` | listen history, newest first |
| `DELETE` | `/api/v1/library/history` | clear listen history |
| `POST` | `/api/v1/library/tracks/{id}/played` | record one listen (called by PlayerBar) |
| `GET` | `/api/v1/auth/status` | setup/authenticated state and current user |
| `POST` | `/api/v1/auth/setup` `/login` `/logout` | first admin (only while empty), login (cookie), logout |
| `POST` | `/api/v1/auth/password` | change own password; invalidates other sessions (fresh cookie) |
| `POST` | `/api/v1/auth/totp/setup` `/confirm` `/disable` | TOTP two-factor setup/confirm/disable |
| `GET` | `/api/v1/auth/sessions` | active browser sessions (created/expires/current; no hashes) |
| `POST` | `/api/v1/auth/sessions/revoke-others` | close all other non-expired browser sessions |
| `GET` / `POST` | `/api/v1/auth/tokens` | list / mint personal Bearer tokens (plaintext shown once) |
| `DELETE` | `/api/v1/auth/tokens/{id}` | revoke own token |
| `GET` / `POST` | `/api/v1/users` | list / create users (admin) |
| `DELETE` | `/api/v1/users/{id}` | delete user (admin; last admin protected) |
| `GET` | `/api/v1/maintenance/storage` | storage report and backup list |
| `GET` / `POST` | `/api/v1/maintenance/backups` | list / create SQLite snapshot (`VACUUM INTO`) |
| `GET` / `PUT` | `/api/v1/maintenance/backup-schedule` | read / set automatic interval in hours (0 = off) |
| `DELETE` | `/api/v1/maintenance/backups/{name}` | delete a backup |
| `GET` | `/api/v1/maintenance/backups/{name}/download` | download backup as attachment |
| `POST` | `/api/v1/maintenance/optimize` | WAL checkpoint + `PRAGMA optimize` |

Conventions:

- API responses are JSON with `Cache-Control: no-store`; errors use `{"error":{"code":"...","message":"..."}}`.
- Every response carries `X-Request-ID`; request logs are structured (`slog`) and include it.
- The SPA is served on `/` with a history fallback. Unknown `/api/*` paths return a JSON 404, never the SPA.
- Security headers (nosniff, frame deny, referrer policy, permissions policy) are applied centrally.
- Versioning lives in the path (`/api/v1`). The OpenSubsonic adapter lives under `/rest`, not inside `/api/v1`.
- `/api` requires the `audiofonyx_session` cookie or `Authorization: Bearer <token>`, except
  `/api/v1/health`, `/api/v1/system/info`, the auth status/setup/login/logout paths and passkey
  sign-in. Settings, tools, maintenance and users are for admins only.

The OpenSubsonic adapter is JSON-only and has selected write paths: `ping`, `getMusicFolders`,
`getArtists`, `getIndexes`, `getArtist`, `getMusicDirectory`, `getAlbumList`, `getAlbumList2`,
`getAlbum`, `getSong`, `search`,
`search2`, `search3`, `getGenres`, `getSongsByGenre`, `getRandomSongs`, `stream`, `getCoverArt`,
`getPlaylists`, `getPlaylist`, `createPlaylist`, `updatePlaylist`, `deletePlaylist`, `star`,
`unstar`, `getStarred`, `getStarred2`, `scrobble`, `getScanStatus`, `startScan`, `getNowPlaying`,
`getPlayQueue`, `savePlayQueue`. It accepts token or password auth (`t`/`s` or
`p`), one credential per device plus the single account in the settings, and returns standard error codes. Album-list
sorting supports alphabeticalByName, alphabeticalByArtist, random and byYear; unknown types fall
back to artist order.

Planned: fuller OpenSubsonic coverage, provider priority settings. Prefer explicit capability
checks and additive changes; generate TypeScript types from an OpenAPI document once the write
contract stabilizes.

## 10. Storage

- SQLite through `modernc.org/sqlite` (pure Go, no CGO), URL DSN with `busy_timeout(5000)`, `journal_mode(WAL)`, `foreign_keys(ON)`, `synchronous(NORMAL)`.
- One open connection in the scaffold serializes access and avoids `SQLITE_BUSY`. Do not raise it without a reason.
- Migrations are embedded SQL files named `<version>_<description>.sql`; each migration and its `schema_migrations` row commit together. The migrator is idempotent.
- Persistent state is the SQLite file, the per-install `secret.key` (encrypts the OpenSubsonic
  password), user-owned music files, versioned tool binaries/manifests under `data/tools` and
  SQLite snapshots under `data/backups`; `data/covers` holds cached embedded cover bytes.
  Collections, users, sessions and tokens are SQLite rows.
- Library files stay where the user put them; the database indexes them and future imports record provenance. Never destroy originals on import.
- Artists and albums have deterministic IDs derived from normalized names; track IDs are random
  and persistent across rescans. A SHA-256 `content_hash` lets a moved/renamed file reclaim its
  ID when its old path is gone; unfinished/duplicate files still get distinct rows. A perceptual
  fingerprint is not implemented.
- `Store.EnableCoverCache` (wired by the app to `<data>/covers`) stores embedded artwork with
  content type, keyed by track/album + content hash. Cache hits avoid opening the audio file;
  misses fall back to tag reading. There is no resizing/thumbnail generation; the cache can be
  cleared from `/maintenance` (they regenerate on demand). Scan status is persisted as JSON in
  `settings` under `library.scan_status`.
- `VACUUM INTO` creates consistent database backups; restore is staged from the UI and music files
  are not included. Sessions expire after 30 days; API tokens do not expire until revoked.

## 11. Web interface

- **Svelte 5** runes + **TypeScript** + **SvelteKit 3** in static SPA mode (`ssr = false`, adapter fallback `index.html`) + **Tailwind CSS 4**.
- Import alias is `#lib/...` (SvelteKit 3 removed `$lib`); TS modules are imported with a `.js` suffix so Node/TypeScript subpath imports resolve.
- Vite proxies `/api` to `127.0.0.1:8080` in development.
- `vite build` writes `web/build/`; `make web-build` copies it to `internal/webui/dist/` before `go build`. The generated directory is gitignored except for `.gitkeep`.
- No Node runtime in production. The Go binary embeds the build and serves hashed assets with immutable caching.
- Design tokens, typography and UI principles are recorded in `docs/design.md`.

Routes: `/` what you were playing, songs heard lately, albums added lately, new episodes and playlists; `/discover` editorial rails
from Deezer charts (top tracks/albums/artists with `Pedir`/`En cola`); `/search` the global search
(Catálogo default with grouped results, source chips, library type filters, remote candidates
with Pedir); `/catalog/artists/[id]` artist discography by release type; `/catalog/albums/[id]`
album track list with previews; `/library` scan,
local filter, and the artists, albums and songs; `/library/albums/[id]` album detail with track list; `/library/artists/[id]` artist detail with albums/tracks; a global
player bar rendered by the layout when a track is active; `/settings` with the library folders,
the OpenSubsonic address and credentials, and the server state; `/wishlist` (URL / manual search request form); `/downloads` (live queue by SSE
grouped by album, state history, candidate scoring detail, cancel, retry); `/tools` (health doctor, installed
versions with SHA-256, latest check, install/update, activate, pin/unpin, rollback); `/podcasts`
(feed subscription, episode list/refresh, per-episode download with polling progress, retry, play).
`/collection` (playlists, favorites, listen history); `/login` (first-admin setup and login, no
app chrome); `/access` (profile, security, sessions, tokens, appearance, users); `/maintenance` (storage
report and backups).

The shell is the brand surface: a grouped left sidebar (Escuchar / Gestionar / Sistema), a sticky
topbar with the page title, global search and theme toggle, and a bottom mobile tab bar with a
«Más» sheet. Surfaces are neutral with hairline borders and soft elevation; indigo is the single
accent; Geist and Geist Mono provide the typography. Buscar is a main sidebar entry; Wishlist is
reached from Search/Descargas and Herramientas from the system group (via the header Ajustes button
on mobile). `/search` is stateful around `q` and `source` URL parameters. Catalogue search is fetched
from Deezer (`internal/catalog`, 15 s HTTP timeout); artist pages resolve MusicBrainz canonical
discography and enrich it with the Deezer photo/top tracks. Neither catalogue touches SQLite;
`Pedir` creates a Wanted item via the same acquisition HTTP path as remote search.

## 12. Security and operations

- Bind loopback by default in source and local QA installations. The Linux service listens on the LAN, where the first visitor creates the administrator; use a TLS-terminating reverse proxy for remote access.
- `os/exec` with argument arrays only; no shell interpolation. yt-dlp/ffmpeg run in their own
  process group; context cancellation kills the group and `WaitDelay` bounds pipe cleanup.
- Treat provider URLs and link scrapes as untrusted input: validate schemes, cap response size. Podcast feed/enclosure URLs pass a public-address guard (including redirects); provider URLs are not yet behind that guard.
- Tool downloads come from allowlisted GitHub release hosts, are capped at 512 MiB, checked against
  GitHub's SHA-256 release-asset digest and smoke-probed before activation. There is no detached
  signature verification yet. Keep the tools directory executable and writable only by the service
  user (watch `noexec` mounts).
- Podcast feeds and enclosures are user-supplied HTTP(S) URLs fetched by the server (8 MiB feed cap,
  30 s feed timeout, 1 GiB episode cap). A guard blocks loopback/private/link-local/CGNAT/multicast
  addresses by default (including redirects); `AUDIOFONYX_ALLOW_PRIVATE_FEED_HOSTS=true` is the
  explicit opt-in for local/private feeds. DNS rebinding after the check remains possible.
- Structured logs to stderr, request IDs, recovery middleware, graceful shutdown: event streams end at once, other requests get 10 seconds and are then closed. Downloads, scans and backups are cancelled and get up to 5 more seconds to leave the database.
- First-party auth: PBKDF2-HMAC-SHA256 (210k iterations, 16-byte salt) passwords; SHA-256-hashed
  session and API tokens; 30-day `HttpOnly`, `SameSite=Lax` session cookie (`Secure` on TLS or
  `X-Forwarded-Proto: https`). Admin/listener roles are coarse; five failed sign-ins block the username and the client address for five minutes (in memory).
  CSRF relies on SameSite plus non-GET writes. OpenSubsonic has a separate
  single account whose password is stored encrypted with `<data-dir>/secret.key`.
- Memory budget to validate with a larger library: process idle < 80 MB, steady state < 200 MB
  excluding tools, total < 500–600 MB with two active jobs. Measure; do not assume. Only one
  acquisition is active in this milestone.

## 13. Testing and CI

- Go: `go test ./cmd/... ./internal/...` (use explicit package paths; `web/node_modules` contains unrelated Go files).
- Frontend: `npm run check`, `npm run lint`, `npm run test`, `npm run build`.
- CI runs both plus a `bundle` job that builds the SPA, embeds it, compiles the binary and smoke-tests `/healthz`, `/api/v1/system/info` and the served SPA.
- Unit tests cover scoring, acquisition retry/cancel, toolchain digest/pin/rollback and doctor
  probes, RSS parsing and podcast download/import, playlist/favorite/history invariants, auth
  hashing/sessions/tokens, content-hash ID reuse and maintenance backup/report/optimize.
- The OpenSubsonic adapter was exercised with the independent `aquamarine` CLI (artist→album→song
  listing, scrobble and a `/rest/stream` 206 through mpv), in addition to HTTP-level tests.
- Add fixture-based contract tests for provider adapters and real-client smoke tests for the
  OpenSubsonic surface.

## 14. Decision log

- [ADR 0001 — Go for the server](adr/0001-go-for-the-server.md)
- [ADR 0002 — SvelteKit SPA embedded in the binary](adr/0002-svelte-spa-frontend.md)
- [ADR 0003 — SQLite without CGO](adr/0003-sqlite-without-cgo.md)
- [ADR 0004 — Versioned external toolchain](adr/0004-versioned-toolchain.md)
- [ADR 0005 — Modular monolith](adr/0005-modular-monolith.md)
- [ADR 0006 — Library as the source of truth](adr/0006-library-source-of-truth.md)
- [ADR 0007 — OpenSubsonic-first compatibility](adr/0007-opensubsonic-first.md)
- [ADR 0008 — Acquisition pipeline](adr/0008-acquisition-pipeline.md)
- [ADR 0009 — Podcasts as ordinary library tracks](adr/0009-podcasts.md)
- [ADR 0010 — First-party users, sessions and API tokens](adr/0010-first-party-auth.md)
- [ADR 0011 — MIT license](adr/0011-license.md)
- [ADR 0012 — Content-hash track identity](adr/0012-content-hash-identity.md)

### Web listening history

The Web player qualifies one history event per playback occurrence after actual listening time reaches 30 seconds or half the duration of a shorter track. Seeking, buffering, and pausing do not earn listening time. Qualified events use stable event IDs; if delivery fails, the browser can resend the same event, and the server deduplicates it. The browser only submits them when the authenticated server advertises support. Pending events are scoped to that server instance and account, and the browser retains at most 256 events for up to seven days. Without persistent browser storage, only the current tab can retry its events.
