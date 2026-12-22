# 0017 — Protected browser setup and native tool provisioning

- **Status:** Accepted
- **Date:** 2026-12-21

The setup code is superseded by [ADR 0021](0021-single-binary-service.md); the media tools part stands.

## Context

The native system installer must deliver a usable music and podcast server.
Entering account credentials in the terminal duplicates the browser setup
wizard. Missing media dependencies also make downloads and processing fail
until the administrator manually configures them.

## Decision

The system installer starts the signed release with protected browser setup
when no administrator exists. A private random setup code is written to the
service-owned data directory, advertised in a URL fragment, and required by
the server when creating the first administrator. The first-admin transaction
consumes the setup opportunity and deletes the private code file. A missing
code fails closed on an uninitialized network listener. The launcher checks
that the signed binary advertises support for this protocol.

FFmpeg and ffprobe come from the distribution FFmpeg package. The installer
invokes the authenticated binary's offline tool-preparation command under the
non-login service account to install and activate missing recommended
yt-dlp and QuickJS-ng builds using Audiofonyx's existing digest verification
and version probes. Healthy selected versions and user pins are preserved.
The installer reports dependency failures before declaring success.

## Consequences

The browser wizard owns the entire account creation flow. Existing accounts
continue to sign in normally. Native installation requires a signed release
that supports the setup-code and tool-preparation capabilities. The protected
link must be shared only with the intended administrator; HTTPS is recommended
for untrusted networks. Containers retain their existing private setup flow.
