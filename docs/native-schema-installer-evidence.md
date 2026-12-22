# Explicit schema installer rehearsal

The installer at `3d2bf02` was exercised on a disposable Debian 13 ARM64
virtual machine with real PID 1 systemd, a separate account, a unique
service unit, and private test data. The harness mapped only the fixture's
paths, account and lock; it did not touch the default installation. The
installer's CLI parser, seven pinned helper checks, signature verification,
unprivileged maintenance helper, persistent service barrier and real service
restart were used. Download inputs were supplied locally, not publicly fetched.

The fixture booted the official beta.2 binary with its tagged launcher on
schema 26, then used the official signed beta.3 native package. The installer
refused a fresh installation and refused to stop the existing service without
independent-backup confirmation. The explicit migration reached schema 32 and
the exact beta.3 version with the existing administrator; the ordinary launcher
did not change and the optional schema web supervisor was not installed.
A second migration was rejected while that recovery record was active.
Explicit finalization archived the accepted record and retained the previous
binary and database snapshot. The test service and database were removed.

Focused tests separately inject activation and startup-check failures to
verify that the installer leaves the service stopped behind the barrier and
does not automatically overwrite a database a newly started binary might
already have written. These fault tests are not a second VM interruption
rehearsal. This does not claim an automatic unmanaged beta.1 adoption,
AMD64 execution, real GitHub delivery of the new installer, or a later
schema-33 upgrade.
