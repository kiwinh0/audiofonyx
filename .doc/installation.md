# Installation

Choose one method. A new server starts without an administrator, so keep it on
loopback or a private network you control until you finish setup. Check the
[system requirements](requirements.md) before choosing a host or allocating
resources to a guest.

## Docker Compose

The registry quick start in the README uses the `latest` image and publishes
port 8080 on the host interfaces. Use your own LAN address or hostname to connect.
Restrict inbound access while setting up the first administrator; do not make a new
installation reachable from the public Internet.

No image is published yet. The public `latest` tag is reserved for stable
builds. A published beta will use its exact version tag; see
[Releases and updates](updates.md). The source-build example below binds
to loopback for local development, unlike the registry quick start.

Install Docker and its Compose plugin. From a trusted checkout run:

```sh
docker compose up -d --build
docker compose ps
```

Open [http://127.0.0.1:8080](http://127.0.0.1:8080) on the Docker host. Compose
builds the image from the checkout and keeps application data in the
`audiofonyx_data` named volume. Do not remove that volume unless you intend to
erase the installation.

To index existing files, add a read-only bind mount under the service's volumes,
such as `/path/to/music:/music:ro`. Give the container user (UID 10001) access to
read the mounted files and traverse their directories. In the interface, select
the **container** path (`/music`), not the host path. Read-only locations are
suitable for scanning and playback, not for writing imported media.

## Docker without Compose

From the repository folder, build and run the standalone container. Do not start
it alongside Compose on the same host port.

```sh
docker build -t audiofonyx:local . && docker run -d --name audiofonyx --restart unless-stopped -p 127.0.0.1:8080:8080 -v audiofonyx_data:/data audiofonyx:local
```

Open `http://127.0.0.1:8080`. Use `docker logs audiofonyx` if it does not start.
The named volume holds server data; mount your media separately.

## Quick Install (Linux)

Run this in a terminal on Linux AMD64 or ARM64. You need Bash,
curl, a valid HTTPS CA store, Python 3.11+ and OpenSSL 3.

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

1. Choose **Beta** for the current prerelease, then choose a port.
2. Follow the installer prompts. The installer checks the release signature before installing any executable.
3. Run the start command shown by the installer. It listens on loopback by
   default and does not create a system service.

For a signed local bundle or reverse-proxy setup, see the
[native installation guide](../docs/native-install.md).

## Build from source

See the [development guide](../docs/development.md) for Go and Node.js
requirements and source-build commands. The resulting server serves its web
interface directly.

Next: [First run](first-run.md) and [Security and backups](security.md).
