# Native schema supervisor, protocol v2 (maintainer experiment)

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

Future distribution may carry the launcher inside an already signed release
binary and extract it under the service account before an explicit
administrator-controlled install. That workflow is not part of this prototype.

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
An isolated ARM64 Debian 12 direct supervisor fixture used temporary signed
Linux packages and a root-owned zipapp to rehearse schema 31 to 32. The
production managed-web entry continued to reject Docker. This does not
verify deployment on Debian 13 systemd, browser-to-queue-to-restart
integration, or the real release signing/installation workflow. Keep those
as gates before exposing an active web control or documenting deployment for
end users.

## Experimental admin panel

On an authenticated administrator session, Server Updates offers a separate
schema-capable request only when the server reports migration capability and
the selected package has been staged and verified. This is not a detection
that the selected version requires migration. The existing managed request
remains separate. Confirm the current password and the authenticator code if
enabled, and acknowledge downtime, the independent backup and recovery
steps. A queued request is not installation; the panel confirms the exact
running version after restart. This is experimental and still disabled by
default. This description is not deployment or activation guidance.
