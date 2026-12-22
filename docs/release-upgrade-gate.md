# Historical native upgrade release gate

The native-beta draft workflow must finish the historical upgrade gate
before compiling or proceeding to protected release signing. This is a gate
for maintainers, not end-user upgrade instructions. It neither offers a new
upgrade mode nor promises that migrations always succeed on arbitrary data.

## Supported paths

Test a direct transition from every earlier published beta, not a series
of implicit intermediate updates. The pinned initial baselines are beta.1
and beta.2 (SQLite schema 26, legacy same-schema launcher), beta.3
(schema 32), and beta.4 (schema 33). The schema-capable supervisor is
available on beta.3 and beta.4 only after explicit opt-in.

| Starting installation | Identical SQL history | Candidate appends migrations |
| --- | --- | --- |
| Managed native Debian beta.1 or beta.2 | Exercise the signed same-schema update | Default updater must refuse before changing data; exercise direct signed offline maintenance |
| Managed native Debian beta.3 or beta.4, default launcher | Exercise the signed same-schema update | Default updater must refuse before changing data; exercise direct signed offline maintenance |
| Compatible beta.3 or beta.4 with explicit, reviewed schema supervisor | Existing same-schema behavior | Also exercise the opted-in, reauthenticated schema upgrade, with verified backup and recovery |

Never advertise schema-changing web updates for a legacy/default launcher.
The installer channel, schema-capable application and root-owned supervisor
must already support the opted-in path; a new release cannot retroactively
give an old installation that capability. Use the supported explicit
[offline native maintenance workflow](native-schema-maintenance.md) when
needed. The beta.1 row applies to its actual verified managed layout; an
unmanaged executable, unknown prefix or missing identity is not presumed
compatible and must stop for assisted recovery. Docker and Docker Compose
remain host-controlled, with no updater permission to replace the container.
Container publication is separate.

If a route has no safe proven fallback, stop the draft rather than mark the
row as supported or skip it. Previous SQL files cannot be removed, reordered,
renamed, rewritten or backfilled below the old schema. A change to the set
of historical releases requires a reviewed update to the exact Git tag,
launch mode and public manifest/package pins in
[release-upgrade-baselines.json](release-upgrade-baselines.json).

## Prepare the review

1. From complete Git history, run
   `python3 scripts/check-release-upgrades.py --candidate HEAD --version vX.Y.Z-beta.N --audit-only --verify-published`.
   Copy the expected candidate schema, SQL digest, runtime workload digest,
   old schemas and required routes. Audit-only never authorizes drafting.
2. On isolated Debian 13 systemd, install the exact prior signed release
   package. Verify the pinned source/manifest and package hash and run
   the actual historical launcher; apply known fixture data (an admin,
   media and playback state), use the real public route or explicit
   operation, check retained data and exact version after restart, and
   rehearse the expected refusal, backup and recovery. No real account,
   device, server or deployment keys. Keep the candidate packages signed
   by a disposable test key. A scratch SQLite replay, browser mock alone,
   or synthetic launcher is not a substitute for this fixture.
3. Save a report under `docs/release-upgrade-evidence/` with the full
   tested commit, both package hashes, each route name, public baseline
   version, tested architecture, commands/observations and limitations.
   One Linux architecture per route is the minimum enforced receipt;
   note the other architecture if not exercised, and validate both
   architecture packages separately. Exact release source and run commands
   should be reproducible, without copying private data into the report.

## Machine-verifiable receipt

Create `docs/release-upgrade-evidence/<target-tag>.json`. Its top-level
fields are `target`, `tested_commit`, `schema`, `migration_digest`,
`workload_digest`, and `trials`. The rehearsal's tested commit must be
an ancestor of the final candidate and have the same runtime tree. You
can commit the report and receipt afterwards without changing its test
identity, but changing server, installer, release workflow or web inputs
requires a new rehearsal.

Each trial records `from`, `from_commit`, `arch`,
`base_archive_sha256`, `candidate_archive_sha256`, `fixture` (must be
`debian13-systemd`), `route`, `observations`, `report`, and
`report_sha256`. The report must identify the same route, source commit,
published baseline, tested architecture and both precise package hashes.
Required observation names and order match the checker:

- `same-schema`: signed-package, existing-admin-and-media, exact-restart, recovery-copy.
- `default-refusal`: same-schema-guard, original-version, unchanged-db.
- `offline-maintenance`: signed-package, verified-backup, existing-admin-and-media, exact-restart, rollback.
- `schema-supervisor-opt-in`: signed-package, explicit-opt-in-and-consent, existing-admin-and-media, exact-restart, rollback.

The receipt is not a declaration that all checks passed somewhere: it
must name the precise historic package, route and current tested workload.
A protected signing reviewer still reads the evidence for validity; the
checker cannot infer that an observation was actually performed merely
from the receipt JSON. It also checks the historic public release metadata
and authenticates the pinned signed manifests before drafting. It does
not execute old production packages inside CI. A refusal, missing report,
mismatched hash, or unexpected tag means no draft proceeds.
