# Installation

Choose one method. A new server starts without an administrator, so keep it on
loopback or a private network you control until you finish setup.

## Docker Compose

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

## Signed offline Linux bundle

The [native installer](../docs/native-install.md) verifies a signed local bundle
and installs it without root. It targets Linux AMD64 and ARM64, with a native
install tested on Debian AMD64. It requires Python 3.11+ and OpenSSL 3. A public
repository by itself does not provide a signed release or a trusted signing key.

## Build from source

See the [development guide](../docs/development.md) for Go and Node.js
requirements and source-build commands. The resulting server serves its web
interface directly.

Next: [First run](first-run.md) and [Security and backups](security.md).
