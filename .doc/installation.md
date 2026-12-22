# Installation

Choose one method. A new server starts without an administrator, so keep it on
loopback or a private network you control until you finish setup. Check the
[system requirements](requirements.md) before choosing a host or allocating
resources to a guest.

## Docker Compose

The registry quick start in the README uses the `beta` image and publishes
port 8080 on the host interfaces. Use your own LAN address or hostname to connect.
Restrict inbound access while setting up the first administrator; do not make a new
installation reachable from the public Internet.

The first image comes with the version after beta 5. The `latest` tag is reserved
for stable versions; see [Releases and updates](updates.md#docker-compose). The source-build example below binds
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

Run this in a terminal on Debian with systemd (including Proxmox LXC) or
Ubuntu, AMD64 or ARM64. Install Python 3.11+, OpenSSL 3, curl, a valid HTTPS
CA store and the standard Linux account management tools from your distribution.

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```

In a root console, omit `sudo`. On Debian you can install the prerequisites
if they are missing with `apt install curl python3 openssl ca-certificates`.

1. Select the desired port (default 8080) and the release channel. **Beta** is
   proposed while there is no stable version. Configure a reverse proxy only if you use one.
2. Confirm installation. The installer verifies the release signature and
   the architecture-specific archive before installing.
3. The installer installs FFmpeg and ffprobe using your distribution's system
   packages if necessary, and provisions the recommended yt-dlp and QuickJS-ng versions after SHA-256 verification as the service user. Existing healthy managed
   versions and pins are preserved.
4. Wait for the green installation-complete message, then open the protected
   setup link and create the first administrator in the browser. Keep the
   one-time link private. If setup is already complete, the normal server URL
   is displayed. The `audiofonyx.service` systemd service starts automatically
   on reboot.

The installer creates a non-login `audiofonyx` account. Fresh installations
use `/opt/audiofonyx` for the application and private recovery state,
`/var/lib/audiofonyx/data` for persistent data, and
`/etc/systemd/system/audiofonyx.service` for the service. An earlier
root-console installation keeps its original generation and database in
`/var/lib/audiofonyx/.local/share/audiofonyx-native`. Stop any manually
running old launcher before adopting it. A personal installation belonging
to a different user requires separate migration. Grant the service account
access to your music directories as needed.

The short command trusts the current GitHub script with root privileges.
For an installer pinned to a verified SHA-256, use:

```bash
(f=$(mktemp) && trap 'rm -f -- "$f"' EXIT && curl -qfsS --proto =https -m30 --max-filesize 32768 -o "$f" https://raw.githubusercontent.com/kiwinh0/audiofonyx/5d5f7a6856154d0abafee21f60448d0433a06a17/install.sh && printf '%s  %s\n' f8e868668c34374e9142c0c15190a8a03e798780929c7ed0b99faf5f6c6a095a "$f" | sha256sum -c && sudo bash "$f")
```

### Manage the Linux service

```sh
sudo systemctl status audiofonyx
sudo systemctl restart audiofonyx
sudo systemctl stop audiofonyx
sudo journalctl -u audiofonyx -n 100 --no-pager
```

Update from the server page, as [Releases and updates](updates.md) explains. You
can also run the same quick-install command to check for a newer signed release,
keeping the existing channel, port and proxy as defaults. The current native
update transaction requires the same database migration digest and keeps a
SQLite snapshot and previous executable. For explicit same-version repair:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash -s -- --reinstall
```

For a release that changes the SQLite schema, including the published beta 2
to beta 3 transition, ordinary reinstall and the beta 2 web updater cannot
activate it. Do not treat repair as a migration.
The separate [native schema maintenance runbook](../docs/native-schema-maintenance.md)
is for a reviewed, offline systemd transition using trusted local tools and
signed files. See [Releases and updates](updates.md) before planning downtime or
changing an existing installation.

### Experimental managed schema updates

This option is not part of the published beta 2 web updater. Administrators
of an eligible existing Debian systemd installation with a compatible
signed server build can use
`sudo bash install.sh --enable-schema-updates` with that exact reviewed local
installer. It changes the root-managed supervisor registration; it does not
install a server release or migrate the database. Prepare a separate verified
backup and schedule possible service downtime before opting in.

Running the same option again later renews that supervisor if a newer one has been
reviewed. Fresh installations remain on the ordinary path. Do not combine opt-in with
repair, uninstall or release selection. There is no automatic downgrade.
See [Releases and updates](updates.md#experimental-managed-schema-updates)
before enabling it. This is not a Docker feature or a replacement for the
beta 2 offline transition.

Remove the service and disable startup, retaining the account, database and
private recovery state. The same quick-install command can restore the service.

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash -s -- --uninstall
```

## Build from source

See the [development guide](../docs/development.md) for Go and Node.js
requirements and source-build commands. The resulting server serves its web
interface directly.

Next: [First run](first-run.md) and [Security and backups](security.md).
