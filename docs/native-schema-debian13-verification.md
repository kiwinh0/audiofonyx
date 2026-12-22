# Maintainer evidence: native schema changes on Debian 13

This report records isolated verification, not a supported deployment
procedure. Protocol 2 remains off by default. An installation with the beta.2
launcher still requires the separate offline maintenance procedure for a
schema change. It cannot perform this change through its web updater.

## Environment and inputs

- Debian 13.8 ARM64 virtual machine, systemd PID 1, OpenSSL 3.5.10, loopback
  HTTP only. No host files were mounted. All identities and media were
  disposable; no real server, official signing key or public release was used.
- Root owned the reviewed v2 launcher archive (SHA-256
  `b65d17a3c75f839b8e6136dd31190f04e458aac08df151072f2da0737fa2d639`)
  and the systemd unit; the service account was unprivileged. The fixture
  opted in explicitly with both managed apply and managed migrations.
- Browser source: `bf9552e` with its exact embedded web assets and a
  scratch-only Go transport that served the synthetic release list and
  locally stored signed bytes at the expected GitHub URLs. The transport
  rejected other outbound HTTP. The updater, signature and archive checks,
  browser authentication, queue, supervisor and service restart were real;
  network delivery from GitHub was not exercised.
- Candidate: `932b372e6ba4adc61254c627284494a2b7437dc0` with exact embedded
  web assets and real migration 0032 (playback queue occurrence). Test
  identity `v0.1.0-beta.999`. ARM64 executable SHA-256:
  `3f9a3738552ea2dd2eb1f87d0388ded18c88e87e90ea89c47e8ad68577178b0f`.
  USTAR package SHA-256:
  `909d2e8c8140b087c7a338fd08d1c6193a76bbf9983917e22b33a0edf8169124`.
  Its manifest used a disposable key. Only ARM64 was executed here.

## Browser upgrade and data retention

The browser on synthetic beta.3 exercised Check, Prepare verified download,
the separate schema-change confirmation, the backup/downtime acknowledgement,
and password reauthentication. The control was disabled before confirmation.
The UI first reported queued, not installed. When the exact new version
answered, it offered Reload Audiofonyx, and the authenticated browser still
showed the correct installed version after reload. TOTP was not enabled in
this fixture. An earlier API fixture verified no-acknowledgement and bad-password
rejection, and showed that a schema-1 request did not switch the database.

The first browser Stage attempt correctly rejected the fixture's pre-created
empty final stage directory. Removing just that empty test directory allowed
the updater to create and verify its own stage. No validation was relaxed.
Before activation a separately created consistent SQLite backup passed
`integrity_check` and contained schema 31 and the seeded playback row.
The migration reached schema 32 and preserved the duplicate track sequence,
revision 17, and 1234 ms playback position. The new `current_index` remained
NULL rather than guessing which repeated occurrence had been playing.

A subsequent explicit systemd restart served the same exact executable and
the database still passed `integrity_check`. The previous executable, release
identity and database backup matched the transaction's expected recovery
hashes, and the exact-version readiness receipt remained present.

## Interruption and beta.2 offline path

A separate scratch archive injected SIGKILL after the schema-32 database
replacement and before the binary switch. On the real systemd unit using
`KillMode=mixed`, the stopped fixture had no tracked service tasks, the
database had reached schema 32, the release identity still read beta.3, and
the journal said switching. Disabling the opt-in failed closed before the
HTTP listener started. Restoring the option with the same trusted fixture
archive recovered schema 31 and the old binary before HTTP reopened, and
preserved the archived recovery record. The clean browser test did not use
the fault-injected archive. No actual disk-exhaustion rehearsal was performed.

A third systemd unit ran the old beta.2/schema-26 launcher, verified the
persistent maintenance barrier blocks unattended startup, rejected an
incorrect signature without changing the database, and activated the same
signed `932b372` candidate offline. The old launcher booted the exact schema-32
binary. The pre-existing administrator and the exact HTTP 206 bytes of a
synthetic MP3 persisted. Explicit rollback restored beta.2/schema 26,
administrator login, and the same audio range. Finalization archived the
journal without deleting the retained database or executable. This was not
a demonstration of beta.2 web migration.

## Installer opt-in and distribution scope

The explicit supervisor opt-in source at `7380a8f` and installer
pin at `ba3c73e` were exercised in the same disposable Debian 13.8 guest
with a new, uniquely named systemd unit, a unique lock and installation
prefix, and a pre-existing, unprivileged QA service account. The test
used the actual installer entry and independently verified all seven
source bytes against the exact installer pin, with a scratch transport
serving them locally. To protect existing equipment, the harness mapped
the paths/account to the QA fixture, used a loopback-only listener, and
ran the unprivileged compatibility check against the fixture's paths.
It did not fetch public GitHub URLs, write the default unit or account,
or distribute an official signed release.

On the empty fixture, opt-in refused without creating service state.
On the existing compatible schema-31 beta, systemd stopped and
restarted the actual unit using the separate reviewed root-owned
archive. The original archive remained byte-for-byte unchanged. No
application release was fetched or replaced. Browser-style login still
worked and the authenticated status advertised migration capability.
An ordinary reinstall was rejected once opted in, and rerunning
opt-in on the stopped unit kept it stopped. The real Debian capability
check also refused a pending queue, a rollback SQLite sidecar, and an
unresolved journal without changing the database. Seven installer
decision tests also passed, covering simulated interruption before
systemd reload and refusing to resume if the old unit had been started.

No extra release asset was added. Fresh and ordinary installs still
use protocol 1 by default, and beta.2 still cannot use the web updater
for a schema change. There is deliberately no automatic downgrade.
Official GitHub delivery/signing, the exact production paths and
account, and real filesystem exhaustion still require release-stage
verification. Keep public activation guidance separate from this
fixture evidence. The transient QA unit and installation state were
removed after the test.
