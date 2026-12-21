# System requirements

Audiofonyx is a self-hosted web server. The server stores the library index and
account data in SQLite; a recent browser connects to the server to listen.
The native executable includes the web interface. Running it does not require
a separate database or a Node.js process.

## Minimum functional requirements

| Area | Requirement |
| --- | --- |
| Native host | Linux on x86-64 (AMD64) or AArch64 (ARM64). The reference installation and workload below were exercised on Debian AMD64. An ARM64 bundle was built for 64-bit Linux, including the architecture used by [64-bit Raspberry Pi OS](https://www.raspberrypi.com/documentation/computers/os.html). A Raspberry Pi was not used for the benchmark; there is no 32-bit ARM bundle. |
| Signed native installer | Python 3.11+, OpenSSL 3 with Ed25519 support, and a trusted publisher public key. An HTTPS install additionally needs a trusted CA store, outbound HTTPS and, for the no-checkout command, `curl` and standard Linux command-line tools. The system-wide installer requires systemd and standard account-management tools. |
| Container installation | [Docker Engine](https://docs.docker.com/engine/install/debian/) and the [Compose plugin](https://docs.docker.com/compose/install/linux/) for the recommended method. Audiofonyx needs persistent writable storage at `/data`. This is in addition to the container engine's own CPU, memory and disk requirements. |
| Media and client | A recent browser that supports the audio format being served. The server must be able to read your media paths; for a container use paths inside the container. A read-only source is sufficient for scanning and playback. |
| State and network | Writable local storage for SQLite, artwork cache, tools and backups, and access to the HTTP listener (port 8080 in the Compose example). Local playback does not need an external music service. Finish first-run setup privately and use HTTPS for access outside a trusted local network. |

The system-service installer protects administrator setup with a one-time browser link before enabling the LAN listener. The source build and supplied local Compose example default to loopback. See [Installation](installation.md) and
[Security](security.md) for deployment details.

## Resources for a small home server

A native beta 1 on Debian 13.7 AMD64 was started as a regular user with the
process and its children pinned to one logical CPU. In a disposable library,
a scan took the index from one to twelve synthetic MP3s (no failed files)
while one complete MP3 was streamed over loopback. No memory ceiling was
enforced for the guest.

| Observation | Result |
| --- | ---: |
| Server process resident memory after clean startup | 17.8 MiB |
| Server process resident memory with one track indexed | 18.4 MiB |
| Observed server process resident high-water mark | 19.3 MiB |
| SQLite database after a clean stop, twelve tracks | 404 KiB |

Process memory excludes helper processes, filesystem cache, the guest and the
container engine. It does not cover acquisition, transcoding, podcasts,
large libraries or several active listeners. A single pinned CPU is not a
claim that every 1 vCPU host will provide the same performance.

These numbers are not a contractual hardware minimum. Start a small native
Debian guest with **1 vCPU and 512 MiB of RAM** for a local library and one direct
listener. Allow about **2 GiB of free space for Audiofonyx state, updates and
small backups**, excluding the operating system and media. These are starting
allocations, not measured system-wide caps unless explicitly indicated above.
Leave more headroom for several listeners, background scans, many snapshots,
or simultaneous media jobs. Do not treat this as a sizing recommendation for
building the project or hosting Docker inside the same guest.

The measured beta archives were about 8 MiB each; the unpacked executable was
about 17 MiB on AMD64 and 16 MiB on ARM64. That is not the installed footprint:
cover art, the SQLite database, media, downloads, the previous release and
backups all increase disk use.

## Optional workloads

- **Better metadata:** install `ffprobe` to fill duration and codec details.
- **Downloads and audio processing:** allow more CPU, memory and writable
  staging space. Audio processing uses `ffmpeg` and `ffprobe`; supported music
  providers can also require the managed `yt-dlp` and a compatible JavaScript
  runtime such as QuickJS-ng. Outbound network access is needed for remote sources.
- **Podcasts:** subscriptions need outbound access to their feeds, and episode
  downloads need writable media storage in addition to the SQLite data directory.
- **Remote listeners:** plan upload bandwidth around the sum of stream bitrates
  and allow headroom for peaks. The basic benchmark does not size concurrent
  downloads, proxy overhead or large collections.
- **Development:** use the project-pinned Go and Node.js versions and allow
  additional build cache space. See [Build from source](../docs/development.md).
