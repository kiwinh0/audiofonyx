# Install Audiofonyx from a signed local bundle

This is an offline, non-root install for Linux on AMD64 or ARM64.
Debian is the initial tested reference; other distributions are not yet verified.
Use Python 3.11 or newer and OpenSSL 3 with Ed25519 support from your
distribution. It does not install system packages, download anything,
set up systemd, open an external listener, or manage containers.

Obtain the architecture-specific archive with its official basename,
the exact `SHA256SUMS` manifest, and its raw 64-byte detached Ed25519
signature. Obtain the publisher's Ed25519 **public** key in PEM format
from an independently trusted source, not from an unverified download
alongside the package. Verify the expected version separately.

From a trusted checkout or installer distribution:

```sh
./install.sh \
  --bundle /path/to/audiofonyx-linux-amd64.tar.gz \
  --manifest /path/to/SHA256SUMS \
  --signature /path/to/SHA256SUMS.sig \
  --trusted-key /secure/path/audiofonyx-release-public.pem \
  --expect-version vX.Y.Z
```

OpenSSL checks the signature over the original manifest bytes before
the installer accepts its unique checksum for this host and verifies the
archive. The installer accepts the standard `make release-bundles` manifest
layout, rejects unexpected archive entries, and checks the executable's
Linux architecture before launching its candidate health and version check.
The local trusted key is mandatory: there is no unsigned fallback. The
manifest binds the bundle bytes to their names; it does not carry an
authenticated release channel or a publisher assertion that this is the
latest release. The expected runtime version is an additional local check.

`./install.sh serve` starts the installed version on a loopback-only
ephemeral HTTP port, printing its address. Open that address to finish
first-time account setup. Press Ctrl-C to stop. `./install.sh status` reports
the active generation without starting anything.

The default location is `~/.local/share/audiofonyx-native`. The binaries
and personal database are held there; do not delete it to update. Installing
the exact same authenticated artifact is a no-op, and an unmanaged non-empty
directory is refused. A different release is also refused; this entry point
does not offer an automatic upgrade or downgrade or edit an existing native
or container installation. For lab QA, `AUDIOFONYX_INSTALL_PREFIX` can
select a private mode-0700 directory named `audiofonyx-*` beneath `/tmp`.

No production signing key, signed releases, remote installer URL, or service
unit ships with this change. A future remote path needs HTTPS plus independently
anchored authenticated release/channel/version metadata and an explicit
rollback policy; transport TLS does not replace the detached signature.
