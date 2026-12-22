# 0015 — One signed manifest for native release assets

- **Status:** Accepted; the manual draft review is superseded by [ADR 0019](0019-tag-driven-releases.md)
- **Date:** 2026-12-21

## Context

The first beta publishes nine files because the initial bootstrap, the
release manifest and compatibility checksums are separate. New installations,
managed updates and container builds should share one set of authenticated
Linux archives. Already installed beta.1 launchers accept the schema-1
manifest and exact two-entry USTAR archive, and cannot be changed in place
just to read a new package layout.

## Decision

Publish four assets: the AMD64 and ARM64 archives, the schema-1 JSON manifest
and its detached Ed25519 signature. Keep the existing archive names and the
two USTAR entries (`audiofonyx` and `LICENSE`). Embed the native launcher
inside the executable built for a release rather than adding a tar entry.

A fresh installer verifies the published version and channel, the signature,
the archive size and digest, and the archive layout before running the
authenticated executable to retrieve its launcher. The launcher independently
verifies the existing local download before installation. The public
installer may use the older signed bootstrap only for the already published
beta.1, never as a fallback on invalid signatures or downloads.

Existing beta.1 managed installations continue to use the signed schema-1
manifest and the same archive structure when applying a same-schema update.
The container workflow verifies the same files and copies the resulting
architecture-specific binaries without running the native launcher.

## Consequences

- Fresh installation, managed update and container packaging use a single
  signed record for the same two Linux packages.
- The already published beta.1 remains unchanged. Its detached files can
  continue to serve its documented offline installation path.
- Review a new release as a draft and exercise a fresh install and a managed
  beta.1 upgrade before making it available.
- Distribution remains Linux AMD64 and ARM64. The change does not add
  automatic upgrades to Docker deployments or a migration path for differing
  database schemas.

## Alternatives considered

- Adding a launcher file to the tar archive would break strictly validating
  beta.1 launchers.
- Removing release authentication or accepting unsigned fallbacks would
  change the installer trust model and was not adopted.
