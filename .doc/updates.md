# Releases and updates

[Audiofonyx GitHub Releases](https://github.com/kiwinh0/audiofonyx/releases) is
the distribution source. Commits on `main` and GitHub's generated source
archives are not installable updates. The build workflow prepares a signed
draft only: pushing code neither publishes a beta nor creates a new tag.

## Native Linux

For the [systemd installation](installation.md#quick-install-linux), rerun
the signed quick install command to select the latest published release.
The installer preserves the existing settings by default, verifies the
release, stops the service for activation, and starts it again after checking
the candidate. Use `--reinstall` for explicit repair. The same-schema
transaction retains a previous executable and SQLite snapshot. Rerunning the Linux installer also prepares missing media tools while preserving healthy active versions and user pins.

On systemd-managed Debian beta installations, managed updates in server
settings are enabled automatically. Updates are administrator-only.
Check for a newer beta, download and verify its bundle, then explicitly request
installation. The interface distinguishes a verified download, a queued request
and a confirmed restart. It only reports success after Audiofonyx responds with
the exact requested version. If it cannot confirm the restart, check the installed
version again without submitting another update. The launcher verifies the package
again, requires identical embedded
database migrations, checks the candidate against an empty isolated data
directory and preserves the previous executable and a SQLite snapshot before
switching. It never relocates the media directory. An interrupted binary switch
is recovered on the next managed start. If a new build fails after it starts
using real data, check the launcher or server logs; the previous executable and
the database snapshot are retained, but the launcher never overwrites your
working database with that snapshot automatically.

A version with different embedded migrations is **not installed** by this
beta workflow. Rerunning the installer, including with `--reinstall`, does not
bypass the migration check. A downloaded and verified bundle is not sufficient
to apply a schema change.

For a forthcoming schema-changing release, review the
[native schema maintenance runbook](../docs/native-schema-maintenance.md). It
describes a separate offline, administrator-led transition for systemd
installations using a trusted checkout, local signed release files, a verified
independent backup and planned downtime. This is not a beta 2 web-update path or
a Docker procedure. Wait until the specific signed release and its transition
are reviewed before using the runbook on a real installation.

The schema-aware supervisor is an experimental maintainer path and is
disabled by default. It does not change the beta 2 web-update behavior or
replace the reviewed offline transition.

## Docker Compose

Only the verified availability notice is supported. Set `AUDIOFONYX_UPDATE_PUBLIC_KEY`
to the trusted 32-byte Ed25519 public key (64 hexadecimal digits) to enable it.
Do not place a private signing key in Compose. Update containers from the host;
Audiofonyx never accesses the Docker socket or replaces its own image. Retain
the previous image and a verified backup before changing a deployment.

Published beta images use the beta's exact version tag. The manual
`publish-ghcr.yml` workflow refuses drafts and verifies both native archives
against the signed manifest using the independently verified
`RELEASE_ED25519_PUBLIC_KEY_PEM` Actions variable. It packages the same binaries
rather than compiling them again. It does not write `latest` or any other moving
tag; `latest` is reserved for a future stable release. Public pulls require a
published image whose GitHub package visibility is public, not merely a public
source repository.

## Maintain a release

Use the manual beta workflow on `main` with an existing beta tag that points at
the selected commit. There is one standard Linux build runner and a separate
restricted signing job. A compact native release draft contains two Linux
archives, the signed release manifest and its detached signature. The initial
beta remains available in its original format. Review the draft and its
assets before publishing; do not
publish a second release just to check that pushing source code worked. See the
[maintainer steps](../docs/native-install.md#prepare-a-draft-maintainers).
