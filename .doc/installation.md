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

## Signed offline Linux bundle

The [native installer](../docs/native-install.md) verifies a signed local bundle
and installs it without root. It targets Linux AMD64 and ARM64, with a native
install tested on Debian AMD64. It requires Python 3.11+ and OpenSSL 3. The guide also provides the verified one-command HTTPS path for a published beta.
A public repository by itself does not provide a signed release or a trusted signing key.

## Build from source

See the [development guide](../docs/development.md) for Go and Node.js
requirements and source-build commands. The resulting server serves its web
interface directly.

Next: [First run](first-run.md) and [Security and backups](security.md).
