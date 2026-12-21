# Audiofonyx

A self-hosted music and podcast server for your own library. Browse, search and play
from a browser while keeping your files on storage you control. Audiofonyx ships as
one Go binary with an embedded web interface and SQLite, so it needs no separate
database or Node.js runtime.

[Documentation](.doc/README.md) · [Installation](.doc/installation.md) ·
[Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

## What you can do

- Index your music folders and browse artists, albums and songs.
- Listen in the browser, build playlists and keep favorites and listening history
  separate for each account.
- Subscribe to podcast feeds and play downloaded episodes.
- Review music requests before adding files to the library.
- Connect through a subset of OpenSubsonic's music features. Support varies by client.

## Try it locally

From a trusted checkout, use Docker with the Compose plugin:

```sh
docker compose up -d --build
```

Open [http://127.0.0.1:8080](http://127.0.0.1:8080), create the first administrator
and follow the library guide. **Finish setup before exposing the server to other
machines.** The default Compose port is bound to loopback.

For a signed offline Linux bundle or a source build without Docker, see
[Installation](.doc/installation.md).

## Learn and operate

- [Configure Audiofonyx](.doc/configuration.md) and [start listening](.doc/usage.md).
- [Manage accounts and clients](.doc/accounts.md) and [back up your server](.doc/backups.md).
- [Troubleshoot an installation](.doc/troubleshooting.md) or [build from source](docs/development.md).

## Project status

Audiofonyx is in development. Source snapshots are not releases. The offline
installer verifies signed packages; server updates from the web are not available
yet. See [Releases and updates](.doc/updates.md) before planning an upgrade.

## License

[MIT](LICENSE)
