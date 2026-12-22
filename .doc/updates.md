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

On systemd-managed Debian installations, managed updates in server
settings are enabled automatically. Updates are administrator-only.
Check for a newer version, download and verify its bundle, then explicitly request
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

### Beta channel

Stable versions are always offered. **Beta channel**, in the same section of the
settings, adds the betas, and the newest version of the two is the one offered.
It starts on if the server was running a beta when it got this option and off
otherwise, and it stays as you leave it: a server that moves from a beta to a
stable keeps getting betas until you turn it off. Turning it off never installs an
older version; the next stable is offered when it comes out.

The installer has its own channel, which it asks for and remembers. With **beta**
it installs the newest version, beta or stable, and with **stable** only stables.
It refuses a version older than the installed one.

### Run the installer once

The program that applies updates is separate from the server, and an update from
the web page does not replace it. The one installed with beta 5 or earlier only
accepts betas. When a stable is available, the page says so and asks you to run
the installer once on the server:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```

It keeps the port, the proxy and your data, and installs the newest version of the
channel you choose. After that, betas and stables both work from the web page.

If you enabled the [experimental schema updates](#experimental-managed-schema-updates),
the ordinary installer does not run. Renew that program instead:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash -s -- --enable-schema-updates
```

It restarts the server without changing its version. If it reports pending
maintenance, finish that first; nothing is replaced until then.

### Published native beta compatibility

Betas 1 to 5 never offer a stable on their web page, and that cannot be changed.
To move to a stable, [run the installer once](#run-the-installer-once), or update
to a later beta from the web page and follow its notice. Betas 1 and 2 also need
the database transition described below.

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

The server page tells you when a verified newer version is available. The images
carry the public key that checks it, so there is nothing to configure. Update
containers from the host;
Audiofonyx never accesses the Docker socket or replaces its own image. Retain
the previous image and a verified backup before changing a deployment.

Images are published with each release, from the version after beta 5. They carry
the same binaries as the signed Linux archives, for AMD64 and ARM64:

| Tag | What it follows |
| --- | --- |
| `vX.Y.Z` or `vX.Y.Z-beta.N` | That exact version, always |
| `beta` | The newest beta |
| `latest` | The newest stable. It does not exist until the first stable |

To update, in the folder of your `compose.yaml`:

```sh
docker compose pull
docker compose up -d
```

The `beta` tag never moves to a stable. To follow stables, change the image to
`latest` when the page offers one.

## Maintain a release

Maintainers: see [Releasing](../docs/releasing.md).
