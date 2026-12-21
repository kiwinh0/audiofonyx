# Audiofonyx

Audiofonyx is a self-hosted music and podcast server for people who want to keep their
library on their own storage. It ships as a Go binary with a built-in web interface
and uses SQLite. Running it does not require a separate database or Node.js runtime.

## What it does

- Index local music and play it from the web, with playlists and favorites.
- Review audio requests from supported sources before they reach the library.
- Subscribe to podcast RSS feeds and play downloaded episodes.
- Connect to a subset of OpenSubsonic's music features. Podcast browsing through
  OpenSubsonic and compatibility with individual clients are not yet confirmed.

## Project status

Audiofonyx is in development. Core flows have been exercised in an isolated macOS
build. Linux AMD64 and ARM64 are the intended release targets, but distribution
compatibility and packaging are not yet validated.

## License

[MIT](LICENSE)
