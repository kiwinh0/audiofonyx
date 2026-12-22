# 0016 — Managed system service for native Audiofonyx

- **Status:** Accepted
- **Date:** 2026-12-21

Superseded by [ADR 0021](0021-single-binary-service.md).

The console-based first-administrator provisioning is superseded by [ADR 0017](0017-protected-browser-setup-and-tools.md).

## Context

The public Linux command needs to work from a Debian LXC root console and
configure Audiofonyx in the same operating model as the Lastboard reference
in [ADR 0014](0014-lastboard-distribution-reference.md). The personal beta
launcher requires a manual process and exposes only loopback.

## Decision

The sudo entry point creates a non-login account, installs verified Linux
releases, creates a systemd service, and verifies a running instance before
reporting success. Root-controlled configuration and launcher are under
/opt/audiofonyx. Application recovery generations are service-owned under
/opt/audiofonyx/native, and persistent data is under /var/lib/audiofonyx/data.
Earlier root-console installs are adopted in place to preserve their data.

A root console initializes the first administrator through an unprivileged
loopback server before the systemd service opens the LAN listener. Every
candidate and update still runs unprivileged, and the launcher independently
checks the signed release. The wrapper pins each new system installer module
by revision and SHA-256 so the already-published signed beta can use the
new service manager without recompiling or resigning it.

## Consequences

The service is enabled at boot and restarts on failure. CLI updates and repair
use the journal-aware same-schema snapshot transaction. Debian beta system
services also enable the existing managed web update protocol. Schema-changing
activation remains a separate migration procedure. Uninstall removes systemd
activation and the active executable while keeping the database, account and
recovery artifacts. Offline signed lab verification remains available only through the internal launcher with a private test prefix.
