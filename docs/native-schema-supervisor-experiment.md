# Native schema supervisor, protocol v2 (maintainer experiment)

> **Superseded by [ADR 0021](adr/0021-single-binary-service.md).** The installer no longer uses
> what this describes. It is kept for servers that still run the launcher of beta 5 or
> earlier; running the installer once moves them to the current service.

This is not a supported upgrade path for a published release. The standard
installer, beta.2, and existing systemd launchers remain same-schema only.
Use the reviewed offline maintenance path for supported schema-changing
deployments. Existing release asset counts and package formats are unchanged.

## Trust and installation boundary

The normal launcher is root-owned, and an application request never modifies
it. A maintainer can build a deterministic experimental zipapp with
`scripts/prepare-schema-supervisor.py` from the exact reviewed local checkout.
The tool gives the zipapp's SHA-256; no standalone release asset is added.
Administrator installation of independently reviewed bytes and enablement in
the exact service's startup arguments are separate operations. The experimental
launcher refuses schema enablement when its archive or any ancestor is not
root-owned, is writable by other users, or uses symlinks. The upgraded app
continues to run unprivileged. Do not copy, install, or execute unsigned
launcher material received from the application or the network.

The distribution candidate provides a separate administrator-invoked
`--enable-schema-updates` operation on an existing compatible Debian installation.
It fetches only reviewed, pinned installer sources. It neither downloads a
new application release nor changes the database. It requires the unit to
match the installer-managed definition without local overrides, stops the
service, checks the installed release and migration identity under the service
account, and refuses queued or unfinished updates. It keeps the original
launcher and writes a separate root-owned schema archive. The root-owned
state blocks older and ordinary installers from overwriting an enabled
configuration. A previously stopped service remains stopped.

Running it again on an enabled installation, or running the ordinary install
command without options, replaces an earlier supervisor with
the reviewed one, after the same checks. If a check fails, the earlier supervisor
stays and the service starts again.

There is no automated downgrade command. If enablement stops after the
durable root configuration change, do not reinstall or revert the archive.
If the reviewed unit was written before an interrupted daemon reload,
stop any remaining old unit and rerun the same opt-in to register the exact
reviewed files. The retry leaves a stopped service stopped; start it only
after checking the installed state. Use the maintainer recovery procedure
if any migration may be pending. After the new service can accept requests,
the installer does not restore the old launcher automatically.
This path stays opt-in; fresh and ordinary installs keep protocol 1.

## Negotiation and recovery

Protocol 1 is unchanged. The application cannot queue protocol 2 unless
the installed supervisor advertised its explicit capability at startup.
A schema request requires an administrator's browser session, acknowledgement
of recovery implications, and password and two-factor authentication when
enabled. Media/device tokens do not qualify. Only the exact version and
protocol go into the existing private queue. An old supervisor rejects the
new request. A current application that understands the protocol is required.

The supervisor holds the installed launcher lock throughout. It rechecks
the signed version, channel, manifest, archive size, SHA-256 and executable
architecture before any activation. It rejects a candidate that rewrites
the digest of already-applied migrations, verifies an independent cloned
database migration, and probes the exact candidate on an isolated empty
database before replacing the stopped installation's files. Before serving,
it recovers a known interrupted switch to the retained old state. A
committed candidate is never rolled back automatically: it may already
have handled writes. After a confirmed successful boot, a later update can
archive the recovery record without deleting old data or executables.
Assisted, explicitly authorized rollback is still an offline operation.

Do not remove the opt-in flag, replace or downgrade the root-owned launcher,
or run an older root installer while the v2 transaction marker or an interrupted
schema maintenance journal is present. Older launchers (including beta.2) do
not recognize these files and must not be used to restart the service. In
particular, do not manually delete either file to force a restart. The current
ordinary and same-schema launch paths refuse to start while they are pending;
the same reviewed v2 launcher with opt-in enabled must recover its transaction.
If recovery fails, keep the service stopped and use the offline maintenance
procedure to inspect and explicitly recover or archive the transaction before
changing launchers. Never treat a committed transaction as safe to roll back
without first accounting for writes made after activation.

## Verification so far

Focused Go and Python tests exercise legacy negotiation, stale and unsafe
requests, an invalid signature, rewritten migration history, candidate
health failure, interrupted switching, and committed-write preservation.
An isolated ARM64 Debian 12 direct supervisor fixture rehearsed schema 31
to 32 and confirmed that the managed-web entry rejected Docker.

[The Debian 13 maintainer report](native-schema-debian13-verification.md)
records the subsequent browser-to-queue-to-systemd upgrade and restart with
the real schema 32 migration. The browser used a synthetic upstream and a
disposable signing key; the browser request, package verification, supervisor,
database changes and observed restart ran in a real Debian 13.8 ARM64 guest.
The same report records recovery after an injected process interruption
and an independent, offline beta.2 migration and rollback.

Official upstream delivery and signing, the exact default installer
paths and account, and real filesystem exhaustion still need release-stage
verification. The later browser TOTP rehearsal and scoped space-failure
fixtures are recorded separately. The [installer opt-in verification](native-schema-debian13-verification.md#installer-opt-in-and-distribution-scope)
used a unique systemd unit and locally served reviewed sources. The public
installer keeps protocol 2 off by default. The beta.2 web updater remains
same-schema only; a schema change from beta.2 requires the separate offline
maintenance procedure.

## Compatibility before queueing

New server builds evaluate the signed, staged package before offering a managed
apply. Staging returns `apply_readiness`: `same_schema`, `schema_migration`,
`schema_migration_required`, `schema_history_incompatible`, or
`compatibility_unavailable`. Older servers omit this field. A staged package
is not an accepted update, and the launcher is still the final authority.

The compatibility probe compares the installed migration digest to the
candidate's digest. It runs only the identity commands from a temporary
executable extracted from the exact digest-verified archive. When a trusted
v2 launcher is enabled, the candidate must also preserve the installed
migration prefix before the server will accept an explicit schema update.
A legacy same-schema request never queues a migration; an unavailable or
incompatible probe leaves the service running with no pending request.

This preflight does not retrofit an already installed older server. On a
legacy installation that has already queued an update, a missing terminal
result is unknown, not evidence that the update installed.
