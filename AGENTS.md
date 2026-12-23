# Audiofonyx agent guide

Read these first, in this order:

1. `README.md`
2. `docs/architecture.md`
3. `docs/scope.md`
4. `docs/development.md`
5. relevant ADRs in `docs/adr/`

## What this project is

Self-hosted, music-first server. Go + SQLite + embedded SvelteKit SPA. External tools are versioned dependencies; yt-dlp and QuickJS-ng are managed from `/tools`. One binary, small footprint. The current tree implements the **v1 scope**: local library (IDs survive a move via content hash), acquisition, toolchain, RSS podcasts, collections, first-party access control and maintenance — with the known gaps listed in `docs/scope.md`. Do not describe OAuth, full OpenSubsonic coverage or perceptual fingerprints as implemented.

## Commands

```bash
cd web && npm run check     # svelte-check (must be 0 errors)
cd web && npm run lint      # prettier --check + eslint
cd web && npm run test      # vitest --run
cd web && npm run build     # static SPA build
go test ./cmd/... ./internal/...
go vet ./cmd/... ./internal/...
gofmt -l cmd internal
```

Never run `go test ./...` in this repo: it walks `web/node_modules` and finds unrelated Go packages. The Makefile already uses explicit package paths.

`make web-build` builds the SPA and copies it into `internal/webui/dist/`. That directory is generated; only `.gitkeep` is tracked. Run `make build` to verify the real embedded binary.

Releases: read `docs/releasing.md`. Pushing a `v*` tag publishes, so never push one without the maintainer's explicit request. Commit subjects use `feat:`, `fix:`, `remove:`, `docs:`, `test:`, `ci:` or `chore:`, because the notes are built from them.

## Hard rules

- **Frontend:** Svelte 5 runes; SvelteKit 3; `#lib/...` imports (not `$lib`); `.js` extension for TypeScript modules via `#lib`; `resolve()` for every internal `href`; no SSR or server-only APIs; no Node runtime in production.
- **Backend:** Go 1.27+, `CGO_ENABLED=0`; SQLite via `modernc.org/sqlite`; migrations immutable once applied; transport (`httpapi`, `webui`) must not be imported by domain packages; error envelope `{"error":{"code","message"}}`.
- **Design:** use tokens from `web/src/routes/layout.css`; do not hard-code hex colours in components. Write project code, comments, documentation, and Git commit messages in English. Every UI string exists in the 20 files of `web/src/lib/locales/` (tests check it). Use Spanish for user conversations and visual QA. Read `docs/design.md` before changing visual UI.
- **Dependencies:** justify a new dependency. Architecture-changing decisions need an ADR (copy `docs/adr/0000-template.md`).
- **State:** local library and the initial acquisition spine are real (folders, scan, search,
  album, player, minimal OpenSubsonic, settings; wishlist, scored candidates, durable queue,
  retries/cancel, SSE, import with provenance). The toolchain manager is real for yt-dlp and
  QuickJS-ng (installed versions, SHA-256 manifests, active/pin/previous, update check, rollback,
  doctor); ffmpeg/ffprobe remain the system baseline; tool updates are manual or opt-in every 24 h. Podcasts
  support RSS subscriptions and direct episode downloads into the library. Collections
  (playlists, favorites, history), first-party users/sessions/Bearer tokens, TOTP two-factor access, passkeys and manual or
  scheduled SQLite backups/maintenance are real. Remaining gaps include OAuth,
  full OpenSubsonic coverage and perceptual fingerprints. Auth has password change and
  in-process login throttling; backups have checksums and keep the newest 20.
- **Secrets/state:** never commit `/data`, `.env`, `web/node_modules`, `web/build`, `web/.svelte-kit` or generated `internal/webui/dist/*`.
- **Licensing:** MIT (see `LICENSE` / ADR 0011). Do not copy code from SoulSync, Downtify or other projects; use their docs/ideas only. Keep the copyright/permission notice intact.

## Verification before claiming done

Run the checks relevant to your change, and for a full backend+frontend change:

```bash
make fmt
make test
make lint
make build
```

Then start the built server (`./bin/audiofonyx` with a temporary `AUDIOFONYX_DATA_DIR`/`AUDIOFONYX_HTTP_ADDR`) and curl `/healthz`, `/api/v1/system/info` and `/` (the SPA must contain `Audiofonyx`). Report exactly which checks ran and which did not.

Keep diffs focused. If behaviour and docs disagree, fix them together.
