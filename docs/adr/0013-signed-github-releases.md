# 0013 — Publish signed, architecture-specific releases

- **Status:** Accepted; the manual publication steps are superseded by [ADR 0019](0019-tag-driven-releases.md)
- **Date:** 2026-12-21

## Context

The source repository and the installable distribution have different purposes.
A first installation must be able to select a specific beta for Debian on AMD64
or ARM64. A later upgrade must not accept a mismatched release, a different
architecture, or an artifact that is trusted solely because it came over HTTPS.

## Decision

Use `kiwinh0/audiofonyx` GitHub Releases. Keep CI on standard GitHub-hosted Linux
runners and make release preparation a manual action. Build the two bundles
without the signing key, then make the signing step confirm the exact release
identity and commit. A prepared beta remains a draft until an operator publishes
it explicitly. A branch push must not publish a release or make it installable.

Sign the original bytes of the versioned release manifest with Ed25519. The
manifest binds the channel, version, architecture-specific filenames, SHA-256
digests and sizes. Publish the detached signature alongside the manifest.
Maintain the existing signed checksum manifest for the offline installer. The
trusted public key must be obtained independently of the files it verifies;
never accept a key advertised by the release as its own trust anchor. Keep
the private key outside source control and away from ordinary builds.

Treat a GitHub release listing as discovery, not proof of authenticity. A native
installation may check for and stage a newer, authenticated package through an
administrator-only workflow. Containers may report availability but must never
try to replace their own image or reach the host Docker socket. Applying an
update is a separate capability: only a runner that can safely stop the old
process, preserve its database and binary, test the candidate and roll back may
advertise an apply action.

## Consequences

- A public release can be downloaded without a GitHub credential on the server.
- First install still needs an independently provisioned trusted public key.
  A one-command installation is not an excuse to execute an unverified script.
- Do not point an installed system at a moving branch or cross from beta to
  another channel silently. Reject unsigned or mismatched metadata.
- No production release key, upload or publication is implied by implementing
  the workflow. No automatic container or native activation is the safe default.

## Design reference

See the [tagged Lastboard comparison](0014-lastboard-distribution-reference.md)
for the upstream files inspected and the differences retained intentionally.

## Alternatives considered

Automatically publish on every push or tag: rejected because a branch push should
not trigger distribution. Trust a raw install script or an unsigned archive over
HTTPS: rejected because transport and release authenticity solve different problems.
