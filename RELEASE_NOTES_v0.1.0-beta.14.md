**Home, library and settings, redesigned**

The home page, the library, your account and the server administration now share one look, with covers and tidy rows. Servers on beta 13 announce this version on their own, within an hour or so.

### Added

- Home opens with what you were playing, next to what you left unfinished and what sounds on another device. Below come the songs heard lately, the albums added lately, new episodes and your playlists.
- You choose which folder receives the downloads, and the automatic music and podcast folders can be removed once you have added your own.
- Discover can browse your own library too, and an artist's popular songs show as cards.
- Each music folder tells how many songs it holds and how much space they take.

### Changed

- The library is a single sheet with its tabs, filter and order together, and songs show their covers.
- Your account and the server administration use the same tabs and rows, and their forms open in a window.
- The progress and volume bars of the player are thicker, with an upright handle.
- The notice of a new version is clearer and better aligned.

### Fixed

- The In progress view of Downloads lists only the unfinished songs of an album.

### Removed

- The caption under an artist's cover.

### Upgrading

From beta 6 or later, update from the server page. This version makes no changes to the database, and your folders stay as they are.

If your server still runs beta 5 or earlier, run the installer once:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```
