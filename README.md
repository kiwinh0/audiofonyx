# Audiofonyx

**Your music and podcasts, on your own server.**

Build a library from the files you already own. Browse albums, play from a
browser and share the server with separate accounts. Audiofonyx runs as one Go
binary with built-in web playback and SQLite. No separate database or Node.js
runtime is needed to run it.

![Self-hosted](.doc/media/badge-selfhosted.svg)
![Linux AMD64 and ARM64](.doc/media/badge-linux.svg)
![Docker Compose](.doc/media/badge-compose.svg)
![MIT license](.doc/media/badge-mit.svg)

![Audiofonyx Library concept with an album grid, a mint-accented sidebar and a permanent player](.doc/media/audiofonyx-library.svg)

[Official Audiofonyx documentation](.doc/README.md)

---

## Why Audiofonyx

If your albums already live on a NAS or a home server, you should be able to
listen without uploading them to someone else's library. Audiofonyx indexes
your folders in place, puts artists, albums and songs in one searchable view,
and keeps the player and queue available as you browse. It also brings podcast
subscriptions and downloaded episodes into that same player.

Share one library without sharing everyone's listening habits. Regular users
keep their own playlists, favorites and history; the administrator handles
folders, music requests and backups. You can start with one Go binary and
SQLite, or run the same application with Docker Compose.

**Requirements at a glance:** a single native binary for Linux AMD64 or
ARM64, including hardware such as a Raspberry Pi with a 64-bit OS. The release
archives are about 8 MiB each. For a small native installation, start with 1 vCPU and 512 MiB of guest RAM. For Docker, use Docker Engine and
its Compose plugin. The official documentation gives the measured footprint and
what to budget for media, downloads and backups.

## Features

### Music library and playback

- Browse artists, albums and songs from your indexed folders, or search for a title.
- Continue listening while you browse. Use the player and queue to manage what plays next.
- Save playlists, favorites and listening history separately for each account.
- Connect through supported OpenSubsonic music features. Compatibility varies by client.

### Podcasts and music requests

- Follow RSS podcasts and listen to downloaded episodes.
- Let regular users request music. Administrators decide what goes into the library.

### Accounts and administration

- Set up the first administrator in the browser. The administrator manages server access and library folders.
- Use the web interface in 20 languages, with light and dark themes: Arabic, Bengali, Chinese, Dutch, English, French, German, Greek, Hindi, Indonesian, Italian, Japanese, Korean, Persian, Polish, Portuguese, Russian, Spanish, Turkish and Urdu.
- Review sessions, use optional two-factor authentication or passkeys, and verify database backups.

### Operations and security

- Run on Linux AMD64 or ARM64, or use a container. Keep music and data on separate mounts.
- Update a Linux installation from the web page, with signed stable versions and, if you want them, betas.
- Containers report a newer version; the host administrator replaces the image.

---

## Installation Methods

### Quick Start with Docker (Recommended)

Docker Compose is the recommended deployment. The examples follow the newest beta.
The `latest` tag starts with the first stable version.

**Using Docker Compose:**

Save as `compose.yaml`. The named volume preserves server data between container
changes, and your music and podcasts live in folders of their own. After the
first start, add `/music` and `/podcasts` under **Server administration →
Library folders**, choose where downloads are saved, and remove the automatic
folders inside `/data`.

The container runs as user 10001, which needs write access to a folder that
receives downloads. Append `:ro` to a folder that you only scan and play.

To take out music that is already inside `/data`, move the files to the new
folder and scan again: songs keep their identity, playlists and history.

```yaml
services:
  audiofonyx:
    image: ghcr.io/kiwinh0/audiofonyx:beta
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      AUDIOFONYX_UPDATE_MODE: notice
      # "true" behind a reverse proxy or a tunnel, so each visitor is seen at
      # their own address.
      AUDIOFONYX_TRUST_PROXY: "false"
    volumes:
      - audiofonyx_data:/data
      - /path/to/music:/music
      - /path/to/podcasts:/podcasts

volumes:
  audiofonyx_data:
```

```sh
docker compose up -d
```

**Using Docker CLI:**

If you prefer Docker without Compose, pull the same tag and start it directly:

```sh
docker pull ghcr.io/kiwinh0/audiofonyx:beta
docker run -d --name audiofonyx \
  --restart unless-stopped \
  -p 8080:8080 \
  -v audiofonyx_data:/data \
  -v /path/to/music:/music \
  -v /path/to/podcasts:/podcasts \
  ghcr.io/kiwinh0/audiofonyx:beta
```

Open `http://SERVER_IP:8080`, using your server’s LAN address or hostname.
Keep port 8080 off the public Internet until the first administrator has been
created. For remote access, use HTTPS as described in the official documentation.

---

### Quick Install (Linux)

Run this command to install or update Audiofonyx as a systemd service on Debian
(including Proxmox LXC) or Ubuntu, on AMD64 or ARM64:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```

It asks for the port, the release channel and whether there is a reverse proxy or a
tunnel in front, and ends with the address to open. There is no stable version yet, so
it proposes **beta**. For requirements, service controls, repair and removal, see the
[Installation guide](.doc/installation.md#quick-install-linux).

---

## Updates

Updates come straight from the official repository and their signature is verified
before anything is installed. On Linux you update from the server page or with
the Quick Install command; with Docker, by pulling the new image.

**Installed with beta 5 or earlier?** Run the Quick Install command once more, to
receive every version from the page. It keeps your port, proxy and data.

For detailed instructions, see [Releases and updates](.doc/updates.md).

---

## Responsible use

Audiofonyx includes no music and does not remove copy protection (DRM). Add and
download only what you own, what its author lets you download or what the law of your
country allows, and respect the terms of each service.

---

## License

Audiofonyx is released under the MIT license.
