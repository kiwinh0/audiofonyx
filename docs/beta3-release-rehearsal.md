# Beta 3 release rehearsal

This is verification evidence, not a publication record. The local packaging
rehearsal built exact source `3dc9c4dcbd292062b968f6c2db2e196fd90a4eb6`
with the compiled web UI embedded. It predates the curated notes and any
subsequent executable changes. Do not present these hashes as belonging to
the final candidate.

| Rehearsal file | Bytes | SHA-256 |
| --- | ---: | --- |
| `audiofonyx-linux-amd64.tar.gz` | 8,537,377 | `2a0586a1eef90b73da77b91020d36c6e2d9c085b0fb2ad0c7aa75607f4c65ad9` |
| `audiofonyx-linux-arm64.tar.gz` | 7,908,903 | `bc673dd628bd096facf0f6db481c2f26675a3566dc74d0877dfda65021ff1acc` |
| `audiofonyx-release.json` | — | `34f9f7bd31b92258191ee296277b41dbbded3bef0387d3d2cd31fa206f3a29b0` |
| `audiofonyx-release.json.sig` | 64 | Disposable rehearsal signature |

The manifest followed the workflow's offline packaging logic. Installer
signature, archive and static architecture checks accepted the expected
packages and refused the wrong architecture and a modified signature. A
disposable key signed these four artifacts; they are not installable using
the official publisher key. No GitHub workflow, draft, tag or push occurred.

The local planner accepted the [curated notes](../RELEASE_NOTES_v0.1.0-beta.3.md)
at `8acaa0d`. Its eight offline tests passed. Beta notes do not change the
stable changelog. GitHub's automatic source archives are not among the four
uploaded assets.

## Independent disk-exhaustion recovery

A disposable Debian 13 test exercised four actual `ENOSPC` cases on a private
32 MiB tmpfs, not the root disk. Clone and database-switch failures blocked
startup. After freeing space, recovery succeeded, including after a second
failure during restoration; final archival could also be retried. SQLite
integrity and matching schema, executable and version were checked. The tmpfs
was removed. This pass did not exercise a systemd unit or prove that disk
exhaustion during the combined installer-to-browser path has been tested.

## Before publishing

Freeze the exact final commit including curated notes. Re-run the local
planner and repeat the final source and packaging checks for changes in
executable sources or embedded web assets. Then obtain approval for the
source upload, exact tag and draft generation, protected signing, and
publication after manual asset review. Registry publication, if requested,
is separate and limited to the exact beta image tag; `latest` remains stable.
Android debug APK distribution is separate from the server release.

Beta 2 can only move to a new schema by the
[offline maintenance path](native-schema-maintenance.md). The optional v2
[Debian supervisor verification](native-schema-debian13-verification.md)
is separate from default installation and from this package rehearsal.
