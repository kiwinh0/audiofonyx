# Releases and updates

[Audiofonyx GitHub Releases](https://github.com/kiwinh0/audiofonyx/releases) is
the distribution source. Commits on `main` and GitHub's generated source
archives are not installable updates.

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

Images are published with each release, from the version after beta 5. They carry
the same binaries as the signed Linux archives, for AMD64 and ARM64:

| Tag | What it follows |
| --- | --- |
| `vX.Y.Z` or `vX.Y.Z-beta.N` | That exact version, always |
| `beta` | The newest beta |
| `latest` | The newest stable. It does not exist until the first stable |

## Maintain a release

Maintainers: see [Releasing](../docs/releasing.md).
