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

- Set up the first administrator in the browser. New administrators and users get different guides.
- Use the web interface in English or Spanish, with light and dark themes.
- Review sessions, use optional two-factor authentication or passkeys, and verify database backups.

### Operations and security

- Run on Linux AMD64 or ARM64, or use a container. Keep music and data on separate mounts.
- A managed Debian installation verifies signed beta updates and requires the same embedded migrations.
- Containers can report a newer version; the host administrator replaces the image.

---

## Installation Methods

### Quick Start with Docker (Recommended)

Docker Compose is the recommended deployment. The examples below use the planned
GitHub Container Registry image. **No container image has been published yet.**
The `latest` examples are for stable images. Beta images use the exact tag
listed with the published beta. The official documentation covers building
from source while the registry is empty.

**Using Docker Compose:**

Save as `compose.yaml`. Mount your music read-only if you only need to scan
and play it. The named volume preserves server data between container changes.

```yaml
services:
  audiofonyx:
    image: ghcr.io/kiwinh0/audiofonyx:latest
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      AUDIOFONYX_UPDATE_MODE: notice
    volumes:
      - audiofonyx_data:/data
      # - /path/to/music:/music:ro

volumes:
  audiofonyx_data:
```

```sh
docker compose up -d
```

**Using Docker CLI:**

If you prefer Docker without Compose, pull the same tag and start it directly:

```sh
docker pull ghcr.io/kiwinh0/audiofonyx:latest
docker run -d --name audiofonyx \
  --restart unless-stopped \
  -p 8080:8080 \
  -v audiofonyx_data:/data \
  ghcr.io/kiwinh0/audiofonyx:latest
```

Open `http://SERVER_IP:8080`, using your server’s LAN address or hostname.
Keep port 8080 off the public Internet until the first administrator has been
created. For remote access, use HTTPS as described in the official documentation.

---

### Quick Install (Linux)

Paste either command in a Linux terminal. Choose **Beta** to try the
current prerelease. The installer asks for a port and shows how to start
Audiofonyx when it finishes. No Git checkout is needed.

This runs the current GitHub script as root before checking any signatures.
For regular users it switches back to your account to verify and install the signed release.
You can replace `sudo bash` with `bash` to avoid elevated privileges.

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```

**Debian / Proxmox LXC root console** — You can use `bash` without `sudo`.
Confirm with `y` to create the non-login account `audiofonyx` with home
`/var/lib/audiofonyx`. Choose `beta` for the current prerelease. Use the
**Start from root** command beginning with `runuser`. The account persists
if you cancel after creation. The server listens only inside the container.

To also check the installer itself before execution, use this command with
`sha256sum` instead:

```bash
(f=$(mktemp) && trap 'rm -f -- "$f"' EXIT && curl -qfsS --proto =https -m30 --max-filesize 32768 -o "$f" https://raw.githubusercontent.com/kiwinh0/audiofonyx/18d8d87d7879b1bc5651692b4c9576407d654b39/install.sh && printf '%s  %s\n' fe1ac5dc881b52fa0b61de61cc3db4ff4d58b3fb896319ecb42de90c8bf63a50 "$f" | sha256sum -c && bash "$f")
```

Neither command starts the server automatically.

---

## Updates

The managed Debian beta updater checks signed packages and applies a version
only when it uses the same embedded migrations. Docker installations only
show update notices; update the image from the host. The official documentation
explains the update and backup paths.

## License

Audiofonyx is released under the MIT license.
