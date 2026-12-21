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
HTTP listener and prints its address. It uses the port saved by the
interactive installer, or an available port if none was saved. Open that
address to finish first-time account setup. Press Ctrl-C to stop.
`./install.sh status` reports the active generation without starting anything.

The default location is `~/.local/share/audiofonyx-native`. The binaries
and personal database are held there; do not delete it to update. Installing
the exact same authenticated artifact is a no-op, and an unmanaged non-empty
directory is refused. A different release is also refused; this entry point
does not offer an automatic upgrade or downgrade or edit an existing native
or container installation. For lab QA, `AUDIOFONYX_INSTALL_PREFIX` can
select a private mode-0700 directory named `audiofonyx-*` beneath `/tmp`.

No production signing key, signed public release or service unit ships with
this change. Transport TLS does not replace the detached signature.

## Install a specific signed GitHub beta

If you already have this trusted checkout and the trusted publisher key:

```sh
./install.sh --github-release v0.1.0-beta.1 --trusted-key /secure/path/audiofonyx-release-public.pem
```

This uses HTTPS on the fixed Audiofonyx repository. It authenticates
release metadata before downloading the executable, checks the exact
version, beta channel, architecture, digest, and size, then uses the same
local installer. It never uses an unpinned `latest` URL and does not
replace an existing version. For an already downloaded compact bundle, a trusted
checkout can also verify the original JSON and its detached signature:

```sh
./install.sh --bundle audiofonyx-linux-amd64.tar.gz --manifest audiofonyx-release.json --signature audiofonyx-release.json.sig --signed-release-manifest --trusted-key /secure/path/audiofonyx-release-public.pem --expect-version v0.1.0-beta.2
```

 The remote path requires that the exact signed
beta already be published; a pending draft is not downloadable.

### Clean Debian/LXC without a checkout

Copy [Quick Install (Linux)](../.doc/installation.md#quick-install-linux)
from the installation guide, or use the same command in the
[README](../README.md#quick-install-linux). The short command trusts the current script on
GitHub with root privileges. It uses sudo to restore your original account
and home before running Python. On Debian root consoles, the interactive installer asks
before creating a non-login system account named `audiofonyx` with home
`/var/lib/audiofonyx`. It uses `runuser` to install and serve as that account.
Account creation requires a terminal even with `--yes`. The account remains
if installation stops. Plain `bash` works without sudo. The longer command pins a revision and checks its SHA-256
before running it without sudo. Both paths verify the signed release.
It requires Bash, curl, a valid HTTPS CA store, Python 3.11+ and
OpenSSL 3.

The wrapper defaults to Stable and lets you select Beta explicitly. It never
switches to Beta if Stable is unavailable. It asks for the loopback port
(default: 8080) and can save the exact HTTPS origin and reverse proxy peer IP.
Noninteractive installs can use `bash install.sh --channel beta --port 8080 --yes`.
The published `v0.1.0-beta.1` uses its original signed launcher metadata.
New releases use a signed release manifest and a platform bundle. The wrapper
checks the manifest against its pinned publisher key and authenticates the
archive before running the binary only to export its embedded launcher. The
launcher rechecks the same local archive and manifest before installation. It does not
trust a public key fetched alongside the payload, follow an unsigned fallback,
or need credentials for the public repository. Existing installations are not
silently overwritten; manage upgrades through the documented update path.

The public path requires a published, signed release for the selected channel.
The official Audiofonyx Ed25519 public key embedded in the installer has this
SHA-256 fingerprint (DER SubjectPublicKeyInfo):

```text
138b591fc85096c1592ee92f36e1339ea109ea1c941d5b458b2a466f9913e7cf
```

From a trusted checkout, maintainers can exercise
the same discovery and verification with an independently trusted lab key using
`bash install.sh --channel beta --trusted-key /secure/path/release-public.pem`. Never
put the private signing key in the checkout. After embedding or rotating the
official public key, update the pinned commit URLs and regenerate the README and installation-guide wrapper checksums from the reviewed
script and verify it before publishing.

After installing, the authenticated bootstrap is retained as a local
launcher. It uses the saved loopback port; install does not start the server:

```sh
python3 ~/.local/share/audiofonyx-native/launcher.pyz serve
```

A reverse proxy must reach that loopback listener from the same Debian
host or network namespace. The manual server may receive the explicit
`AUDIOFONYX_PUBLIC_ORIGIN`, `AUDIOFONYX_TRUSTED_PROXY_IP` and
the paired `AUDIOFONYX_PASSKEY_RP_ID` and `AUDIOFONYX_PASSKEY_ORIGIN` environment options, and the optional
`AUDIOFONYX_UPDATE_MODE` and `AUDIOFONYX_UPDATE_PUBLIC_KEY` settings
when supported by the installed version. They are not inherited by the
install-time health check. This does not enable public exposure,
install proxy configuration, or start a system service. An optional managed
same-schema beta mode on Debian is described in the [update guide](../.doc/updates.md).

### Prepare a draft (maintainers)

Guard `main` and the beta tag namespace using repository rules. Configure
the `release-signing` environment to restrict deployments to protected
`main` and require a reviewer. Store the existing publisher private key
as environment secret `RELEASE_ED25519_PRIVATE_KEY`, never in the repo
or the build job. Store the independently verified matching public PEM in
the Actions variable `RELEASE_ED25519_PUBLIC_KEY_PEM`. The signing job
compares the two public keys before signing. Keep the same trust key in
the public installer and verify it out of band before publishing.

Commit the reviewed `RELEASE_NOTES_<tag>.md` in the repository root and
run the [local release review](release-preparation.md).
Create the tag only with explicit release approval, then dispatch the
beta-draft workflow on the matching `main` commit. The workflow reads the
notes from that exact commit and aborts on an absent or mismatched tag,
key, notes, or malformed build output. Review the draft assets manually;
the workflow never publishes or creates a missing tag.
