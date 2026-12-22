# 0019 — A version tag publishes the release

- **Status:** Accepted
- **Date:** 2026-12-22

Supersedes the manual draft and publication steps of
[ADR 0013](0013-signed-github-releases.md) and
[ADR 0015](0015-compact-native-release-assets.md). The signature, the manifest and the
four files do not change.

## Context

Publishing a beta took a hand-made tag, a workflow started by hand, an approval, a
draft published by hand and another workflow for the container image. Each beta also
needed a manual rehearsal from every earlier one, repeated after any change to the
server or the web. The image was never published, and there was no path for a stable.

## Decision

`scripts/release.sh` checks the code, computes the version, prepares the notes and
pushes the tag. The tag starts `release.yml`, which builds, signs and publishes the
bundles and the image in one run, for betas and stables alike.

## Consequences

- Positive: one command, the same steps every time, and an image with every version.
- Trade-off: nobody looks at a draft before it is public. The checks run before the
  tag exists, the workflow starts the server it is about to publish, and the dry run
  shows the notes.
- The manual rehearsal is no longer a gate for every beta. Published migrations cannot
  change, and a version that adds one is announced as such and rehearsed.
- A stable has no update path from the web page yet: the managed update only looks for
  betas. That has to be solved before the first stable.

## Alternatives considered

- Keep the draft: it adds a step without adding a check.
- Delete old betas after each release: GitHub does not limit the total size, and
  installations refer to them.
