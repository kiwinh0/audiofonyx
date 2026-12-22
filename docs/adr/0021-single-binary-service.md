# 0021 — One binary as the service, and no address to configure

- **Status:** Accepted
- **Date:** 2026-12-22

Supersedes [ADR 0016](0016-native-systemd-service.md), the setup code of
[ADR 0017](0017-protected-browser-setup-and-tools.md), the launcher in
[ADR 0020](0020-stable-managed-updates.md), and the proxy decision of
[ADR 0014](0014-lastboard-distribution-reference.md).

## Context

The Linux service ran a Python launcher that owned the releases, the updates and the
recovery. The installer was a second Python program that pinned the first one by
checksum. A release that changed the database could not be installed from the page, and
each fix to the launcher needed the installer to be run again on every server.

Signing in through HTTPS needed the exact public address and the exact address of the
proxy. Any other proxy or tunnel got an error, which the page showed as a failed
sign-in. The first administrator could only be created with a link holding a code.

## Decision

- systemd runs the binary, and the binary updates itself: it verifies the signed
  release, runs the new program with `--version`, copies the database, keeps the
  previous program, renames the new one into place and executes it.
- `install.sh` is one shell script that installs, updates, repairs and removes. It
  adopts what the previous installer left, without moving the data.
- The server is opened from any address. The forwarded protocol decides whether the
  cookie is `Secure`. Only the address of a visitor needs trust, with a yes or no and a
  number of proxies.
- The first visitor creates the administrator, as containers already did.

## Consequences

- Positive: one way to install and update, for every version, with no Python.
- Positive: a release that changes the database is installed like any other.
- Trade-off: the service account can write its own program, because it replaces it. A
  flaw that ran code as that account could change the program that starts next.
- Trade-off: a version that starts and then fails is not undone on its own. The
  previous program and three copies of the database are kept, with
  [the steps](../../.doc/updates.md#going-back).
- Trade-off: until the first administrator exists, anyone who can reach the port can
  create it.
- The launcher and its protocol stay in the releases for the servers that have not run
  the installer yet. They can be removed when those no longer matter.

## Alternatives considered

- Fix the proxy check and keep the launcher: smaller, but it keeps the restrictions on
  database changes and the need to renew it on every server.
- Detect the proxy on its own: a header alone cannot tell a proxy from a visitor who
  writes it.
