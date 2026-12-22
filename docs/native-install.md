# Native Audiofonyx installation and release verification

> **Superseded by [ADR 0021](adr/0021-single-binary-service.md).** The installer no longer uses
> what this describes. It is kept for servers that still run the launcher of beta 5 or
> earlier; running the installer once moves them to the current service.

## System service on Debian / Proxmox LXC

Use [Quick Install (Linux)](../.doc/installation.md#quick-install-linux)
from a root console or via sudo. Debian and Ubuntu hosts require working
systemd, Python 3.11+, OpenSSL 3, curl and standard Linux account-management
tools. The root wrapper pins the source revision and SHA-256 of each system
manager module before loading it. It independently authenticates the
Ed25519 release manifest, archive size, SHA-256 and static ELF architecture.
The application and every candidate probe run as the dedicated non-login
`audiofonyx` account, even when the installer itself runs as root.

New installations store the managed executable and recovery generations in
`/opt/audiofonyx/native`, a root-owned supervisor in `/opt/audiofonyx/launcher.pyz`,
and persistent data in `/var/lib/audiofonyx/data`. Prior root-console
installations are adopted in place, retaining the previous data path.
The first administrator is created through the browser setup wizard. Before
enabling a LAN listener, the launcher creates a private random one-time code
and verifies that the signed server enforces protected setup. The installer
prints the code in the setup URL fragment so no administrator credentials are
entered in the terminal. The server requires the code until the first administrator
is configured. The code is consumed by successful setup and must remain private. For remote access
outside a trusted LAN, configure an HTTPS reverse proxy.

The installer uses APT to install FFmpeg and ffprobe when missing on Debian
and Ubuntu, and invokes the authenticated binary as the service user to install
and activate recommended yt-dlp/QuickJS-ng releases. It validates their digests
and runs their version checks, preserving already healthy managed versions
and pins. A failed dependency preparation is reported before successful startup.

The system service uses a fixed TCP port (1024–65535), restarts on failure and
starts at boot. The signed CLI transaction supports same-schema updates and
explicit repair, retaining previous executable and SQLite snapshot. On Debian
installations of either channel the supervisor also supports managed updates from the
administrator UI. Schema-changing updates remain a separate migration and
recovery procedure. Uninstall stops and removes the unit and active executable
while retaining data, the service account and private recovery files.

## Authenticating the release

The public installer requires a published, signed release for the selected
channel. Stable has only stable versions; Beta has the newest version of both.
The signed channel always has to match the version. The official Ed25519 public
key embedded in the installer has this SHA-256 fingerprint (DER SubjectPublicKeyInfo):

```text
138b591fc85096c1592ee92f36e1339ea109ea1c941d5b458b2a466f9913e7cf
```

The system installer authenticates the manifest before downloading the
executable, validates size and SHA-256, and checks the archive layout and static
Linux ELF architecture. The unprivileged launcher independently verifies the
same signed artifacts again. A draft release is unavailable to the installer.

## Offline verification for maintainers

For release QA from a trusted checkout, independently obtain the publisher's
Ed25519 public key (PEM), the Linux archive with its official basename,
`audiofonyx-release.json` and its detached `.sig` file.
Use the internal launcher in a private scratch directory:

```sh
lab=$(mktemp -d /tmp/audiofonyx-XXXXXXXX)
python3 scripts/native-install.py --prefix "$lab" install \
  --bundle audiofonyx-linux-amd64.tar.gz \
  --manifest audiofonyx-release.json \
  --signature audiofonyx-release.json.sig \
  --signed-release-manifest \
  --trusted-key /secure/path/audiofonyx-release-public.pem \
  --expect-version vX.Y.Z-beta.N
python3 scripts/native-install.py --prefix "$lab" serve
```

The local QA command also accepts the signed `SHA256SUMS` manifest produced
by the release-bundle builder when the JSON option is omitted. QA runs under
the invoking unprivileged account, checks the candidate on loopback and has
no systemd side effects. It is not the public installation command.

Never put the private signing key in the checkout. After changing pinned
installer sources, update their revision and hashes in install.sh.

### Publish a release (maintainers)

See [Releasing](releasing.md).
