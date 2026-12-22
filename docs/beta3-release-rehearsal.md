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

The local planner accepted the [curated notes](https://github.com/kiwinh0/audiofonyx/blob/v0.1.0-beta.3/RELEASE_NOTES_v0.1.0-beta.3.md)
at `8acaa0d`. Its eight offline tests passed. Beta notes do not change the
stable changelog. GitHub's automatic source archives are not among the four
uploaded assets.

## Corrected candidate packages

The narrow-player rehearsal built source `9d6389dfc4621e4ae9351659eb0db1c76d3b3cb9`
with the narrow-player fix. The following SHA-256 values belong to that
source and the disposable rehearsal key, not to an official release.

| Rehearsal file | Bytes | SHA-256 |
| --- | ---: | --- |
| `audiofonyx-linux-amd64.tar.gz` | 8,543,054 | `568c9ce3b667b0f9bfebe61330449406e864dd855f6b7c4fa7e5b3a51ebb1f31` |
| `audiofonyx-linux-arm64.tar.gz` | 7,909,697 | `e796b50247946c49ec73e10d736e2549f245d915e5646a26358d446051cf4bc4` |
| `audiofonyx-release.json` | — | `359dd35b32906214632e191128c6dc4340e6dae6a2c3684172f634e644bf0d37` |
| `audiofonyx-release.json.sig` | 64 | `eb2cc8f8185e228668b231e510658d1a0dda7fe10920d22c5ef9703d5f46abbb` |

The exact clean source passed the local release planner without creating a
tag, plus 119 web tests and the web check, lint and format checks. The corrected
ARM64 executable served the embedded web UI and reported the exact version and
healthy status before and after restart on Debian 13.8. The corrected AMD64
bundle also passed a native binary smoke in an isolated emulated Debian 13
AMD64 container with networking disabled. The temporarily signed bundle was
verified before extraction. It served the web UI, created a synthetic first
administrator, scanned a synthetic track, returned the expected HTTP 206
audio range, and preserved the session, track and range on process restart.
This was not an installer or real LXC test.

The GHCR verifier also assembled a local context from these same four
temporarily signed assets. The runtime Dockerfile built one local ARM64
image. Its embedded executable matched the verified package bytes; the
image ran as UID 10001, served the exact beta version and health response,
and included FFmpeg 7.1.6. It was configured for update notices only, with
no in-container update, and was tested with networking disabled and no
host volumes. No registry upload or `latest` tag was attempted.

These packages predate Discover membership fix `5e79864`; their hashes
do not qualify the later source for publication. They also do not replace
the separate pre-CSS schema migration and rollback tests below.

Android is independent of these packages. The dev.44 stop-during-switch and
account-switch emulator results are recorded in app docs commit `d0034ea`.
They are not physical-phone or Android Auto evidence.

## Independent disk-exhaustion recovery

A disposable Debian 13 test exercised four actual `ENOSPC` cases on a private
32 MiB tmpfs, not the root disk. Clone and database-switch failures blocked
startup. After freeing space, recovery succeeded, including after a second
failure during restoration; final archival could also be retried. SQLite
integrity and matching schema, executable and version were checked. The tmpfs
was removed. This pass did not exercise a systemd unit or prove that disk
exhaustion during the combined installer-to-browser path has been tested.

## Separate migration and browser checks

The [signed Debian 13 rehearsal](beta3-rehearsal-evidence.md), recorded in
`644027c`, ran the **pre-CSS** ARM64 package on systemd. The protocol-2
schema-31 to schema-32 transition required TOTP, confirmed the exact new
version and kept a repeated queue intact. The actual published beta 2 refused
the web migration; a separate offline schema-26 to schema-32 test verified
signature refusal, retained login and identical audio range bytes, and then
rolled back to the original schema and binary.

The narrow player fix at `9c8502c` was subsequently verified in the Spanish
web UI at 320 × 680. Expanded dialog and scroll widths both measured 320 px
(previously the scroll width was 335 px); no button or input was clipped.
Queue and lyrics stayed within the viewport. Audio advanced before the
player was folded, then paused without losing the session. These browser
results came from the browser fixture. The separate corrected packages and
ARM64 runtime checks are recorded above.

## Discover CI blocker

On the originally approved main commit `e6ce7ce`, [GitHub CI run
51012480649](https://github.com/kiwinh0/audiofonyx/actions/runs/51012480649)
passed Frontend, Linux installer and Embedded binary. Go failed its race
test job: `TestDiscoveryMatchesLibraryBeyondLegacyCaps` returned unknown
library membership on the first request. The runner log contained no
data-race report or explicit deadline error.

The fix in `5e79864` changes the album and artist membership queries to
uncorrelated set lookups. The previous queries could repeatedly scan
active music for each candidate album or artist. The fix preserves music
only, leaves the deadline unchanged, and keeps missing membership unknown
when the local lookup actually fails. A local macOS race test reproduced
the old failure and passed with the fix. An independent one-CPU Linux
ARM64 race-instrumented check reproduced the old failure in 3.67 seconds;
the fixed targeted test passed both repetitions at around 2.42 seconds
including fixture setup and HTTP work. These are fixture measurements,
not a public performance promise or a result from the full CI run.

The historical CI run remains failed; a new approved push and its own
successful CI run are required. The Discover code is newer than the
previously packaged source `9d6389d`. Rebuild both architectures from the
exact approved tagged revision; earlier package hashes are not final.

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
