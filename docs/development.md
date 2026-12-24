# Development

## Requirements

- Go **1.27+**
- Node.js **22.17+** and npm (the scaffold is tested with Node 26)
- `make`, `git`
- For the library: `ffprobe` fills duration/codec fields. Acquisition needs `ffmpeg` and `ffprobe`
  on `PATH`. `yt-dlp` standalone and QuickJS-ng are managed from **Herramientas** and live under
  `<data-dir>/tools`; without an active managed version the server falls back to `PATH`. Tested
  pair: yt-dlp 2026.12.12 + QuickJS-ng v0.18.0. The startup doctor logs missing tools.

The repository does not require Docker, Python or a database server to run tests.

## First run

```bash
git clone <repository-url> audiofonyx
cd audiofonyx
make setup        # cd web && npm ci
make run          # builds web -> copies it into Go -> builds -> executes
```

Open <http://127.0.0.1:8080>. Stop with Ctrl+C; the server shuts down gracefully and closes SQLite.

## Everyday commands

| Command | Purpose |
| --- | --- |
| `make dev` | Go server + Vite dev server together (`scripts/dev.sh`); open the Vite URL it prints (default `:5173`) |
| `make dev-server` | Only the Go server on `:8080` |
| `make dev-web` | Only Vite; `/api` is proxied to `127.0.0.1:8080` |
| `make build` | `web-build` then a static binary at `bin/audiofonyx` |
| `make test` | `go test` + frontend tests + `svelte-check` |
| `make lint` | gofmt check + `go vet` + Prettier check + ESLint |
| `make fmt` | `gofmt -w` + `npm run format` |
| `make tidy` | `go mod tidy` |
| `make clean` | Removes build output and restores the embed placeholder |

The first Make invocation may run `npm ci` because `web/node_modules` is a target. That is expected.

## Configuration

The Go process reads the environment directly. It does **not** load `.env` itself; Docker Compose reads `.env` for interpolation. For a local shell, export the variables or copy them into your shell profile.

| Variable | Default | Meaning |
| --- | --- | --- |
| `AUDIOFONYX_HTTP_ADDR` | `127.0.0.1:8080` | HTTP listen address (flags: `--addr`) |
| `AUDIOFONYX_DATA_DIR` | `./data` | SQLite database, secret key, staging, managed tools, backups and cached covers (flag: `--data-dir`) |
| `AUDIOFONYX_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` (flag: `--log-level`) |
| `AUDIOFONYX_ALLOW_PRIVATE_FEED_HOSTS` | `false` | allow podcast feeds/enclosures on loopback/private networks (SSRF risk; true/false) |

The server prints a JSON-ish structured log through `slog`'s text handler to stderr. Flags override environment values; `--version` prints the build identity.

On first start the server also creates `<data-dir>/secret.key` (32 random bytes, mode 0600). It
encrypts stored credentials — currently the single OpenSubsonic password. Back it up together with
the database; losing it only makes those stored credentials unreadable. `secret.key` must never be
committed. Library folders are managed from **Administración del servidor → Carpetas** in the UI and persisted in the `settings`
table; the OpenSubsonic account is managed in **Ajustes**.

There is no seeded first-party account. Open `/login` to create the first admin; until then
anyone who can reach the port can do it, so do not expose it before that setup. `/api` always
needs a browser session or a Bearer token, also with zero users (it answers 401), except
health/system, auth status/setup/login/logout and passkey sign-in; `/rest` keeps its separate
OpenSubsonic credentials. Backups live in `<data-dir>/backups` and only cover SQLite.

## Repository rules

### Backend

- Module path: `github.com/kiwinho/audiofonyx`. Change it when the canonical home is decided.
- `cmd/audiofonyx` is a thin CLI; wiring belongs in `internal/app`.
- Packages under `internal/` must not import `internal/httpapi` or `internal/webui`; transport depends on the domain, never the reverse.
- Use the standard library first. New dependencies need a sentence in the PR explaining the alternative considered.
- SQL migrations: `internal/database/migrations/<version>_<description>.sql`. Never edit an applied migration; add a new one.
- The API's error envelope is `{"error":{"code":"snake_case","message":"human sentence"}}`. Every response has `X-Request-ID` and JSON responses use `Cache-Control: no-store`.
- Run tests with explicit package paths:

```bash
go test ./cmd/... ./internal/...
go vet ./cmd/... ./internal/...
```

`go test ./...` also walks `web/node_modules` (some npm packages ship Go files). Do not use it here.

### Frontend

- SvelteKit **3** uses **`#lib/...`** subpath imports, declared in `web/package.json`; `$lib` no longer exists.
- TypeScript modules imported through `#lib` need an explicit `.js` extension (`#lib/navigation.js`), while components keep `.svelte` (`#lib/components/Sidebar.svelte`).
- Svelte 5 **runes** are forced for project files. Use `$props()`, `$state()`, `$derived()`.
- The root layout sets `ssr = false` and `prerender = false`; this is an SPA served by Go. Do not add server endpoints, server `load` functions, or Node-only APIs.
- All internal navigation uses `resolve()` from `$app/paths` (enforced by `svelte/no-navigation-without-resolve`), and the ESLint Svelte rules are errors.
- Design tokens are CSS custom properties in `web/src/routes/layout.css` mapped to Tailwind colours through `@theme inline`. Do not scatter hex values in components.
- `npm run verify` runs `check`, `lint`, `test` and `build`. Use it before a PR.
- UI copy lives in `web/src/lib/locales/`, one JSON file for each of the 20 languages. A new key goes into all of them, with the same placeholders; Russian, Polish and Arabic add `#few`, and Arabic `#two`, to the plural of a count. Every error code sent by the server needs an `apiError.<code>` key. `locales.test.ts` and `messages-errors.test.ts` check this. Code identifiers, comments and docs are English.

### The web embed

`web/build/` is generated by Vite. `make web-build` copies it to `internal/webui/dist/`. That directory is generated and gitignored except for `.gitkeep`. Never edit generated files there; run the build again.

Before the web build exists the Go server still compiles and runs: the SPA handler returns a clear 503 and the API still works. The binary built by `make build` must include the web build.

### Tests

- Go tests live beside the code (`*_test.go`), use `t.Parallel()` where safe, and use `t.TempDir()` for files.
- Frontend unit tests use Vitest (`*.test.ts`) and run in the `server` project environment (Node) unless configured otherwise. The API client is already covered.
- Add tests with every bug fix. For database changes, test migration rollback/consistency where practical.
- CI (`.github/workflows/ci.yml`) runs frontend checks, Go checks and a `bundle` job that builds the embedded binary and smoke-tests the served SPA.

### Common tasks

**Add an API endpoint** — add a handler in `internal/httpapi`, register it in `New`, wrap it with `getOnly` or an equivalent method guard, return the error envelope on failure, add a table-driven test with `httptest`, then add the typed client function in `web/src/lib/api/client.ts`.

**Add a migration** — create `internal/database/migrations/0002_name.sql`. The migrator picks it up at startup and in tests. Extend `database_test.go` to assert the new invariant.

**Add a frontend route** — `web/src/routes/<name>/+page.svelte`; add a nav item in `web/src/lib/navigation.ts` only if it belongs in the primary navigation. Use `resolve()` for links. Verify `npm run check && npm run lint`.

**Update docs** — architecture decisions go to `docs/adr/`; how-to knowledge goes here. If the code and docs disagree, fix one before merging.

## Build metadata

`make build` injects `Version`, `Commit` and `Date` with `-ldflags` into `internal/buildinfo`. A local `go build ./cmd/audiofonyx` reports `dev`. `audiofonyx --version` prints the identity; `/api/v1/system/info` returns it as JSON.

## Docker

```bash
docker compose up -d --build
```

The Dockerfile is multi-stage (Node web build → Go static build → Debian runtime with ffmpeg/ffprobe, non-root user). `yt-dlp` and QuickJS-ng are not baked into the image: install them from **Herramientas** after first start (they land in the data volume at `tools/`) or put them on `PATH`. Ensure the volume is not mounted `noexec`. Docker was not available in the initial environment, so the container build is untested there; CI and local checks cover the same source builds.

### Browser sessions behind HTTPS termination

Nothing has to be configured to sign in through a reverse proxy or a tunnel. The session
cookie is `Secure` when the connection, or the first `X-Forwarded-Proto`, is HTTPS. The
same-origin check accepts a rewritten `Host` when `X-Forwarded-Host` names the address
the browser opened. `AUDIOFONYX_TRUST_PROXY` and `AUDIOFONYX_TRUST_PROXY_HOPS` only decide
which entry of `X-Forwarded-For`, counted from the right, is the visitor that failed
sign-ins are counted against. See [ADR 0021](adr/0021-single-binary-service.md).

### Restoring a backup

A restore scheduled in the web interface is applied on restart. Audiofonyx
backs up the current database before replacing it. The restored copy retains
its accounts, passwords, API tokens and collections; all browser sessions
need to sign in again. The selected backup file is left unchanged. This
automatic logout does not apply when replacing the database manually.

### Verified native release staging

The server administration page checks the official Audiofonyx releases:
stables always, and betas if the preference is on. Set `AUDIOFONYX_UPDATE_PUBLIC_KEY` to the project release signing
public key (32 bytes in hex), from an independently trusted source; the key
is not downloaded from the release. By default this is a release notice,
including in Docker. The container images carry the official key and use
notice-only mode. Docker images must be updated externally.

On a supported native Linux host, opt in with `AUDIOFONYX_UPDATE_MODE=native`
to prepare a verified release bundle. On success
`$AUDIOFONYX_DATA_DIR/updates/<tag>/` contains the exact signed manifest,
its detached signature, and the verified platform archive. Staging replaces nothing.

`AUDIOFONYX_UPDATE_SELF=1`, set by the Linux service, lets the server install what it
staged (`internal/updater/install.go`): it runs the new binary with `--version`, copies
the database, keeps the current binary as `.old`, renames the new one over it and
executes it in the same process. The service account has to own the folder of the
binary. It is off by default and unavailable in containers.

Servers that still run the launcher of beta 5 or earlier set
`AUDIOFONYX_UPDATE_MANAGED_APPLY=1` instead, and the server only leaves it a request in
`updates/apply-pending.json`. That protocol is kept for them; new installations do not
use it.

Synchronous staging may require a proxy response timeout above the 90-second
operation budget. If a browser loses the response, repeat staging to reverify
already prepared files; an interrupted apply request can be checked by the
pending status after reloading the administration page.
