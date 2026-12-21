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
replace an existing version. This path requires that the exact signed
beta already be published; a pending draft is not downloadable.

### Clean Debian/LXC without a checkout

Provision a separately authenticated publisher Ed25519 public key (PEM)
first. Do not fetch it using this bootstrap command or from the release it
is meant to authenticate. Replace the example tag and absolute key path
below. The following is one shell command; it downloads a bounded, inert
manifest and signature, verifies them before downloading the pinned
bootstrap, then checks the exact bootstrap bytes before running them:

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

After installing, the authenticated bootstrap is retained as a local
launcher. For a stable loopback upstream port:

```sh
python3 ~/.local/share/audiofonyx-native/launcher.pyz serve --port 8080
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
or the build job. Create the tag only by explicit release approval, then
dispatch the beta-draft workflow on the matching `main` commit. It aborts
on an absent or mismatched tag/key or malformed build output. Review
the draft assets and attest the trust key out of band before manually
publishing. The workflow never publishes or creates a missing tag.
