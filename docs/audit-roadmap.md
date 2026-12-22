# Listening and client compatibility roadmap

This is an engineering plan, not a feature announcement. Local integration and tests do not change the published beta's capabilities; those remain in the [official documentation](../.doc/README.md). Develop against disposable data and record the precise revision and environment for every result. The [verification record](audit-validation.md) distinguishes passed local checks from pending deployment and device checks.

## Required delivery gates

1. **Keep music and podcasts separate.** Use explicit media types and source identities across scanning, import, search, collection membership, indexes, playback and history. Podcast episodes belong to feeds and must not become songs in the music catalog through rescans or migration. Keep existing music and episode identifiers stable. Hide unsupported invitations instead of exposing empty or broken entry points.
2. **Scope client access.** Use a separate revocable credential for each device and account. Third-party compatibility must authenticate into an explicit user identity, enforce permissions and account ownership server-side, and preserve supported protocol responses. First-party API tokens and legacy protocol credentials are distinct unless a documented, tested mapping explicitly links them. Never silently assign a legacy shared identity to a real user, put secrets in links or logs, or widen existing permissions on migration.
3. **Make paging consistent.** Order first, then paginate with a stable tie-breaker. Align list and search contracts between API and clients, including clear continuation and end-of-list signals. Account and query changes must cancel or discard stale results. Use a library larger than all historical caps.
4. **Preserve the player while improving layout.** Keep the compact and expanded player bound to one playback session. Check mobile overflow, queue access, scroll/focus restoration, keyboard and reduced motion. Opening, closing or navigating must not restart playback. Guided tours were intentionally removed; do not reintroduce them through first-run or empty-state changes.
5. **Define cross-device playback ownership.** Specify which device owns an active session and when another may resume. Sequence updates or use comparable revisions so late progress from an old device cannot overwrite a newer position. Never start, replace or transfer a queue without the intended user's action. Keep playback state scoped to user and typed media ID; specify cleanup and the effect of logout or revocation.

## Compatibility and optional work

- **Android and Android Auto:** coordinate the first-party API with the app roadmap. The car shares the Android media session; confirm it independently with DHU and a real supported phone/head unit.
- **Amperfy on iOS / CarPlay:** use the [upstream client](https://github.com/BLeeEZ/amperfy) as an OpenSubsonic interoperability reference, not as evidence of real-device compatibility. Check the actual methods used, then test on iPhone and CarPlay when available. This is not a commitment to an AudioFonyx iOS app, PWA CarPlay support, or any device not tested.
- Rich remote control, automatic session handoff and additional native platforms are optional. Keep them out of the acceptance gate unless explicitly selected.

## QA acceptance matrix

| Area | Required acceptance evidence |
| --- | --- |
| Types and migration | Mixed music/feed fixture, same titles across types, repeated scan, missing and reinstated files, favorites/playlists/history referencing existing IDs; no duplicates or cross-type leakage |
| Accounts and compatibility | Separate users and device credentials; read, scoped writes, revocation, negative role and cross-user checks, legacy compatibility without identity transfer; inspect logs for redaction |
| Pagination | Over 1,000 albums and songs, tied sort keys, search and browsing, first/last page and pagination after filter changes; no duplicate, skipped or leaked items |
| Web playback/layout | Real audio and seeking, compact/expanded player continuity, desktop and narrow/mobile layouts, access to queue, keyboard/focus, no resurrected tours |
| Session ownership | Two devices on one account plus a second account; pause/resume, stale progress, network loss and reconnect, explicit transfer and revocation; no unsolicited playback or cross-account state |
| Android and third-party clients | First-party token and protected playback; protocol fixture for client-specific operations; record emulator/DHU, physical Android/Auto, iPhone and CarPlay as separate results |
| Upgrade and rollback | Forward migration on a copy, validation and restart, failed update recovery, explicit restore using the pre-upgrade data and matching binary |

## Verified progress and remaining coverage

- Disposable server tests covered typed music/podcast isolation, scoped device
  credentials and pagination beyond historical caps. The server-side
  [compatibility audit](amperfy-compatibility.md) also tested the Amperfy v2.1.1
  playlist request format, not a physical Apple device.
- Browser QA verified continuous playback while switching between expanded and
  compact views at narrow layouts. This does not replace end-to-end testing on
  real mobile devices or under network interruptions.
- The [integrated block 4 checks](block4-server-evidence.md) cover guarded and
  explicit queue publication, duplicate occurrence identity, partial charts
  and seekable MP3 contracts. A copy restores paused state, does not stop the
  source and is not ownership transfer or background synchronization. Device
  disconnects, broader production use and actual projection remain separate.
- The [Debian 13 evidence](native-schema-debian13-verification.md) covers a
  pre-provisioned experimental schema supervisor and beta.2 offline recovery,
  not the new installer opt-in path or production deployment.

## Migration and release safety

Take a restorable SQLite snapshot and retain the prior binary or container image before a migration. Back up referenced media, config and any existing recovery material separately where required. Never run an older binary against a schema it cannot open; restore the compatible snapshot when reverting. The published beta.2 managed web updater uses `same-schema-v1`: a candidate must have the same embedded migration digest as the installed binary. A schema-changing beta cannot use that update path directly. The separate schema-aware supervisor prototype is off by default and has a [maintainer release gate](release-readiness-checklist.md). Do not weaken the digest check. Before releasing a schema-changing build, review the transition procedure and test a real backup, migration, restart, and rollback to the matching old binary and data. Validate identity isolation after migration and restore. Leave signing workflow permissions and published artifacts unchanged until release approval. Verify the signed manifest and exact release packages, use only public verification information in documentation, and never copy private signing material into a repo or probe. Desktop/browser, endpoint and client test evidence are not interchangeable.
