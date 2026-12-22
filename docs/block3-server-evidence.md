# Block 3 server verification

This is local QA evidence, not release notes. The combined build was made from
`c674a6632f567487474951f2675777ecff953f6d`. The tested executable reported
`v0.1.0-beta.2-49-gc674a66`; its SHA-256 was
`f07bb8bd1a8ab77627c2c7080cfb27da8df83bb6c536ca204eb2d2faa7350862`.

## Combined source and binary

- The Go tests and vet passed. The web check, lint, production build and all
  118 web tests passed. No web UI changed in this block; a new browser session
  was not tested against this exact build.
- The 47 synthetic Python tests covered installer and release channels, native
  migration, the experimental supervisor, update application and snapshots.
  They used process-local OpenSSL 3 on macOS. Bash validation also passed.
- Real HTTP against the combined executable verified that a media token could
  read and mark the owning account's notifications as read without gaining
  administrative access or crossing account boundaries.
- An MP3 stream reopened from 58 seconds in a 62-second fixture decoded to
  approximately four seconds. Invalid offsets were rejected; opening the
  converted stream did not write listening history.
- The schema-aware capability was off by default. The optional verified
  installer line in both public guides pins
  `6dce166fee9b4ed217e591d2ce2316c42395c7d6`, whose `install.sh` Git blob
  matched SHA-256
  `a2a309251bc3f7eb4f66fb454faba09ab7a65475ffd3910bdbfcb402ac69141d`.
  The primary quick-install command was unchanged.

## Independent tests and release limits

- Earlier offset tests ran independently on Debian 13 ARM64 and AMD64 under a
  512 MiB limit. The OpenSubsonic playlist edit was exercised over HTTP with
  Amperfy v2.1.1 wire fields; this was not a physical iPhone or CarPlay test.
- A separate disposable Debian 12 direct-runtime test exercised the
  experimental schema 31 to 32 transition. It did not cover approval in a
  browser through a Debian 13 systemd restart. The experimental stage stays
  disabled. The existing beta 2 does not perform schema changes through its
  web updater; see [native schema maintenance](native-schema-maintenance.md)
  for the reviewed offline path.
- These tests did not publish a release or change the published beta.
