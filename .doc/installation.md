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

Run this on Debian (including Proxmox LXC) or Ubuntu with systemd, on AMD64 or ARM64.
Use the same command to install, to update and to move an earlier installation to the
current layout:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```

In a root console, omit `sudo`. It needs curl and OpenSSL 3, which you can add with
`apt install curl openssl ca-certificates`. It asks for:

1. **The port**, on a new installation. The default is 8080.
2. **The release channel.** Beta is proposed while there is no stable version, or if
   the installed version is a beta.
3. **Whether there is a reverse proxy or a tunnel in front**, such as Nginx Proxy
   Manager, Caddy, Traefik, Pangolin or Cloudflare Tunnel, and how many. You do not
   need its address or your domain. See [Security](security.md).

It then verifies the signature and the checksum of the release, installs FFmpeg if it
is missing, prepares yt-dlp and QuickJS-ng, starts the service and prints the address.
Open it and create the first administrator in the browser. Until you do, anyone who
can reach that address could, so finish it before opening the server to the Internet.

If something fails before the service is stopped, the installed version has not
changed. Without a
terminal, it takes the default answers.

| What | Where |
| --- | --- |
| Program | `/opt/audiofonyx` |
| Data | `/var/lib/audiofonyx/data` |
| Service | `/etc/systemd/system/audiofonyx.service` |

The service runs as the `audiofonyx` account, which cannot sign in. Give it access to
your music folders.

### Coming from beta 5 or earlier

The same command keeps your port, your data and your accounts, and starts the program
directly instead of through the previous launcher. If you had set up a proxy, it
keeps that answer too. Some of the earliest installations keep their data in another
folder; it stays there. The files of the previous launcher are left in
`/opt/audiofonyx` and are no longer used.

### Manage the Linux service

```sh
sudo systemctl status audiofonyx
sudo systemctl restart audiofonyx
sudo systemctl stop audiofonyx
sudo journalctl -u audiofonyx -n 100 --no-pager
```

To install the same version again, to repair it or to change your answers:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash -s -- --reinstall
```

To remove the program and keep the data:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash -s -- --uninstall
```

Add `--purge` to delete the data and the account too. It asks you to confirm.

## Build from source

See the [development guide](../docs/development.md) for Go and Node.js
requirements and source-build commands. The resulting server serves its web
interface directly.

Next: [First run](first-run.md) and [Security and backups](security.md).
