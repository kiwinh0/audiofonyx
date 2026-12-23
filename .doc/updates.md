# Releases and updates

[Audiofonyx GitHub Releases](https://github.com/kiwinh0/audiofonyx/releases) is
the distribution source. Commits on `main` and GitHub's generated source
archives are not installable updates.

## Native Linux

The server looks for a new version on GitHub shortly after it starts and then every
hour. It only asks for the published versions, sends nothing about your server or your
music, and installs nothing. When there is one, administrators see a notice in the side
menu and in Notifications, and a red dot on the administration button.

On a [Linux installation](installation.md#quick-install-linux), an administrator
updates from the server page. It shows the version that was found and what it brings, and
**Check for updates** looks again at once. **Update** in that window does the rest: it shows each step, the server
restarts, and the page loads again by itself. Running the installation command again does the same from a terminal.

Before anything is replaced, the server:

1. verifies the signature and the checksum of the release;
2. checks that the new program runs on this machine and is the version requested;
3. copies the database beside the original, and checks the copy.

It then replaces the program and restarts. If one of the checks fails, the server stays
as it was and the window says why. The page only reports success when the server answers
with the new version.

### Going back

The newest three copies of the database are kept in the data folder, as
`audiofonyx.db.backup-DATE`. An update from the page also keeps the previous program as
`/opt/audiofonyx/audiofonyx.old`. They are never put back on their own, because that
would discard what happened since. To do it yourself:

```sh
sudo systemctl stop audiofonyx
sudo -s
cd /var/lib/audiofonyx/data
mkdir failed
mv audiofonyx.db failed/
mv audiofonyx.db-wal audiofonyx.db-shm failed/ 2>/dev/null
cp -p audiofonyx.db.backup-DATE audiofonyx.db
mv /opt/audiofonyx/audiofonyx.old /opt/audiofonyx/audiofonyx
systemctl start audiofonyx
exit
```

If there is an `audiofonyx.db.backup-DATE-wal` file too, copy it as `audiofonyx.db-wal`
before starting the service.

### Beta channel

Stable versions are always offered. **Beta channel**, in the same section of the
settings, adds the betas, and the newest version of the two is the one offered.
It starts on if the server was running a beta when it got this option and off
otherwise, and it stays as you leave it: a server that moves from a beta to a
stable keeps getting betas until you turn it off. Turning it off never installs an
older version; the next stable is offered when it comes out.

The installer asks for its own channel. With **beta** it installs the newest version,
beta or stable, and with **stable** only stables. It refuses a version older than the
installed one.

### Run the installer once

Servers installed with beta 5 or earlier use a separate program to apply updates. It
only accepts betas that do not change the database, and an update from the page cannot
replace it. Run the installer once on the server:

```bash
curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash
```

It [keeps your port, your proxy and your data](installation.md#coming-from-beta-5-or-earlier).
After that, every version can be installed from the page.

## Docker Compose

The server page tells you when a verified newer version is available, and the command
that updates it. The images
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
