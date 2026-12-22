# Native schema migration preflight (maintainer only)

The normal Linux installer and web updater require identical migration
digests. The beta.2 web updater cannot perform a schema-changing upgrade;
`--reinstall` does not bypass that guard.

This branch includes a diagnostic, not a way to activate a release. Stop the
managed test service and run the preflight as the installation account, never
as root. Supply the precise installed and candidate versions plus local copies
of the candidate's archive, signed manifest and signature. The command keeps
the existing trust root, refuses a busy launcher or incomplete update, and
does not contact the network, start the service or replace live files.

The candidate migrates a clone of a verified pre-migration SQLite snapshot.
The old executable and snapshot are kept separately. A success record marked
`verified-clone-only` is not an installation or rollback instruction.
Keep all recovery files private; they can contain account data.

Rehearse rollback by restoring a copy of the pre-migration snapshot into a
separate test instance with the old executable. Actual activation and recovery
still require a tested maintenance procedure for the installed layout. Do not
copy a live SQLite database with plain file commands or run an old binary
against a migrated database. Reverting to a pre-migration snapshot would
discard changes made since the snapshot.


Newer AudioFonyx builds refuse to open a database when its applied migration
ledger contains a version that the executable does not recognize. This
startup check is a second line of defense, not a rollback mechanism and not
a retrofit to beta.2. Older published binaries may still start against an
incompatible database. Always restore the matching database and binary
together; do not rely on an older executable to detect a partial switch.
