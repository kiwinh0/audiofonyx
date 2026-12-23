**A new collection page, and sign-in with your own password in Amperfy**

Your playlists, favourites and history are easier to browse, and media apps that send the password can use the one you already know. Servers on beta 12 announce this version on their own, within an hour or so.

### Added

- Playlists show as cards with the covers of their albums, and the one you open lists a song per line with album, year, genre and quality.
- A filter finds a song inside a long playlist.
- Apps that send the password itself, such as Amperfy with API set to Auto-Detect, can sign in with your account name and password. Accounts with two-factor sign-in still need an OpenSubsonic credential.

### Changed

- The song list fills the height of the window and scrolls on its own; on small screens the playlist cards become a compact row.
- Favourites show albums, artists and songs together, and history is grouped by day.

### Upgrading

From beta 6 or later, update from the server page. This version makes no changes to the database.

If your server still runs beta 5 or earlier, run the installer once:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```
