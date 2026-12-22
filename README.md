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
- Use the web interface in English or Spanish, with light and dark themes.
- Review sessions, use optional two-factor authentication or passkeys, and verify database backups.

### Operations and security

- Run on Linux AMD64 or ARM64, or use a container. Keep music and data on separate mounts.
- Update a Debian installation from the web page, with signed stable versions and, if you want them, betas.
- Containers report a newer version; the host administrator replaces the image.

---

## Installation Methods

### Quick Start with Docker (Recommended)

> **Not available yet.** The first container image comes with the version after
> beta 5, and these commands fail until then. For now use
> [Quick Install](#quick-install-linux) or
> [build the image from source](.doc/installation.md#docker-compose).

Docker Compose is the recommended deployment. The examples follow the newest beta.
The `latest` tag starts with the first stable version.

**Using Docker Compose:**

Save as `compose.yaml`. Mount your music read-only if you only need to scan
and play it. The named volume preserves server data between container changes.

```yaml
services:
  audiofonyx:
    image: ghcr.io/kiwinh0/audiofonyx:beta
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
docker pull ghcr.io/kiwinh0/audiofonyx:beta
docker run -d --name audiofonyx \
  --restart unless-stopped \
  -p 8080:8080 \
  -v audiofonyx_data:/data \
  ghcr.io/kiwinh0/audiofonyx:beta
```

Open `http://SERVER_IP:8080`, using your server’s LAN address or hostname.
Keep port 8080 off the public Internet until the first administrator has been
created. For remote access, use HTTPS as described in the official documentation.

---

### Quick Install (Linux)

Install Audiofonyx as a systemd service on Debian (including Proxmox LXC) or
Ubuntu, on AMD64 or ARM64. It needs curl, Python 3.11 or later and OpenSSL 3.
There is no stable version yet, so the installer proposes the **beta** channel.

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```

Already root? Use `bash` without `sudo`. Select a port and release channel,
confirm installation, then open the protected setup link to create the first administrator in the browser.
The signed application runs as the dedicated unprivileged `audiofonyx` user,
starts automatically and prints the URL to open on your trusted local network. The installer provisions the recommended yt-dlp and QuickJS-ng versions and installs FFmpeg and ffprobe from the distribution when missing.

The short command trusts the current GitHub script with root privileges.
To verify a pinned installer before running it:

```bash
(f=$(mktemp) && trap 'rm -f -- "$f"' EXIT && curl -qfsS --proto =https -m30 --max-filesize 32768 -o "$f" https://raw.githubusercontent.com/kiwinh0/audiofonyx/5d5f7a6856154d0abafee21f60448d0433a06a17/install.sh && printf '%s  %s\n' f8e868668c34374e9142c0c15190a8a03e798780929c7ed0b99faf5f6c6a095a "$f" | sha256sum -c && sudo bash "$f")
```

See the official documentation for installation requirements, service controls,
reinstall, uninstall and recovery.

---

## Updates

**Debian service.** Update from the server page in the settings. It always offers
stable versions, and betas while **Beta channel** is on. Every package is verified
before it is applied. A version that changes the database needs the
[maintenance steps](docs/native-schema-maintenance.md) instead.

**Installed with beta 5 or earlier?** Run the
[Quick Install](#quick-install-linux) command once more to be able to receive stable
versions. It keeps your port, proxy and data.
[More about this step](.doc/updates.md#run-the-installer-once).

**Ubuntu service.** Run the Quick Install command again.

**Docker.** The page tells you when there is a new version. Update from the host:

```sh
docker compose pull
docker compose up -d
```

Make a [backup](.doc/backups.md) first. [Releases and updates](.doc/updates.md) has
the details.

## License

Audiofonyx is released under the MIT license.
