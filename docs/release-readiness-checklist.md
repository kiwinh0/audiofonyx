# Maintainer checklist: opt-in native schema updates

This is a release gate, not an operator procedure. Baselines: server
`26ad795` (tested executable source `e232177`) and Android `279d4b9`
(dev.43 evidence). The opt-in installer exists in the local candidate, not in the published beta. The candidate wrapper at `ba3c73e` pins seven helper blobs at `7380a8f`; all seven hashes match local Git. Public pin reachability is still a publication gate.

## Decide which update path applies

| Installation | Path and constraint |
| --- | --- |
| Published beta 2, native Linux | Managed web update and installer repair require the same migration digest. For a schema change, use the separate [offline maintenance procedure](native-schema-maintenance.md) after review of the exact signed release. Do not retry with a force flag. |
| Existing eligible Debian beta with the experimental supervisor | Only after separate root opt-in and verification. The web option needs an authenticated administrator, a signed staged candidate, fresh password and TOTP if enabled, and explicit backup, downtime and recovery acknowledgement. Queueing is not success; the exact candidate must answer after restart. |
| Docker / Compose | Update the image from the host, never through the web updater. Coordinate a schema change with a verified backup and tested recovery; a previous image alone is not a database rollback. The beta registry workflow publishes the exact beta tag only. |
| Android and Android Auto | The server updater does not update the APK. dev.43 is a debug artifact with four verified ABIs and demonstrated emulator upgrade; neither physical Android Auto, head-unit behavior nor a production distribution path is established by that evidence. |

## Opt-in installer gate

- [ ] Review the proposed `--enable-schema-updates` separately from normal install,
  repair and removal. Require root and a compatible existing Debian beta
  installation. Explicit opt-in must not install a server release, apply a schema
  change, generate release assets, or create a missing installation. Reject
  conflicting options and unsupported installations before replacing files.
- [ ] Verify reviewed scripts and supervisor bytes using the established
  commit-and-SHA pins. The final pin must name a publicly reachable reviewed
  commit whose bytes actually match, not a local object or a cherry-pick with a
  different ID. Recheck the optional immutable installer command in the README
  and guide if its target changes; the default one-line command and signed package
  checks remain unchanged. Do not publish a transient pin.
- [ ] Verify safe root-owned parents, launcher and systemd unit; reject symlinks,
  unexpected overrides/drop-ins, and unresolved journals or queued requests.
  Confirm the service account cannot mutate trusted files. Test concurrent
  installer/activation attempts, a stopped unit, failures during replacement,
  and insufficient disk space. Verify idempotence without loosening ownership
  checks. When replacing trusted files fails, retain or restore the pre-operation
  state, not an unreviewed partial configuration.
- [ ] Compare before/after hashes for the application executable, data and
  release identity; verify the action itself does not migrate or replace them.
  Confirm the original default remains off without opt-in, on a fresh install,
  after repair, and after normal service restart. Document no downgrade operation
  if one is not implemented; do not treat disabling a flag as recovery for an
  unresolved v2 journal.
- [x] Verify browser TOTP reauthentication for queueing with the local staged
  package on a disposable Debian 13 fixture. The [reauthentication evidence](schema-migration-reauth-evidence.md)
  covers missing/wrong codes and correct credentials. That fixture did not run
  a supervisor that could consume the marker.
- [x] Add local regression coverage with injected filesystem ENOSPC for recovery
  and archive paths. Fault injection is not a Debian guest with a full disk.
- [x] Run the exact `ba3c73e` shell parser and embedded installer entry under
  Debian 13.8 PID 1 systemd, with unique fixture paths, unit and lock. The
  harness supplied seven local pinned helper blobs in place of public delivery.
  A fresh install was refused. Opt-in stopped and restarted the isolated
  schema-31 beta service, preserving the old version and administrator and
  advertising migration capability. Ordinary repair was refused, and a stopped
  retry left the service inactive. This did not exercise default production
  locations/accounts or real GitHub delivery.
- [ ] Repeat combined opt-in through actual schema-changing activation on the
  final signed release, then sign in
  and exercise rejection and successful activation using an independently verified
  backup. Include TOTP, exact-version restart, and recovery after interruption,
  plus the unsupported path on beta 2. Existing [Debian 13 ARM64 evidence](native-schema-debian13-verification.md)
  exercised browser-to-restart, rollback and old-version offline recovery with a
  **pre-provisioned fixture** and disposable trust, not this new installer option.
  Do not infer AMD64, HTTPS production proxy, GitHub delivery or disk-exhaustion
  results from it.

## Workflow and release gate

- [ ] Keep CI read-only with installer, checksum, root-console, updater and
  embedded-UI regression checks. Confirm the actual Actions run and annotations
  after the approved source upload; local test success is not a hosted run.
- [ ] Keep beta preparation manual with reviewed tag notes and the exact tag
  resolving to the validated source. Keep signing under the protected environment
  and draft-only. Recheck both architectures against the manifest and signature;
  keep four uploaded assets (two bundles, manifest, detached signature).
  GitHub's generated source archives are separate. No extra supervisor asset,
  automatic publication, or change to published beta 2.
- [ ] Keep GHCR a separate manual action using the public signed release
  artifacts, with explicit version-specific beta tags only. No rebuilding different
  binaries, no image publish from a draft, no automatic moving tag and no implicit
  enablement. Review actual image/package visibility separately before documenting
  a public Docker pull. No shortcut from a successful native migration to a
  claim of container migration coverage.
- [ ] Keep user documentation in English and explicitly distinguish published
  beta behavior, a local candidate, and an administrator-only experimental
  opt-in. The [exact integrated review](block4-server-evidence.md) confirms the
  embedded app and controlled API cases; [live catalog evidence](live-catalog-qa.md)
  is one profile lookup only. Keep operator instructions explicitly candidate-only until the reviewed
  installer and a compatible signed release are published.

**Next action:** review the opt-in fixture evidence against the exact installer
pins, confirm distribution reachability and release artifacts when authorized,
and keep whole-flow activation and real guest disk testing as distinct gates.
Do not change the existing beta or publish without approval.
