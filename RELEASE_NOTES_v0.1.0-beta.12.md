**New pages for downloads, podcasts, requests and discovery**

Four pages have been redone to show more at a glance. Servers on beta 11 announce this version on their own, within an hour or so.

### Added

- Downloads are grouped by album, with the song under way on top, its speed, size and cover, and where it comes from.
- The download queue can be paused, and a whole album can be removed from the history.
- Music requests show the cover, the length and, once approved, how the download is going.
- A popular album can be downloaded from discovery: it asks only for the songs you do not have yet.
- Discovery shows more songs, albums and artists, and each list opens in place.

### Changed

- The podcasts page is built around the episode you pick, with where you left off; a double click plays it.
- In discovery, the download button is a small icon that appears when you point at a card.

### Fixed

- YouTube results whose title names the artist, rather than the channel, are accepted again.
- The downloads page reconnects by itself after the server restarts.

### Upgrading

From beta 6 or later, update from the server page. This version adds a few columns to the database, and the server copies it first.

If your server still runs beta 5 or earlier, run the installer once:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```
