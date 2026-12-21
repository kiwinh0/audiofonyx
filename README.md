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
Once the first image is published, these examples will pull the current image.
The official documentation covers building from source in the meantime.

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

Run the command below from a trusted checkout. It downloads one published Linux
beta, chooses AMD64 or ARM64, and verifies the signed release before installing
it as the current user. Replace the example tag and use an independently
verified publisher public key. An unpublished tag cannot be installed.

```sh
./install.sh --github-release v0.1.0-beta.1 --trusted-key /secure/path/audiofonyx-release-public.pem
```

<details>
<summary>Install from a fresh Debian host (one command)</summary>

Requires a separately trusted release key, curl, OpenSSL 3 and Python 3.11+. Replace the example tag and key path first.

```sh
sh -eu -c '
  v=$1; key=$2
  printf "%s\n" "$v" | grep -Eq "^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})-beta\.[1-9][0-9]{0,8}$"
  test "${#v}" -le 64
  test -f "$key"
  case "$key" in /*) ;; *) exit 1 ;; esac
  umask 077
  d=$(mktemp -d)
  trap '\''rm -rf -- "$d"'\'' EXIT
  base="https://github.com/kiwinh0/audiofonyx/releases/download/$v"
  get() (
    ulimit -f 128
    curl --disable --fail --silent --show-error --location --max-redirs 5 \
      --proto "=https" --proto-redir "=https" --connect-timeout 10 --max-time 45 \
      --max-filesize 32768 --output "$d/$1" "$base/$1"
  )
  get audiofonyx-bootstrap.txt
  get audiofonyx-bootstrap.txt.sig
  test "$(wc -c < "$d/audiofonyx-bootstrap.txt.sig")" -eq 64
  openssl pkey -pubin -in "$key" -outform DER -out "$d/key.der"
  od -An -v -tx1 "$d/key.der" | tr -d " \n" > "$d/key.hex"
  grep -Eq "^302a300506032b6570032100[0-9a-f]{64}$" "$d/key.hex"
  openssl pkeyutl -verify -pubin -inkey "$d/key.der" -keyform DER -rawin \
    -in "$d/audiofonyx-bootstrap.txt" -sigfile "$d/audiofonyx-bootstrap.txt.sig"
  test "$(wc -l < "$d/audiofonyx-bootstrap.txt")" -eq 1
  IFS=" " read -r tag size hash name extra < "$d/audiofonyx-bootstrap.txt"
  test "$tag" = "$v" && test "$name" = audiofonyx-launcher.pyz && test -z "$extra"
  printf "%s\n" "$size" | grep -Eq "^[1-9][0-9]{0,4}$"
  test "$size" -le 32768
  printf "%s\n" "$hash" | grep -Eq "^[0-9a-f]{64}$"
  get audiofonyx-launcher.pyz
  test "$(wc -c < "$d/audiofonyx-launcher.pyz")" -eq "$size"
  printf "%s  %s\n" "$hash" "$d/audiofonyx-launcher.pyz" | sha256sum --check --status
  python3 "$d/audiofonyx-launcher.pyz" install --github-release "$v" --trusted-key "$key"
' sh v0.1.0-beta.1 /secure/path/audiofonyx-release-public.pem
```

</details>

---

## Updates

The managed Debian beta updater checks signed packages and applies a version
only when it uses the same embedded migrations. Docker installations only
show update notices; update the image from the host. The official documentation
explains the update and backup paths.

## License

Audiofonyx is released under the MIT license.
