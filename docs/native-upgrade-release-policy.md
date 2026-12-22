# Native upgrade release policy

> **Superseded by [ADR 0021](adr/0021-single-binary-service.md).** The installer no longer uses
> what this describes. It is kept for servers that still run the launcher of beta 5 or
> earlier; running the installer once moves them to the current service.

A release is not ready when it only starts on a new database. Every supported
installed native version must have a verified, operator-understandable path to
the new version. Do not make a documented offline recovery command the normal
upgrade experience. Do not weaken existing signature, migration digest,
ownership or rollback checks to meet this goal.

## Maintain the installed-version matrix

Record the **official released** source version and signed executable,
OS/architecture, installation mode, actual root-owned launcher protocol,
embedded migration identity and known destination. Treat a current server with
an old host launcher as an independent combination. An online notice must
distinguish *available*, *verified*, *cannot apply with this launcher*, *queued*
and *running the exact target*. Never say download or queueing completed the
upgrade. The [operator compatibility matrix](../.doc/updates.md#published-native-beta-compatibility)
describes the already-published betas, not a future implementation.

An old binary cannot render a capability or run a launcher protocol it was
never shipped with. New release metadata or a new installer cannot enable that
old web button remotely. When a bootstrap is unavoidable, define a single
reviewed, authenticated administrator action that can detect the installed
mode and preserve data; make its availability and limits visible before a
user commits to the upgrade. A bridge release is valid only when both the
hop from the exact old version and the hop into the target work without
manual surgery. Document older unsupported or custom installs explicitly;
never guess their paths or permissions.

## Gates before each release

1. **Freeze the supported source set.** Test fresh install and every supported
   direct or documented bridge path, including the oldest supported native
   release, on each advertised architecture and relevant Linux/systemd
   installation mode. Proxmox LXC evidence is distinct from a full VM.
2. **Freeze the signed target and bootstrap.** Verify package architecture,
   publisher identity, source and manifest hashes, channel and target. An
   old updater must either reject the incompatible path before mutation or
   offer a verified bridge; do not rely on the candidate noticing after boot.
3. **Prove data and recovery.** Include real schema changes with synthetic
   user accounts, authentication, library/audio, playlists and queue state.
   Check independent backup integrity and retained matched binary/database.
   Rehearse interrupted switch, stale/invalid signature, disk exhaustion,
   explicit rollback and second restart. Never restore an old snapshot over
   newer writes without explicit operator consent.
4. **Verify the operator flow.** Rehearse the normal browser path and any
   single-action bootstrap against the exact released baseline and signed
   candidate. Check default/no-privilege behavior, consent and authentication,
   visible progress, reachable version, and actionable failure with no
   repeated application. Keep container updates on the host; validate their
   data migration separately.
5. **Block publication on an unsupported upgrade.** If the supported matrix
   has a gap, ship and verify a compatible bridge first, or defer the
   schema-changing release. Keep the offline runbook as recovery rather than
   advertising it as a seamless upgrade. Record test scope, release hashes and
   any explicitly approved exclusions before the release is exposed.

The existing [Debian rehearsal](native-schema-debian13-verification.md) and
[beta 3 signed upgrade rehearsal](beta3-rehearsal-evidence.md) cover particular
combinations. They do not establish an automatically applied update from the
original beta 2 launcher. No production host access is needed to validate
these gates.
