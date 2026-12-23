# Architecture Decision Records

An ADR records a decision that is expensive to reverse. Keep them short and dated. Accepted ADRs describe the current architecture; superseding one means adding a new ADR that links back.

- [0000 — Template](0000-template.md)
- [0001 — Go for the server](0001-go-for-the-server.md)
- [0002 — SvelteKit SPA embedded in the binary](0002-svelte-spa-frontend.md)
- [0003 — SQLite without CGO](0003-sqlite-without-cgo.md)
- [0004 — Versioned external toolchain](0004-versioned-toolchain.md)
- [0005 — Modular monolith](0005-modular-monolith.md)
- [0006 — Library as the source of truth](0006-library-source-of-truth.md)
- [0007 — OpenSubsonic-first compatibility](0007-opensubsonic-first.md)
- [0008 — Acquisition pipeline](0008-acquisition-pipeline.md)
- [0009 — Podcasts as ordinary library tracks](0009-podcasts.md)
- [0010 — First-party users, sessions and API tokens](0010-first-party-auth.md)
- [0011 — MIT license](0011-license.md)
- [0012 — Content-hash track identity](0012-content-hash-identity.md)
- [0016 — Managed system service for native Audiofonyx](0016-native-systemd-service.md)
- [0017 — Protected browser setup and native tool provisioning](0017-protected-browser-setup-and-tools.md)
- [0019 — A version tag publishes the release](0019-tag-driven-releases.md)
- [0020 — Managed updates for stables, with betas as a preference](0020-stable-managed-updates.md)
- [0022 — Accept the account password from OpenSubsonic clients that send it](0022-account-password-for-opensubsonic.md)

## When to write one

Write an ADR when a decision changes package boundaries, the data model, an external protocol, the set of runtimes/dependencies, security posture or deployment shape. Do not write one for a library choice that stays inside one package and can be changed in an afternoon.
