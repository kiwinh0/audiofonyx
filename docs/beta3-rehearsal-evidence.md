# Beta 3 signed rehearsal on Debian 13

This report covers the **pre-CSS** server source `3dc9c4d` and locally
built `v0.1.0-beta.3` assets. The two Linux archive lengths and SHA-256
digests matched the manifest, and OpenSSL verified the detached signature
using a disposable rehearsal public key. Only the ARM64 executable ran.
No official key, public release delivery, host installation or real server
was used.

## Root opt-in and schema 31 to 32

A separate Debian 13 ARM64 systemd fixture used a reviewed root-owned
supervisor zipapp and explicit protocol-2 flags. It ran the baseline from
`bf9552e`, locally labeled `v0.1.0-beta.2` solely so the beta 3 candidate was
strictly newer. That baseline used schema 31 and **was not the published
beta.2**. The protected installer command itself was not rerun in this
fixture.

After creating a synthetic administrator, the fixture enrolled TOTP over
HTTP and took an independent schema-31 SQLite backup that passed integrity
checking. Missing and malformed TOTP were rejected. A valid browser-style
cookie session, password, TOTP and recovery acknowledgement returned HTTP
202 with the expected queued version. The installed candidate then answered
with the exact beta 3 version and full reviewed commit, and schema 32 passed
SQLite integrity checking. A legacy queue with two equal track IDs preserved
its order, position and revision without guessing an occurrence. Selecting
the second occurrence in the upgraded queue remained correct after an explicit
systemd restart. The server accepted a fresh TOTP login after activation.

## Published beta.2: web refusal, offline activation and rollback

A distinct fixture started the actual published beta.2 binary and old
launcher on schema 26. The updater did not advertise schema migration,
rejected the protocol-2 browser request, and the ordinary web request
could not apply the different migration set. The service remained on beta.2.

The separate offline procedure then established the persistent systemd
maintenance barrier. A damaged signature was rejected without changing the
database bytes. The authenticated rehearsal beta 3 moved the database to
schema 32 and started on the old launcher. Administrator login and an exact
206 byte range of synthetic audio remained intact. Explicit offline rollback
restored beta.2/schema 26 and the same audio range. Finalization archived the
journal and retained the previous binary and database snapshot.

Both fixture units and their data were removed. This pass did not exercise
public delivery, hosted workflow approvals, AMD64 runtime, the subsequent
CSS-only candidate, or disk exhaustion. Browser reauthentication and the
separate installer opt-in have their own evidence reports.
