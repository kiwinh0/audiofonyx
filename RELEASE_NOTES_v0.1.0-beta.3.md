## Audiofonyx 0.1.0 Beta 3

This beta separates music from podcasts, improves account-scoped client access,
and makes it possible to copy a saved queue without taking over playback on
the source device.

### Added

- Issue and revoke separate media tokens and OpenSubsonic device credentials
  from the account page. Supported media clients can read and mark their own
  notifications as read.
- Review and explicitly copy a saved device queue. The destination stays paused,
  the source is unchanged, and repeated tracks retain their selected occurrence.
- Compatible clients can opt into bandwidth-limited MP3 when FFmpeg supports it.
  Original audio is still the default and remains the download format.

### Changed

- Music browsing and search no longer include podcast episodes. Find episodes
  in Podcasts.
- Users can remove or reorder entries and delete playlists they own without
  deleting music files. Combined OpenSubsonic playlist edits are applied as
  one transaction.
- Discover can show available chart sections when another section fails instead
  of discarding all results.

### Fixed

- Discover matches albums and artists against large music libraries without
  repeating the same catalog scan for every entry.

- Expanding or collapsing the web player preserves ongoing playback.
- The profile language menu remains reachable above the compact player on
  narrow screens.
- Expanded playback controls fit narrow screens without horizontal clipping.

### Upgrading from Beta 2

**This release changes the database schema.** Beta 2's web updater and ordinary
reinstall cannot apply it. Back up your data and follow the reviewed offline
native schema maintenance procedure linked from the official documentation.
Keep the matching prior executable and database snapshot for recovery.

The experimental managed schema supervisor is separate and off by default.
Docker updates are administered from the host. This prerelease does not change
the stable `latest` container tag.
