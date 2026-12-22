# 0020 — Managed updates for stables, with betas as a preference

- **Status:** Accepted
- **Date:** 2026-12-22

The launcher part is superseded by [ADR 0021](0021-single-binary-service.md); the beta preference stands.

## Context

The updater, the launcher and the installer only managed betas. A server on a beta
would never be offered the stable that closes it, and a server on a stable would get no
updates from the web page. Betas 1 to 5 are published and cannot change. Their launcher
is owned by root and is not replaced by an update from the web page.

## Decision

Offer the newest stable always, and the newest beta only when the administrator wants
betas. The preference lives in the existing `settings` table, starts from the channel of
the installed version and is saved on the first start. The launcher announces that it
accepts stables with `AUDIOFONYX_UPDATE_STABLE=1`. Without that, the server announces the
stable and asks for one run of the installer instead of queueing a request that the
launcher would discard.

## Consequences

- Positive: both channels use the same signature, channel, digest, snapshot and recovery
  checks. The tag, the prerelease mark on GitHub and the signed channel have to agree.
- Positive: no migration, so beta 5 can still take the next version from the web page.
- Trade-off: servers installed with beta 5 or earlier run the installer once.
- Trade-off: the channel of the installer and the preference of the server are separate.
  The first chooses what that run installs, and the second what the web page offers.
- On an installation with the experimental schema supervisor, the install command only
  renews that supervisor. The version is updated from the web page.

## Alternatives considered

- Let the installed version decide, with no setting: simpler, but someone testing betas
  would stop getting them after the first stable.
- Let an update from the web page replace the launcher: the application would gain a way
  to change a program owned by root.
