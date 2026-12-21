# 0004 — Versioned external toolchain

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

Media acquisition depends on programs that change faster than the server: yt-dlp deals with a hostile, changing platform; ffmpeg is large and stable; yt-dlp since version 2025.11.12 also needs an external JavaScript runtime and `yt-dlp-ejs` for full YouTube support. Two bad options are common: bundle everything into the binary and ship a release for every YouTube change, or silently depend on whatever is installed in `/usr/bin`.

## Decision

Media tools are **external, versioned processes**, managed by an Audiofonyx toolchain subsystem (initial implementation: managed yt-dlp + QuickJS-ng; see the implementation update below):

- `yt-dlp` standalone build: download/search/external extraction.
- JavaScript runtime: **QuickJS-ng by default if validation passes**, Deno as the recommended fallback. Both are supported by yt-dlp-ejs; Bun is marked deprecated there and is not chosen.
- `ffmpeg` + `ffprobe`: media inspection, conversion, loudness, optional metadata remux.
- optional `fpcalc` (Chromaprint) for fingerprinting.

Tools live in `/data/tools/<name>/<version>/...`. A toolchain record pins concrete versions **and** hashes together; activating a version is an atomic pointer flip in SQLite. Downloads come from allowlisted upstream URLs, are hash-verified, smoke-tested, and previous versions are retained for rollback. Running jobs keep the version path they started with. The server binary itself never self-updates.

The default toolchain for a release is "recommended"; users can choose latest stable at their own risk, or pin a known-good toolchain. Pinned state stays visible in the UI.

## Consequences

- Positive: updates stop being app releases; rollbacks are one click; each job can record exactly which tools produced a file; the server binary stays small and independent of Python.
- Negative: a managed tool directory must be executable (watch `noexec` mounts in containers); download/verification code is security-sensitive; yt-dlp & runtime have to be versioned as a coupled toolchain.
- At the time of this ADR the tool manager was not implemented. The initial implementation landed on 2026-12-18; see the update below.

## Implementation update (2026-12-18)

Implemented:

- `internal/toolchain` installs and manages **yt-dlp** and **QuickJS-ng** from official GitHub releases. Versions live under `<data-dir>/tools/<name>/<version>/` with a `manifest.json` (asset, source URL, SHA-256, size, date, binary).
- The release asset is selected by OS/architecture; its SHA-256 comes from the GitHub release-asset digest. Downloads are host-allowlisted, capped and hashed while written; installs use a staging directory and a version-command smoke probe before the atomic rename.
- Active, pinned, previous, latest and last-checked pointers are rows in the `settings` table (`toolchain.*.<tool>`). `Install`, `CheckUpdates`, `Activate`, `Pin`, `Unpin`, `Rollback` and `Doctor` are exposed via `/api/v1/tools` and the **Herramientas** page.
- Pin blocks `Activate`/`Rollback`; `Pin` activates first; rollback swaps active and previous. Acquisition resolves the active binary on each command, and passes the managed QuickJS-ng path to yt-dlp as `--js-runtimes quickjs:<path>`, so updates take effect without restarting the server.
- Startup runs the local `doctor` (version probes only) and logs one structured entry per tool.

Not yet implemented: a single atomic multi-tool lockfile (the "recommended" pair and the pin are per tool); managed `ffmpeg`/`ffprobe` (still the system baseline); a managed Deno fallback; scheduled automatic updates (check is manual); detached-signature verification; pruning of old versions; and recording the exact tool versions on each acquisition job.

## Alternatives considered

- **Embed tools in the Go binary**: one file, but every yt-dlp change would need a full server build, bloat, and version pinning is impossible. Rejected.
- **Only ship tools in the container image**: reproducible but updating requires pulling a new image; no in-UI rollback. Accepted as the *baseline* fallback, not the whole answer.
- **Reimplement extraction in Go/Rust**: permanent maintenance against platform changes. Rejected.
- **Run the Python ecosystem directly**: loses the single-binary/low-memory goal. Rejected.
