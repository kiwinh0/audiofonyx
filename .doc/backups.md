# Backups and restore

## What to keep

A maintenance backup is a snapshot of the SQLite database. It is not a copy of
your music or podcast downloads, and does not include the encryption key.
Keep private, separate backups of your media and the installation's data
directory, including its encryption key. Do not distribute real snapshots as
test fixtures.

## Make and verify a snapshot

![The administrator Maintenance page showing the backups area](media/admin-backup.png)

*Use the backup controls under server administration to create and verify a database snapshot.*

As an administrator, open the maintenance page and create a database backup.
Use its verification action, then keep a copy outside the host. Scheduled
snapshots can help, but do not replace an off-host backup or a test restore.
On Compose, a container replacement is not a backup; the database lives in the
persistent data volume.

## Restore

Confirm that you have a known-good snapshot from this installation and preserve
the current state before proceeding. In maintenance, verify the selected
snapshot and schedule its restore. The restore takes effect at the next server
start. Restart during a maintenance window, sign in again and check your library,
users and playback. The original snapshot remains available; browser sessions
from the restored database are invalidated. Media that was deleted from disk
is not restored by a database snapshot.
