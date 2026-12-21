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

**[Official Audiofonyx documentation](.doc/README.md)**

## Installation

### Docker Compose (recommended)

The simplest way to get started. The example builds from source, binds the web
port to loopback and keeps application data in a named volume.

```sh
git clone https://github.com/kiwinh0/audiofonyx.git
cd audiofonyx
docker compose up -d --build
```

Open `http://127.0.0.1:8080` on the host and create the
first administrator. **Finish setup before exposing the server to other
machines.** The official documentation explains how to mount music and keep data between updates.

### Docker (without Compose)

From the repository folder, build and run the standalone container. Choose this
instead of Compose, not alongside it on the same port.

```sh
docker build -t audiofonyx:local . && docker run -d --name audiofonyx --restart unless-stopped -p 127.0.0.1:8080:8080 -v audiofonyx_data:/data audiofonyx:local
```

### Linux (one-command signed install)

For Debian and other compatible Linux systems on AMD64 or ARM64, including a
Debian LXC. From a trusted checkout, the command below downloads one exact beta
over HTTPS and verifies it before installing as the current user.

```sh
./install.sh --github-release v0.1.0-beta.1 --trusted-key /secure/path/audiofonyx-release-public.pem
```

Use a published Audiofonyx beta tag and a public key you have verified independently.
The tag and key path above are examples. **No checkout on the server?** Open the Installation guide in the official documentation, or expand the command below.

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

## Features

| | |
| --- | --- |
| **Music library** | Index your folders, find artists, albums and songs, and stream without moving your existing files. |
| **Browser player** | Keep playback and the queue in view while you browse. Save favorites, playlists and listening history by account. |
| **Podcasts** | Add RSS feeds, manage downloaded episodes and listen in the same player. |
| **Music requests** | Let regular users request music and administrators review it before anything enters the library. |
| **Separate accounts** | Guide new administrators and users through different first runs. Manage sessions and optional sign-in protections. |
| **Client access** | Use supported music features from OpenSubsonic clients; compatibility varies by client. |
| **Server tools** | Check storage, verify and restore database backups, and manage supported media tools. |

## Keep it running

Docker installations check for releases but update the container from the host.
The managed Debian beta updater takes signed packages and only applies versions
with an identical set of embedded database migrations. Both paths are covered
in the official documentation.

Audiofonyx is available in English and Spanish and released under the MIT license.
