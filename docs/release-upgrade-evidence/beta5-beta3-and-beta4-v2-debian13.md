# Published beta.3 and beta.4 to beta.5 rehearsal on Debian 13

- Fixture: Debian 13 with actual systemd PID 1, `arm64`, dedicated unprivileged user, fixture-only unit, loopback HTTP, synthetic administrator and audio. No live installation or official signing credential used.
- Published baseline: `v0.1.0-beta.3`, commit `0a86946f3062f1bf35e5fe345beb7cbfc482cbef`, archive SHA-256 `058bc76fc5ee16b4a3728bcb8463a4101d11f581c5c6222b87c122c9024a2610`, schema 32.
- Rehearsal candidate: `v0.1.0-beta.5`, commit `c551d91b40b3d4376c0fd2c922be0706226140bf`, archive SHA-256 `77f5c49a87bd3324d3bb1185a4bd974a77951b8c4ce5fef6877632aada947995`, schema 33.
- The official baseline manifest signature was verified against its published trust key before extracting the historical executable. The candidate manifest signature, signed size and hash were independently checked against the temporary rehearsal key; only the private fixture trusted that key. The historical standard and v2 launcher archives were assembled from the beta.3 installer's exact pinned sources (`7380a8fef825f2a475d978bb0389c2265706c477`), not from candidate code.

## default-refusal

On the historical default systemd unit, the authenticated HTTP API did not advertise migration and rejected the explicit migration request. With the unit stopped, the historical launcher's exact `apply_same_schema` path rejected the signed candidate for its differing migration set. The stopped database SHA-256 remained identical; the original systemd service restarted at published beta.3, the existing administrator logged in and the original media returned the same 128 bytes with HTTP 206. Read-only SQLite integrity and schema 32 passed.

## offline-maintenance

The candidate installer parser refused `--migrate-schema v0.1.0-beta.5 --yes` without `--confirm-backup`. An independent SQLite backup passed integrity and schema 32. The exact candidate wrapper and its verified, pinned helper bytes executed `--migrate-schema v0.1.0-beta.5 --confirm-backup --yes`; the persistent systemd maintenance drop-in stopped the historical service before running the unprivileged helper. The helper verified the candidate package and migration prefix and recorded schema 32 to 33 with an active retained recovery journal. The historical launcher started the exact candidate commit; after another stop/start, the existing administrator still logged in, the same original 128 media bytes returned HTTP 206 and SQLite integrity/schema 33 passed. The protected offline rollback rejected running without `--accept-data-loss`; the explicit command then returned `rolled-back`, and the restored published beta.3 again passed SQLite schema/integrity and the same administrator and media checks. No implicit finalization was needed.

## schema-supervisor-opt-in

A separate fixture explicitly provisioned the root-owned, nonwritable historical v2 archive and enabled the v2 unit option. The running published beta.3 API advertised migration. With a browser-style same-origin session and password reauthentication, omission of the recovery acknowledgement returned 409, then the explicit acknowledged `POST /api/v1/settings/updates/apply` returned 202. This was not counted as installation: the old supervisor claimed the queued schema-2 request and the HTTP service subsequently identified the exact candidate commit. The same candidate booted again after a systemd restart; the administrator, media byte range and schema 33 integrity checks persisted. The separately guarded offline rollback required `--accept-data-loss`; the historical v2 supervisor handled its rolled-back journal on restart, and published beta.3 again passed the administrator, media byte range and SQLite 32/integrity checks.

The test supplies staged candidate bytes and verified helper sources locally, not through GitHub. It uses the real browser API and systemd service but not a physical browser session, TOTP, AMD64 runtime, or a full default-path installation. No production service, repository, signing secret or release changed. Use `scripts/check-release-upgrades.py --audit-only --verify-published` to recheck baseline pins before another rehearsal.

## Supplemental: beta.4 same-schema update on the historical v2 supervisor

The separately verified published baseline was `v0.1.0-beta.4`, commit
`062f98a00d5a9d1ad07c8b2931b030fe32f931db`, ARM64 archive SHA-256
`30bc8602109d8e44f586469c8dc3537745b807cfd6df396966ac848c40b5c8bb`.
A fresh isolated Debian 13 systemd fixture used this official executable and
the root-owned historical v2 archive assembled from its exact pinned helpers
(`bf93a1252dba1ff30be5e4a3ea571fcff62b9b2d`). Both binaries used schema 33.
An administrator session and a scoped media token were created before the
update; the declared baseline signatures were checked before the fixture used
the candidate's disposable public trust key. As in the preceding trials, the
signed assets were staged locally.

Even with v2 capability present, requesting migration with administrator
reauthentication returned `409 updates_schema_migration_not_required` and
created no queue marker. A scoped media bearer could not apply the update.
The normal browser-authenticated administrator request sent only
`{"version":"v0.1.0-beta.5"}`, returned 202, and the supervisor subsequently
served the precise candidate commit. The same browser session and media token
still worked without re-login/re-issuance, recovering identical HTTP 206
audio bytes after both the managed restart and a later systemd stop/start.
A retained recovery directory contained the exact previous executable,
beta.4 release identity, and a schema 33 SQLite recovery snapshot with the
existing administrator and track passing integrity. Neither a schema
maintenance journal nor a v2 schema transaction was created. This is
supplementary to, not a second receipt row for, the required beta.4 default
same-schema trial. Exact browser HTTP was exercised, not a rendered UI,
physical device, production installation or remote download.
