# 0014 — Distribution decisions from the Lastboard review

- **Status:** Accepted for the beta implementation
- **Date:** 2026-12-21

The native service decision is superseded by [ADR 0016](0016-native-systemd-service.md).

## Reference inspected

The comparison uses Lastboard **v1.12.1**, commit
`d5a1ec67040c0148e0e09c4759303334b027a1ea`. This is a design reference, not
a source-code dependency.

| Official reference | Observed behavior | Audiofonyx decision |
| --- | --- | --- |
| [Linux installer](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/install.sh) | Selects a release channel and architecture, authenticates the checksum manifest, probes the downloaded binary, preserves a database copy and manages a systemd service. | Keep one Bash entry point, numeric beta discovery, independently pinned signature verification, archive and architecture checks, and a health/version probe. The beta installer stays unprivileged and does not install a system-wide service or change the firewall. |
| [Compose](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/docker-compose.yml) | Uses a prebuilt registry image, a persistent volume and an ordinary published HTTP port. | Public Compose uses an image, ordinary port mapping and a separate data volume. Audiofonyx does not mount the Docker socket, and no broad trust-proxy switch or root fallback is needed. Complete setup on a trusted network first. |
| [Release workflow](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/.forgejo/workflows/release.yml) and [Dockerfile](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/Dockerfile) | Builds and signs each native architecture once, then copies the same executables into the multi-architecture image. Stable, beta and release candidates have separate moving tags. | Build AMD64 and ARM64 once. Container packaging consumes the authenticated binaries from the published release and cannot rebuild or silently substitute them. The current pipeline signs beta releases only; a beta must not move stable `latest`. |
| [CI](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/.forgejo/workflows/ci.yml), [pruning](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/.forgejo/workflows/prune-releases.yml) and [site rebuild](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/.forgejo/workflows/site-rebuild.yml) | Separate checks from post-release upkeep. | Keep CI separate. Do not copy automatic pruning or site deployment: neither is needed for a first release and both create unrelated external side effects. |
| [Updater](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/internal/web/api/update.go), [install transaction](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/internal/web/api/update_install.go) and [update dialog](https://git.codigosh.com/CodigoSH/Lastboard/src/tag/v1.12.1/web/src/components/ui/UpdateModal/UpdateModal.ts) | Administrator-only verified native update, backup before replacing the program, progress from real events and a restart check. Containers receive a notice instead of native activation. | Show only observable progress. A queued request is not a successful install: confirm the exact requested version after restart. Managed Debian beta activation is restricted to identical migrations, preserves the executable and SQLite snapshot, and never restores the old database over new writes automatically. Containers keep external updates only. |

## Publication and trust boundaries

Lastboard manages publication on its own Forgejo infrastructure. Audiofonyx keeps
the owner's explicit approval gates: no push, tag creation, draft publication or
container push is implied by a local validation. Standard GitHub Actions runners
are sufficient. The published package must not require a GitHub access token from
users. Preparing a workflow is not evidence that the remote registry or the
official release signing key has been configured.

The official publisher key must be pinned before public installations are
enabled. No unsigned fallback, disabled TLS verification or key learned from
the same untrusted payload. Review trust-key rotation and schema-changing
upgrades separately before promising a stable release.
