# Audiofonyx product vision

This document is the destination. Individual passes (search, catalog, backups,
player…) must move toward it instead of accumulating disconnected features.

## The one-sentence goal

Audiofonyx is the self-hosted music server that feels like a modern, personal
Spotify or Apple Music: one unified catalogue where *what you own* and *what you
could own* are the same surface, wrapped in Audiofonyx's own editorial identity.

## Product principles

1. **One surface, not three apps.** Library, catalogue and acquisition are one
   experience. A user never thinks "is this track mine?" — they see *En biblioteca*
   or *Pedir*, and play or request accordingly.
2. **Canonical identity first.** MusicBrainz is the backbone: release groups and
   releases, artist relationships, credits, release types (album / single / EP /
   live / compilation / soundtrack) and cover art. Enrichment is layered on top.
3. **Everything is requestable.** Any missing album or track has a clear action.
   The fetch/verify/tag/file pipeline stays invisible unless the user opens it.
4. **Instant, not slow.** Discovery uses fast APIs (MusicBrainz, Deezer,
   ListenBrainz); slow scraping (yt-dlp) belongs only to fetching audio.
5. **Personal, not a clone.** Keep the calm professional system: neutral
   light/dark surfaces, one indigo accent, Geist + Geist Mono, a grouped sidebar,
   a compact player and the Spanish voice. The visual metaphor is a *well-made
   personal music app* — not a theme applied for effect.

## Information architecture

- **Home** — editorial rails: New from your artists, charts, gaps in your library,
  recommendations, recent plays, live now-playing. Each card says *En biblioteca*
  or *Pedir*.
- **Search** — a global command bar. One query returns artists, albums/releases
  and tracks, grouped and relevance-ranked, with *En biblioteca* / *En wishlist*
  badges. Choosing an artist opens the full discography.
- **Artist** — image, bio, discography split by release type (albums, singles,
  EPs, live, compilations, soundtracks), top tracks, similar artists, and the
  owned-vs-missing state for each release.
- **Release/Album** — cover, edition, year, label, genre, full track list and
  credits. Actions: *Reproducir lo que tienes* and *Pedir lo que falta*.
- **Player** — queue, gapless playback, crossfade, volume normalization, lyrics,
  scrobbling, live now-playing.
- **Library management** — preview-and-undo tagging and filing, Picard-style,
  keyed on MusicBrainz IDs.

## Backend layers

1. **Canonical identity** — MusicBrainz read API (JSON, no auth, polite rate
   limit) + Cover Art Archive. Models: artist, release-group (type), release
   (edition), recording, work, credits, relationships.
2. **Enrichment** — Deezer (artwork, 30 s previews, popularity — already wired);
   ListenBrainz (popularity, similar artists, discovery); optional Last.fm
   (artist bios and similar artists).
3. **Local library** — SQLite FTS5, content hashes, embedded covers: the source of
   truth for *owned*.
4. **Acquisition** — yt-dlp provider chain (YouTube Music / YouTube / SoundCloud).
   MusicBrainz IDs become the tagging target. Deemix is an optional adapter only,
   never a core dependency (see note).
5. **APIs** — first-party REST + OpenSubsonic, both over the merged catalogue.

## The owned-vs-missing merge

Every catalogue entry (a MusicBrainz release or release-group) resolves against
the local library to a per-release summary: `owned`, `missing`, and `in_wishlist`.
The UI renders actions from that summary:

- all owned → *Reproducir*;
- some owned → *Reproducir* + *Pedir lo que falta*;
- none owned → *Pedir*;
- requested → *En cola*.

This single computed state is what makes the app feel like a complete catalogue
instead of a search box over a folder.

## Milestones

1. **Canonical identity + artist/release pages.** Replace the Deezer-only artist
   page with a MusicBrainz-backed discography (typed release groups), enriched by
   Deezer artwork/previews. Backend: `internal/catalog` gains a MusicBrainz
   client; frontend: `/catalog/artists/[id]` becomes canonical.
2. **Unified owned/missing + command bar.** Compute owned/missing per release and
   surface it across search, artist and album. Global search becomes the primary
   navigation entry.
3. **Release detail with editions + credits.** Album page shows editions,
   track lists, credits, and *Pedir lo que falta*.
4. **Home and discovery.** Editorial rails from ListenBrainz/Deezer/new-from-
   your-artists, gaps, recommendations.
5. **Player and metadata polish.** Lyrics (LRCLIB), scrobbling, normalization,
   gapless/crossfade; Picard-style preview/undo management.

## Explicitly deferred (or optional, never core)

- **Deemix** — downloads Deezer streams, violates Deezer's ToS, and the project
  is unmaintained. If ever added, it is an opt-in adapter, not the default source.
  Default acquisition stays yt-dlp over YouTube Music.
- **Spotify API** — requires auth and is less useful than MusicBrainz + Deezer for
  a self-hosted server; revisit only if needed.
- **AcoustID / perceptual fingerprints** — powerful but not required for the core
  experience.
- **OAuth, 2FA, multi-node rate limiting** — after the core music experience is
  finished.

## What we will not do

- Copy code or the exact design of SoulSync, Downtify or DroppedNeedle. Read their
  docs and screenshots for ideas only.
- Treat a folder browser as a catalogue.
- Ship a feature that does not contribute to the one-surface experience above.
