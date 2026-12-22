## Audiofonyx 0.1.0 Beta 4

This beta makes native upgrade choices explicit, adds inbox cleanup, and records
where time goes during a music download.

### Added

- Dismiss one notification or clear your own inbox without changing the related
  request, another account's inbox or the administrator's pending queue.
- New acquisition history records time spent queued, checking tools, finding a
  provider result, downloading, verifying and importing. These are diagnostics,
  not a change to download speed, provider ordering or retry behavior.

### Changed

- After verifying a native package, the updater now checks schema compatibility
  before offering an install action. A queued request is still not an installed
  update: wait for the exact new version after restart.
- Supported systemd installations have a separate, explicit schema maintenance
  command with planned downtime, a verified backup and a retained recovery
  record. Ordinary installation and repair continue to reject schema changes.

### Upgrading from an earlier beta

Beta 4 uses database schema 33. The default web launcher in Betas 1, 2 and 3
cannot apply this schema change. Do not retry with ordinary reinstall or use
the same database with two running servers. Back up the database, settings,
keys and media separately, then follow the
[native maintenance runbook](docs/native-schema-maintenance.md) for a direct
upgrade from an eligible managed installation. Unmanaged or unverifiable
installations must be reviewed before modifying their data.

A compatible Beta 3 installation with the experimental schema supervisor
already enabled may offer the separate schema migration action. The option
remains off by default, requires explicit confirmation and administrator
reauthentication, and is not retroactively added to older launchers. Docker
and Docker Compose updates remain manual from the host.

Use these instructions only with officially published signed release assets.
Local rehearsal packages and their test key are not for deployment.
