# 0007 — OpenSubsonic-first compatibility

- **Status:** Accepted (plan)
- **Date:** 2026-12-18

## Context

Audiofonyx needs real clients to validate its library and streaming behaviour before a native client exists. The self-hosted music ecosystem already has a broad client base speaking the Subsonic/OpenSubsonic API (Symfonium, Feishin, Amperfy, Music Assistant and others).

## Decision

Expose an **OpenSubsonic compatibility adapter at `/rest`** as the first external API after our own minimal `/api/v1`. It reads from the same domain services as the first-party API and never touches the database directly. The first-party API remains the place for features the standard does not cover.

The compatibility surface is evaluated endpoint by endpoint against the official OpenSubsonic specification and real clients. Tests are part of the milestone's definition of done. It is an adapter, not a fork of the server's domain model.

## Consequences

- Positive: immediate access to existing clients for testing and real use; an external standard acts as a quality bar for library browsing and streaming semantics; users are not locked into one client.
- Negative: a second error shape and auth mechanism to maintain; compatibility gaps need explicit documentation.
- Planned scope for the first pass: ping/auth, artists, album list, album detail, search, stream with Range, cover art. Scrobble/playlists follow later.

## Alternatives considered

- Only a first-party API: fewer constraints, but no client ecosystem and a worse feedback loop.
- Emulate Jellyfin/Plex APIs: much larger compatibility surface and no advantage for a music-first server.
