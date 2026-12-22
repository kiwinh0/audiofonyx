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

### Published native beta compatibility

| Running server and launcher | What the existing installation can do |
| --- | --- |
| Beta 1, schema 26 | A managed launcher can apply only a release with the identical migration digest. Beta 2 has identical embedded migrations; this does not convert an old user-managed install into a systemd-managed one. Check the actual launcher before attempting any upgrade. |
| Beta 2, schema 26 | Beta 3 uses schema 32. The original beta 2 web updater or ordinary reinstall cannot apply it. Use the reviewed offline native transition below. |
| Beta 3, schema 32, standard launcher | Managed updates remain same-schema only. An application update alone does not grant new privileges to a host launcher. |
| Beta 3, schema 32, opted-in experimental supervisor | A compatible signed schema-changing candidate may be eligible for a separately confirmed web request, subject to the installed supervisor and release compatibility. The option remains off by default. |

A verified download is not an installation. If an older updater refuses the
new schema, retrying or adding `--reinstall` will not bypass the check. The
old executable and its host launcher cannot be changed retroactively by a
release announcement or a new web interface.

For the published beta 2 to beta 3 transition, follow the
[offline native schema maintenance runbook](../docs/native-schema-maintenance.md)
on a compatible systemd installation. Use trusted maintenance tools, signed
local release files, a verified separate backup and planned downtime. This is
not a Docker procedure. Do not start the old executable with the new database
or treat a failed update as a reason to clear data. Keep the matching recovery
files and check the exact installed version after restart.

### Experimental managed schema updates

With Beta 3, the separate
[administrator opt-in](installation.md#experimental-managed-schema-updates)
can be used on an eligible Debian systemd installation with the reviewed
installer. It changes the root-managed supervisor registration, not the
application or database. It cannot turn Beta 2's old web interface into a
schema-aware updater.

After opt-in, the browser offers a separate request only for a verified
staged package and an eligible server. Confirm planned downtime and an
independent tested backup, and reauthenticate with your password and
authenticator code if enabled. A queued request is not installation; wait for
the exact version after restart. There is no automatic installer downgrade.
Do not replace an interrupted supervisor or rerun ordinary repair to recover.
Keep the service stopped and consult the [maintainer recovery notes](../docs/native-schema-supervisor-experiment.md#negotiation-and-recovery)
if the transition cannot be confirmed.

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
