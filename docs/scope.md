# Scope and roadmap

Audiofonyx starts from a deliberately small nucleus: **acquire music from configurable providers, verify it, file it, serve it.** Everything else follows that spine.

## Product sentence

> A self-hosted music server that is light enough to live on a NAS or Raspberry Pi, owns its library, and lets you audit and control how music gets in.

## What "v1" means

A v1 is usable end-to-end when a person can, from a clean deployment:

1. Point Audiofonyx at a music folder and see a scanned library (artists, albums, tracks, search).
2. Paste a supported link or search for a track, then watch a job resolve metadata, choose an audio candidate, download, verify, tag and import it.
3. See why a candidate was chosen or rejected, and what tool versions were used.
4. Play the imported file over HTTP (with seeking) from the web UI and from at least one real OpenSubsonic client.
5. Restart the server mid-job without losing state; finished files never point at partial downloads.
6. Pin, update and roll back the media toolchain from the UI.

## Current status — 2026-12-19

- **Milestone 0 — done.**
- **Milestone 1 — implemented, with known gaps.**
- **Milestone 2 — acquisition spine implemented, with known gaps.**
- **Milestone 3 — toolchain manager implemented, with known gaps.**
- **Milestone 4 — feature spine implemented; product/UX pass in progress.**

The feature list below is not a claim that the product is finished. The interface is now a calm,
professional system: a grouped sidebar, neutral light/dark surfaces with a single indigo accent,
Geist typography, a shared page hierarchy, a compact player and a reordered `/search` workflow. Basic
discovery habits (sorting, richer browse, more filters, cover treatment, less friction around the
daily flows) are still being closed.

What works now: automatic, typed library folders (music and podcasts generated inside the data directory until user folders replace them) persisted in settings; background scan with a live status (`.mp3`, `.flac`, `.m4a`, `.aac`, `.ogg`, `.oga`, `.opus` and `.wav`; a library folder may be a symbolic link, but links to folders inside it are not followed); tag
reading plus ffprobe (duration, codec, bitrate, sample rate, channels); artists/albums/tracks in
SQLite; FTS5 search (diacritic-insensitive); artist filter; album detail; embedded artwork served
on demand; audio streaming with Range; a global player bar; a single OpenSubsonic account with
token or plaintext auth (password encrypted with `<data-dir>/secret.key`).

Unified discovery: `/search` is the single search surface. It can search the library or query
YouTube Music, YouTube and SoundCloud through the acquisition providers. Library results have
Todo / Artistas / Álbumes / Canciones / Recopilatorios / Listas filters with counts, plus
artist/playlist deep links; remote results can be enqueued as the exact selected candidate.
`SearchRemote` is a read-only preview (it does not store candidates or wanted rows). A compilation
is the heuristic "album with more than one distinct track artist".

Milestone 2 adds: wanted tracks created from an individual YouTube / YouTube Music URL or from
manual metadata; a YouTube Music (full metadata) → YouTube (flat fallback) → SoundCloud
(`scsearch6`) provider chain through `yt-dlp`; explainable scoring with persisted candidates and reasons; durable SQLite stages
`queued → resolving → searching → downloading → verifying → tagging → importing → ready` with
`failed`/`cancelled`; automatic retry with backoff (3 attempts); cancel; SSE updates; ffprobe
verification; ffmpeg tagging; atomic import into the first library folder; provenance in
`track_sources`; Wishlist and Descargas pages with a decision/detail panel.

Milestone 3 adds: managed `yt-dlp` and QuickJS-ng versions under
`<data-dir>/tools/<tool>/<version>/` with a JSON manifest and SHA-256; installation from allowlisted
GitHub release assets for macOS/Linux (x86_64/arm64, plus Windows assets in the mapping); active,
pin, previous and last-checked pointers in SQLite settings; install/check-updates/activate/pin/
unpin/rollback API and the **Herramientas** UI; version-command smoke tests; startup `doctor` with
structured logs and an on-demand report; dynamic resolution of the active yt-dlp/QuickJS-ng paths
so an update is used by the next acquisition without restarting the server.

Every acquisition attempt now records the exact `yt-dlp`, QuickJS-ng, `ffmpeg` and `ffprobe`
versions that were current when it started (`wanted_tracks.tool_versions`), shows them in the
decision panel and writes them into the event trail.

Milestone 4 (first slice) adds: RSS 2.0 podcast subscriptions with feed metadata; GUID-deduplicated
episode upserts that preserve download state across refreshes; direct enclosure downloads with
progress; ffprobe verification, ffmpeg tagging and atomic import into
`Podcasts/<podcast>/<episode>` as a normal library track; `podcast` provenance; retry; a background
queue that recovers interrupted downloads; and the **Podcasts** page with subscription, refresh,
episode download, polling progress and playback in the global player.

Further milestone 4 work adds: SoundCloud search plus SoundCloud/Bandcamp/archive.org provider
labels for direct URLs; playlists, favorites (track/album/artist) and listen history in SQLite with
the `/collection` page and the Subsonic playlist/star/scrobble methods; first-party users with
admin/listener roles, PBKDF2-SHA256 passwords, 30-day HttpOnly session cookies, hashed Bearer API
tokens, `/login` setup/login and `/access` management; setup open until the first admin exists; and
`/maintenance` with a storage report, manual SQLite `VACUUM INTO` backups (list/verify/download/restore/delete),
WAL checkpoint and `PRAGMA optimize`. Migrations 0006 and 0007 add those tables.

The closing pass adds migration 0008 (`tracks.content_hash`) for identity across moved files,
login throttling, self-service password change with session invalidation, backup SHA-256 and
retention of the latest 20 snapshots, and the MIT license (ADR 0011). OpenSubsonic was exercised
with the independent `aquamarine` CLI: artist → album → song listing, scrobble reflected in
history, and `aquamarine queue` caused a `/rest/stream` 206 response.

The discovery pass adds `/search` (Catálogo / Biblioteca / YouTube Music / YouTube / SoundCloud), type
filters with recopilatorios and lists, playlist and compilation matches in library search,
`GET /api/v1/search/remote`, and a brand/navigation refresh (Papel default + Tinta, Fraunces,
vermilion, numbered index sidebar; Buscar is the second entry; Wishlist moves out of the primary
bar and Herramientas moves to the system group).

The operations pass adds playlist reorder (up/down, `PUT /playlists/{id}/tracks`), album/artist
favorite toggles from their pages, history clear (`DELETE /library/history`), podcast unsubscribe
(refused while an episode is queued/downloading/importing; imported library tracks stay), and a
visible player queue with jump, remove and clear.

The browse pass adds migration 0009 (`tracks.genre`), reads genre from tags, and opens the library
browser with Álbumes/Canciones views, shared género/año filters, contextual sort, and a 300-track
listing with `GET /api/v1/library/tracks` + `GET /api/v1/library/facets`. Album listing accepts
`genre`, `year` and `sort`; the album grid uses the same filters.

The search-filter pass wires those facets into `/search`: `SearchFiltered` restricts artist,
album, track and playlist matches by genre/year, and the library tab reads the same facets. It
also exposes the filters through `GET /api/v1/library/search?q=&genre=&year=`.

The catalogue pass adds a hybrid discovery surface. `/search` defaults to **Catálogo**, which
searches Deezer (`GET /api/v1/catalog/search`) for instant, relevance-ranked artists, albums and
tracks with covers and 30-second previews. Artist pages (`/catalog/artists/[id]`) resolve the
canonical MusicBrainz identity: the full discography is split into albums, singles, EPs,
compilations, live, soundtracks and other releases via `GET
/api/v1/catalog/musicbrainz/artists/{mbid}`, enriched with the Deezer photo and top tracks. Album
pages (`/catalog/albums/[id]`) are dual: Deezer ids show tracks plus 30-second previews, while
MusicBrainz release-group ids show editions (`GET /api/v1/catalog/musicbrainz/release-groups/{mbid}`)
and the selected edition's track list (`GET /api/v1/catalog/musicbrainz/releases/{mbid}`).
When MusicBrainz is unavailable, the artist page falls back to the Deezer discography so the
page never goes blank.
Requesting a catalogue track or album still creates ordinary Wanted items: Deezer/MusicBrainz are
discovery metadata only, while audio acquisition remains the yt-dlp provider chain. The library
tab keeps its genre/year facets and filters. Catalogue search, artist pages and album pages show an
approximate *En biblioteca* badge by matching normalized title+artist against the local library
(`web/src/lib/match.ts`). The discovery home uses the full library index
(`GET /api/v1/library/catalog`, capped at 500 albums / 1000 tracks) for exact owned badges, while
search and detail pages still match against a query-scoped result. Requests made from a
MusicBrainz release carry the recording, release and release-group IDs
(`musicbrainz_recording_id` / `_release_id` / `_release_group_id` on `wanted_tracks`, migration
0011); on import the recording ID is recorded as a `musicbrainz` `track_sources` row and exposed
through `/api/v1/library/catalog`, so the release page matches tracks by MusicBrainz recording ID
first and falls back to title+artist.
Catalogue tracks also show *En cola* when a matching non-finished acquisition request already
exists, completing the owned/missing/in-wishlist triad without a new database table.
The discovery pass adds `/discover` (second nav entry): editorial rails from Deezer global charts
(top tracks, top albums, top artists) with per-track `Pedir`/`En cola` actions and deep links into
the catalogue pages, served by `GET /api/v1/catalog/discovery`.

The podcast pass adds per-subscription auto-download (migration 0010). Enabling it leaves
the episodes already listed alone; a refresh queues newly discovered episodes; a 15-minute background ticker
refreshes feeds with auto-download on. Feed and enclosure URLs now pass an SSRF guard (loopback,
private, link-local, CGNAT, multicast) including redirects; `AUDIOFONYX_ALLOW_PRIVATE_FEED_HOSTS`
opts into local/private feeds for home setups.

The scan/cache pass persists the latest scan status in the `settings` table (`library.scan_status`)
so it survives restarts; a run left `running` is shown as `failed` with an interruption message.
Embedded covers are cached under `<data-dir>/covers` (keyed by track/album + content hash,
invalidated by a changed hash) and `covers_bytes` appears in the storage report.

The backup-schedule pass adds `maintenance.backup_interval_hours` (0 off; UI 6/12/24/168 h) and a
minute ticker (also checked at startup) that creates a backup when the newest snapshot is older
than the interval. Backups remain SQLite-only; restore is staged from the UI (verify, schedule,
apply on the next start with a `pre-restore-*.db` safety snapshot). The storage report also shows
filesystem free space and per-folder library usage.

The auth-session pass adds a safe active-session list (created/expires/current, never token
hashes) at `GET /api/v1/auth/sessions` and `POST /api/v1/auth/sessions/revoke-others`; revoking
keeps the current browser session and removes other non-expired sessions.

The calm-interface pass replaces the visual language end to end: neutral light/dark surfaces,
hairline borders, soft elevation, one indigo accent, Geist + Geist Mono, a grouped sidebar, mobile
bottom tabs with a «Más» sheet, a compact floating player, one shared `PageHeader`, and a
page-by-page content reorder (identity → state → snapshot → controls → content → details). Access
is split into account, tokens, security, sessions, users and remote access; Maintenance puts
backups before folder detail; Collection lists playlists before its collapsed creation form.
`docs/design.md` is the source of truth for the tokens and components.

The OpenSubsonic compatibility pass adds legacy `getAlbumList`, `search`, `search2`, `getSong`,
`getGenres`, `getSongsByGenre` and `getRandomSongs`, plus `byYear` ordering for album lists.

OpenSubsonic is JSON-only and now has selected write paths. Methods: `ping`, `getMusicFolders`,
`getArtists`, `getIndexes`, `getArtist`, `getMusicDirectory`, `getAlbumList`, `getAlbumList2`,
`getAlbum`, `getSong`, `search`,
`search2`, `search3`, `getGenres`, `getSongsByGenre`, `getRandomSongs`, `stream`, `getCoverArt`,
`getPlaylists`, `getPlaylist`, `createPlaylist`, `updatePlaylist`, `deletePlaylist`, `star`,
`unstar`, `getStarred`, `getStarred2`, `scrobble`, `getScanStatus`, `startScan`, `getNowPlaying`,
`getPlayQueue`, `savePlayQueue`. Sorting types other than
`alphabeticalByName`, `alphabeticalByArtist`, `random` and `byYear` fall back to artist order.

Known gaps to pick up deliberately:

- Metadata editing: `PATCH /api/v1/library/tracks/{id}` updates title/artist/album/year/genre/
  track/disc and sets `metadata_locked` (migration 0015); the scanner keeps those values on
  rescans while still refreshing size/hash/fingerprint. The UI exposes it in the track action
  menu.
- Lyrics: LRCLIB `/api/get` can return the wrong language when several editions share title/album/
  duration (e.g. an Italian and a Spanish recording). The user can now search LRCLIB candidates
  (`.../lyrics/search`), pick one, write their own lyrics, or return to the automatic match; the
  override lives in `track_lyrics` (migration 0016) and wins over the automatic result.
- Library maintenance exists now: tracks, albums and artists can be removed (`DELETE
  /api/v1/library/...`); by default the path is recorded in `library_exclusions` (migration 0014)
  so a rescan skips it, while `?delete_files=1` deletes the file from disk. Download history can be
  cleared (terminal wanted items only). The UI exposes this through per-row action menus and a
  maintenance card on album/artist pages. There is still no bulk selection, no exclusions manager,
  no metadata editing and no volume or queue persistence.
- The server looks for a new version 10 seconds after starting, every hour, and when an
  administrator opens a page more than five minutes after the last look.
- Downloads store the record's sleeve instead of the video picture (catalogue address, else a Deezer
  match by artist and record or title, ignoring accents, reissue notes and video wording, else a square
  crop, which a later repair looks up again). `POST /api/v1/maintenance/covers/repair` applies it to files
  already in the library in the background (`GET` reports progress): downloaded files with a picture
  that is not square, others only with a 16:9 one. The same repair then joins the records that were split into one album per
  guest: albums with the same title and the very same embedded picture get one `album_artist` (the one the
  catalogue gave, else the artist with most songs, else `Various Artists`). Files stay where they are, and
  songs edited by hand are left alone. Each file is rewritten through a checked copy.
- Library artists have their own photo, served by `GET /api/v1/library/artists/{id}/image` to the web
  and the Android app: an `artist.jpg`/`png`/`webp` in a folder named like the artist, else one looked
  up in Deezer by exact name and cached with the covers (a miss is remembered for seven days). Without
  one the clients draw the initial, never a record cover. OpenSubsonic does not serve them yet.
  `/podcasts` searches the iTunes podcast directory (no key) and can
  subscribe to a result's feed.
- Track IDs survive rescans, metadata changes and a file move/rename when the same bytes appear at
  the new path (`tracks.content_hash`, SHA-256). Existing rows are hashed lazily by the first scan;
  duplicate copies that coexist still get distinct IDs. A perceptual fingerprint (Chromaprint) is
  stored when `fpcalc` is on `PATH` (`internal/library.Fingerprinter`, `tracks.fingerprint`,
  migration 0013); AcoustID lookup (matching to MusicBrainz recordings) still needs an API key.
- Cover art is cached on disk under `<data-dir>/covers` as the embedded bytes/content type. With a
  `size` (also in OpenSubsonic), JPEG, PNG and GIF covers are reduced to 100, 200, 400 or 800 pixels
  and that copy is cached too; other formats are served as they are. Cache entries accumulate per content hash and can be
  cleared from `/maintenance`; they are not pruned automatically.
  Albums without embedded art fall back to a Deezer cover redirect (best-effort, cached by the
  browser), so an offline library still shows its placeholders.
- Scan status is persisted in settings and survives restarts; a run interrupted by a restart is
  shown as `failed`. A full rescan is cheap because unchanged files are skipped by size + mtime.
- Scanning inspects and hashes changed files through a small worker pool (up to 8 workers), while
  catalogue writes stay sequential; a large first scan is now CPU/IO bound, not single-file bound.
- First-party auth is local and coarse: admin/listener roles; password change invalidates the
  user's sessions; login and signed-in password checks are throttled in-process (5 failures/15 min
  per username and IP, 5 min block). Sessions can be listed and other sessions revoked from `/access`; still no
  password-reset/email flow, OAuth or distributed rate limit. TOTP two-factor auth is implemented
  (enable/confirm/disable from `/access`, required code at login). API tokens are Bearer and
  revoked individually; passkeys are optional. The first-admin setup is
  open until a user exists (bind loopback!). OpenSubsonic
  uses one credential per device, plus its separate single account.
- Acquisition sources: YouTube/YouTube Music manual search plus SoundCloud search fallback;
  individual yt-dlp-supported URLs (SoundCloud, Bandcamp, archive.org, ...) resolve directly.
  Downloads embed the thumbnail (`--embed-thumbnail`), so new acquisitions carry cover art.
  Playlist/Spotify links, MusicBrainz resolution *into acquisition tagging*, quality selection and
  re-tagging upgrades are not implemented yet (MusicBrainz identity for the catalogue and artist
  pages is implemented).
- The Deezer catalogue is relevance-ranked and paginates its full artist discography; catalog
  results are not matched against the local library yet ("In library" is not shown). Raw remote
  provider results (YouTube Music/YouTube/SoundCloud) stay in provider order without the
  acquisition score filter; YouTube Music uses full metadata search and can take up to a minute
  (the API times out at 90 s and the UI says so). Only Deezer's 30-second previews play in the
  catalogue pages — full audio requires requesting/downloading a Wanted item. The compilation
  flag is a multi-artist heuristic, not a tag-based release type. Genre is a single tag string
  (no multi-genre splitting); year/genre filters apply in `/library` and in local `/search`
  results, not in remote sources. There is no album-level genre index/display.
- One acquisition job runs at a time; providers are sequential and not configurable from the UI.
  Overlapping scan + acquisition work is safe (SQLite serializes writers) but not optimized.
- Downloads are converted/remuxed to AAC `.m4a` at yt-dlp's available quality; there is no
  format/bitrate picker and no lossless guarantee.
- Toolchain management is initial: only yt-dlp and QuickJS-ng are managed; ffmpeg/ffprobe remain
  the system baseline. "Recommended" is a pair of per-tool versions validated together, not one
  atomic toolchain lock; pin is per tool. A scheduled auto-update (startup + every 24 h) can be
  enabled from Herramientas; it checks, installs and activates the latest version of every tool
  that is not pinned.
  Smoke tests check the version command only, not a real extraction; SHA-256 comes from the GitHub
  release asset digest (no detached-signature verification). Deno is not managed, old versions are
  pruned to the newest five plus the ones in use. Without a managed version the server falls back to `PATH`; managed
  binaries need an executable mount (no `noexec`).
- Retry backoff is 15 s ×2 per failure (capped at 5 min) with 3 attempts. Manual Retry resets
  attempts. Cancel is best-effort against a running process group.
- Wanted metadata from a manual search is enriched with the chosen candidate's artist/album/duration
  when missing; title stays what the user typed.
- Podcasts: RSS 2.0 only (Atom and authenticated/private feeds are unsupported);
  downloads run one at a time; auto-download is per subscription and refreshes on a 15-minute
  ticker (or manual refresh); progress is polled once per second (no SSE); subscriptions can be
  deleted when no episode is active (imported
  tracks stay in the library); downloaded episodes look like ordinary library tracks whose
  artist and album are the podcast title; artwork ingestion, chapters and playback-speed memory
  are not implemented.
- Podcast feed and enclosure URLs are user-supplied and fetched by the server. The SSRF guard
  blocks non-public destinations by default (including redirects) and can be relaxed with
  `AUDIOFONYX_ALLOW_PRIVATE_FEED_HOSTS`; DNS rebinding after the address check is not fully
  eliminated. The first-party API is always protected, also before the first user exists.
- Collections: playlists support append/remove, explicit up/down reorder and M3U export (no
  drag-and-drop or custom playlist picture; the list cards show covers of its albums); the song
  table filters by title, artist or album. Favorites can star/unstar tracks, albums and artists
  from the UI; listen history can be cleared from `/collection` but not exported or integrated
  with Last.fm.
- Maintenance: backups are SQLite snapshots of the database only (music files are not included);
  each exposes a SHA-256 and only the newest 20 are kept. Scheduling is optional per interval
  (6/12/24/168 h choices) and checks the newest snapshot age. Restore is staged from the UI:
  verify integrity, schedule a snapshot and apply it on the next start (a `pre-restore-*.db`
  safety copy is kept). The storage report shows DB file sizes, filesystem free space and
  per-folder library usage.
- Docker is documented but its image build was not exercised in this environment (no Docker
  daemon); the host `make build` and embedded-binary smoke are what were tested.

## Milestones

### 0 — Foundation (done)

- Go server, config, structured logs, graceful shutdown.
- SQLite with embedded migrations, health and system-info endpoints.
- Embedded SvelteKit SPA with design tokens, dashboard, navigation and route placeholders.
- Tests, lint, CI, Dockerfile, compose example, architecture and ADRs.

### 1 — A library that exists (done; see gaps above)

- Settings: automatic music and podcast folders, which user folders with a chosen kind can replace; persisted in `settings`.
- Scan: walk folders, read tags, upsert tracks/albums/artists, stable internal IDs; report progress.
- Browse and search (SQLite FTS5); cover thumbnails on disk.
- Serve audio with Range requests and correct content types.
- A minimal OpenSubsonic surface: ping auth, get artists/album list, get album, search, stream, cover art.
- Imported local files and a basic player page.

### 2 — The acquisition spine (done; see gaps above)

- Wanted items from a pasted link or search.
- Metadata resolution as a separate stage.
- Provider chain abstraction; first audio provider through `yt-dlp`.
- Candidate scoring with persisted reasons and explicit version checks.
- Durable job state machine, attempts, cancel, retry with backoff, process cleanup.
- `ffprobe` verification; tagging; atomic import with provenance.
- SSE job progress and the `/downloads` UI.

### 3 — Toolchain manager (implemented; see gaps above)

- `/data/tools/<name>/<version>/` layout, manifests with SHA-256, active pointers.
- Recommended yt-dlp + QuickJS-ng pair validated together per build; ffmpeg/ffprobe baseline stays external.
- UI for installed versions, latest check, pin/unpin, activate, rollback, smoke probes and health.
- Startup `doctor` check and structured diagnostics (plus on-demand doctor report).
- QuickJS-ng managed as the runtime; Deno/system fallback is not managed.

### 4 — Beyond the spine (implemented core; see gaps above)

- Podcasts via RSS (no provider dependency), with progress and episode downloads. **(implemented)**
- More audio providers (SoundCloud, Bandcamp, archive.org…) via the same adapter contract.
  **(SoundCloud search + direct-URL provider labels)**
- Users, pairings/tokens, permissions, remote access guidance. **(implemented core)**
- OpenSubsonic completeness; playlist editing; likes; listen history. **(playlists, favorites and
  scrobble added; coverage still partial)**
- Backups, maintenance, storage reports. **(implemented manual version)**

## Later or explicitly out of scope

- Video, TV, books, chat, arcade, automation builder (the SoulSync surface we deliberately do not copy).
- DRM circumvention integrations (Tidal/Qobuz/Deezer account downloads). Metadata-only integrations are a separate decision.
- Synchronized multi-room playback, Chromecast, remote control: later, after the spine is solid.
- A native Android client with Android Auto: the first client is planned after a stable server API exists. OpenSubsonic gives us real clients to validate against meanwhile.

## Non-functional targets

- Server process idle: target < 80 MB RSS; steady state < 200 MB excluding external tools.
- With two concurrent jobs: target < 500–600 MB total.
- No audio bytes buffered wholly in memory.
- Jobs survive restart.
- Every user-facing error has a code and a sentence explaining what happened.
- Linux amd64 and arm64 are first-class targets; macOS arm64 is a development target.

These are targets to measure in a benchmark now that the library scanner exists; the job runner
will add its own memory budget.

## Open decisions

- **License** — MIT, recorded in ADR 0011.
- **Legal stance on providers** — implementation must not include DRM circumvention; whatever is allowed should be documented per provider. This is a product decision, not just a technical one.
- **RFC 9457 style problem details vs current error envelope** — revisit before the API surface grows.
- **Languages of the UI** — the interface has 20 languages. The translations have not been reviewed by native speakers, and some technical details of a failed download are still Spanish only.
- **Default port** — currently `127.0.0.1:8080`.

## Definition of done for any feature

- Tests cover its invariants, not only its happy path.
- Errors have codes and log context.
- No new dependency without a reason (and an ADR if it changes the architecture).
- Documentation describes the behaviour and its limits.
- The frontend route shows loading, empty, error and success states where relevant.
