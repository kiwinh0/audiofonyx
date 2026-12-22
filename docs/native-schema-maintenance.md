# Native schema maintenance (administrator runbook)

> **Superseded by [ADR 0021](adr/0021-single-binary-service.md).** The installer no longer uses
> what this describes. It is kept for servers that still run the launcher of beta 5 or
> earlier; running the installer once moves them to the current service.

A release that changes the SQLite migration digest cannot be installed by
the beta.2 web updater or ordinary native installer. `--reinstall` does not
override this check. Migration maintenance is a separate, local action that
needs downtime and explicit rollback consent. Docker installations are not
eligible for this procedure.

## Before maintenance

Use a reviewed, trusted checkout containing the maintenance tools. Verify
that the selected candidate officially includes `verify-migration-clone`,
and obtain its architecture-specific archive, signed release manifest and
detached signature as local files. The script verifies those bytes using
the already-installed public key. Do not fetch a key from the candidate's
download directory. Do not run these scripts or the candidate as root.

Keep an independent, verified backup of the installation state, encryption
key, database, and media before proceeding. The transaction preserves the
database and executable but does not back up media or configuration files.
Plan enough free space for multiple database copies, an additional rescue
copy during rollback, and both executables.

Read `sudo systemctl cat audiofonyx.service` and use the exact `--prefix`
from its existing `ExecStart`. `/opt/audiofonyx/native` is the standard
prefix; migrated legacy installations may use another path. The path to the
trusted scripts and local release files must be readable by the service
account. Do not replace the root-owned systemd launcher. Do not run an
installer or another maintenance command concurrently.

## Block unattended starts and stop the service

The following example is for the default unit. Do not overwrite an existing
maintenance drop-in or create the absent allow-start file.

```sh
drop=/etc/systemd/system/audiofonyx.service.d
guard="$drop/90-schema-maintenance.conf"
permit="$drop/allow-start-after-schema-maintenance"

sudo /bin/sh -euC -c '
  test ! -e "$1"
  test ! -L "$1"
  mkdir -p "$2"
  printf "[Unit]\nConditionPathExists=%s\n" "$1" > "$3"
' sh "$permit" "$drop" "$guard" &&
  sudo systemctl daemon-reload &&
  sudo systemctl stop audiofonyx.service
```

Check the output for errors before continuing. The helper requires this
persistent barrier to be loaded, the exact service to be stopped, and an
exclusive lock from the existing launcher. Leave the barrier in place if
anything fails or the command is interrupted. Never delete SQLite WAL or
SHM files to make the check pass.

## Activate locally

Set `tools` to the absolute path of the reviewed checkout's scripts directory,
`assets` to the absolute directory holding the three candidate files, and
`prefix` to the value confirmed from the installed service. Set `from` and
`to` to the precise installed and target versions, and `arch` to
`arm64` or `amd64`, as appropriate. These are shell variables, not guessed
defaults.

```sh
sudo -u audiofonyx -- /usr/bin/python3 -B "$tools/native-migration-maintenance.py" \
  --prefix "$prefix" activate --expect-current "$from" --expect-version "$to" \
  --bundle "$assets/audiofonyx-linux-$arch.tar.gz" \
  --manifest "$assets/audiofonyx-release.json" \
  --signature "$assets/audiofonyx-release.json.sig"
```

The candidate applies migrations to a clone before any switch. The tool
retains a verified unmodified database copy and old executable, and writes
a recovery journal before replacing the stopped installation's files.
It may also refuse the request before changing any live files. After an
interruption, use the rollback command below rather than starting the service.

Remove the barrier only once the command exits successfully with phase
`active` (or `rolled-back` after recovery). Reload systemd and start the
service, then check its health and exact version in the web interface or
the local `/api/v1/system/info` endpoint before reopening client traffic.

```sh
sudo rm -- "$guard"
sudo systemctl daemon-reload
sudo systemctl start audiofonyx.service
```

## Recover or roll back

If the switch was interrupted, keep the barrier in place. If the candidate
was already started, reinstall the same barrier and stop the service again
before attempting recovery. Inspect the current journal first:

```sh
sudo -u audiofonyx -- /usr/bin/python3 -B "$tools/native-migration-maintenance.py" \
  --prefix "$prefix" status
sudo -u audiofonyx -- /usr/bin/python3 -B "$tools/native-migration-maintenance.py" \
  --prefix "$prefix" rollback
```

A completed activation requires adding `--accept-data-loss` to `rollback`:
the old database discards changes made since the original snapshot. A
separate rescue copy of the newer database is retained. The rollback verifies
all inputs before restoring the old executable, database and release identity.
If installed files differ from known journal identities, leave the barrier in
place and use assisted recovery. Only remove the barrier and start after
phase `rolled-back`, then confirm the old version and account access.

## Accept and archive the result

After checking the restored or migrated installation, choose whether to
keep that state. Until finalized, the active recovery record blocks another
schema switch. Put the same barrier in place and stop the service again,
then explicitly accept the exact active or rolled-back result:

```sh
sudo -u audiofonyx -- /usr/bin/python3 -B "$tools/native-migration-maintenance.py" \
  --prefix "$prefix" finalize --accept-final-state
```

This archives the recovery record and leaves its executable and database
copies intact. Automatic rollback of that archived transaction is no
longer available; retain the recovery directory for assisted recovery.
After phase `finalized`, remove the barrier and start the service as above.

## Verification scope

This maintenance design was rehearsed on a separate ARM64 Ubuntu systemd
unit with the beta.2 launcher, a disposable fixture, and a candidate signed
by a temporary test key. The unit barrier, invalid signature refusal,
schema 26-to-30 activation, login, and explicit rollback passed. The
automatic web updater was not used. Do not infer that a given user
installation or future release has been verified from this test.

## Candidate installer shortcut for an existing managed Debian beta

This command is a separate, local schema-changing maintenance action. It is
not the old web updater, is not ordinary reinstall, and does not enable the
experimental web supervisor. Use a reviewed installer copy whose helper
source revision and checksums are available. Confirm that the exact **newer**
signed beta is published and verify an independent backup as above, including
configuration, keys and media. Use the actual target tag in place of VERSION:

```sh
sudo bash ./install.sh --migrate-schema VERSION --confirm-backup
```

The installer verifies the release before stopping the exact managed service,
places the persistent systemd maintenance barrier, runs the migration as the
existing unprivileged user, verifies the append-only migration history and
tests the exact new version after starting. It preserves any existing web
supervisor opt-in setting. Ordinary installation behavior is unchanged.
The shortcut refuses unmanaged installations, unexpected unit overrides,
unresolved recovery and pending web updates. A beta.1 installation without the
recognized systemd layout must keep its files and use the explicit offline
runbook or a reviewed same-schema adoption before attempting this shortcut.
Do not start a parallel new install using the old data directory.

After confirming the installed version and normal operation, explicitly
archive its accepted recovery record with:

```sh
sudo bash ./install.sh --finalize-schema
```

This performs another short service stop; it archives rather than deletes
the retained backup and binary. Do not finalize until you no longer need
the normal rollback entry. A failed or interrupted migration may leave
the persistent barrier in place. Keep the service stopped and use the
**Recover or roll back** steps above. The installer does not automatically
overwrite a database a newly started binary may already have written.
