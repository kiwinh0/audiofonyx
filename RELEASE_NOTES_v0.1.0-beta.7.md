**Twenty languages, a new welcome and a long list of fixes**

The whole interface now speaks twenty languages, signing in and setting up look new,
and many problems with the library, downloads, updates and playback are fixed.

### Added

- The interface in twenty languages, including right-to-left ones. It starts in the
  language your browser asks for, and the setup lets you choose another.
- Passkeys are offered at any HTTPS address, with nothing to configure.
- Covers are sent at the size they are shown, so lists load faster.

### Changed

- The dark theme is used unless you choose another one.
- The sign-in and setup screens have a new design, with smoother and more lifelike
  drawings.
- Big libraries open albums and artists much faster, and searching no longer needs
  accents or whole words.

### Fixed

- Nothing of the app is drawn before your session is confirmed.
- Linked folders, more audio formats and files added again are kept in the library.
- Editing a song keeps its album, shared artist credits keep their spaces, and an
  artist lists every track, also from compilations.
- Shuffle plays each track once, and long converted streams no longer stop.
- Other players get full search results, original MP3 files and the time of each play.
- Downloads that cannot finish can be retried cleanly, deleted podcast episodes can be
  downloaded again, and rolling back a tool keeps the chosen version.
- Restarting or updating waits for downloads, scans and backups to stop, and a slow
  connection can finish downloading a new version.
- A restore never loses the chosen backup, and the server starts without it if it is
  gone.
- The limit on wrong passwords holds when many arrive at once, also for other players.
- Installing again keeps the listening address and the variables you added.

### Upgrading

From beta 6, update from the server page. This version changes the database, and the
server copies it first. If your server still runs beta 5 or earlier, run the installer
once:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```
