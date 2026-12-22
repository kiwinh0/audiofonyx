#!/usr/bin/env python3
"""Verify a signed native migration on a SQLite clone without activation."""

import argparse
from contextlib import closing, contextmanager
import fcntl
import json
import os
from pathlib import Path
import runpy
import sqlite3
import stat
import subprocess
import sys
import tempfile

import native_update_apply as update
from native_update_snapshot import make_snapshot

INSTALLER = Path(__file__).with_name("native-install.py")
DATABASE = "audiofonyx.db"


@contextmanager
def stopped_installation(generation, data_dir, native):
    generation = update._generation(generation, data_dir)
    prefix = generation.parent
    lock_path = prefix / native["LOCK"]
    lock_fd = os.open(lock_path, os.O_RDONLY | os.O_NOFOLLOW)
    with os.fdopen(lock_fd, "rb") as lock:
        info = os.fstat(lock.fileno())
        update._require(stat.S_ISREG(info.st_mode) and info.st_uid == os.getuid() and
                        info.st_nlink == 1, "Unsafe installed launcher lock")
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError as error:
            raise ValueError("Stop the managed launcher before migration preflight") from error
        update._require(not os.path.lexists(generation / update.JOURNAL),
                        "Resume the existing managed update transaction first")
        yield generation


def preflight(generation, args, data_dir, native):
    with stopped_installation(generation, data_dir, native) as generation:
        _, report = prepare_locked(generation, args, data_dir, native)
        return report


def prepare_locked(generation, args, data_dir, native, *, snapshotter=make_snapshot, verify_prefix=None):
    prior_binary = generation / "audiofonyx"
    prior = native["identify"](prior_binary)
    identity = update._identity(update._read(generation / "release.json", update.MAX_JSON), system=True)
    update._require(prior.version == args.expect_current == identity["version"],
                    "Installed executable, release identity and expected current version disagree")
    update._require(update._version(args.expect_version, True) > update._version(prior.version, True),
                    "Candidate must be newer than the installed release")
    # Always authenticate against the installed trust root, not one bundled
    # with the candidate or supplied by its download service.
    args.trusted_key = generation.parent / native["TRUSTED_KEY"]
    update._owned(args.trusted_key, stat.S_ISREG)
    archive_sha, (binary, _license) = native["verified_local_release"](args)

    recovery_parent = data_dir / "migration-preflights"
    recovery_parent.mkdir(mode=0o700, exist_ok=True)
    update._owned(recovery_parent, stat.S_ISDIR, private=True)
    directory = Path(tempfile.mkdtemp(prefix="audiofonyx-migration-", dir=recovery_parent))
    print(f"Private migration preflight directory: {directory}", file=sys.stderr, flush=True)
    new_binary = directory / "candidate-binary"
    update._create(new_binary, binary, 0o700)
    selected = native["identify"](new_binary)
    update._require(selected.version == args.expect_version and
                    update._digest(selected.migration_sha256) and
                    update._digest(prior.migration_sha256) and
                    selected.migration_sha256 != prior.migration_sha256,
                    "Use the ordinary signed updater for an identical migration set")
    return directory, clone_and_verify(directory, data_dir / DATABASE, prior_binary, identity, prior,
                            new_binary, selected, archive_sha, snapshotter=snapshotter, verify_prefix=verify_prefix)


def clone_and_verify(directory, database, prior_binary, identity, prior, candidate_binary,
                     selected, archive_sha, *, snapshotter=make_snapshot, verify_prefix=None):
    backup = snapshotter(database, directory / "pre-migration.db", timeout=90.0)
    update._create(directory / "previous-binary", update._read(prior_binary, update.MAX_EXEC), 0o700)
    update._create(directory / "previous-release.json", update._encoded(identity), 0o600)
    clone = snapshotter(backup, directory / "candidate.db", timeout=90.0)
    with closing(sqlite3.connect(backup.as_uri() + "?mode=ro&immutable=1", uri=True)) as db:
        schema_before = db.execute("SELECT MAX(version) FROM schema_migrations").fetchone()[0]
    if verify_prefix is not None:
        verify_prefix(candidate_binary, schema_before, prior.migration_sha256)
    verified = subprocess.run(
        [str(candidate_binary), "verify-migration-clone", str(clone)],
        cwd=directory, env={"PATH": os.defpath, "LANG": "C.UTF-8"},
        capture_output=True, check=True, timeout=100,
    )
    report = update._json(verified.stdout)
    update._require(isinstance(report, dict) and set(report) == {"schema", "migration_sha256"} and
                    type(report["schema"]) is int and isinstance(schema_before, int) and
                    report["schema"] > schema_before and
                    report["migration_sha256"] == selected.migration_sha256,
                    "Candidate did not prove the expected forward migration")
    journal = {
        "format": 1,
        "state": "verified-clone-only",
        "activated": False,
        "source_version": prior.version,
        "source_migration_sha256": prior.migration_sha256,
        "source_schema": schema_before,
        "candidate_version": selected.version,
        "candidate_archive_sha256": archive_sha,
        "candidate_migration_sha256": report["migration_sha256"],
        "candidate_schema": report["schema"],
    }
    update._replace(directory / "preflight.json", update._encoded(journal), 0o600)
    return journal


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--prefix", type=Path, required=True, help="existing managed installation root")
    parser.add_argument("--expect-current", required=True, help="exact currently installed release")
    parser.add_argument("--expect-version", required=True, help="exact candidate release")
    parser.add_argument("--bundle", type=Path, required=True, help="locally downloaded release archive")
    parser.add_argument("--manifest", type=Path, required=True, help="locally downloaded signed release manifest")
    parser.add_argument("--signature", type=Path, required=True, help="locally downloaded detached signature")
    args = parser.parse_args()
    update._allow_native(system=True)
    native = runpy.run_path(str(INSTALLER))
    prefix = args.prefix.absolute()
    update._require(prefix.resolve() == prefix, "Use a canonical installed prefix")
    update._owned(prefix, stat.S_ISDIR, private=True)
    state = update._json(update._read(prefix / "active.json", update.MAX_JSON))
    update._require(type(state) is dict and isinstance(state.get("current"), str) and
                    state["current"] == Path(state["current"]).name, "Invalid installed generation")
    generation = prefix / state["current"]
    data_dir = native["data_directory"](prefix, generation)
    print(json.dumps(preflight(generation, args, data_dir, native), sort_keys=True))


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, sqlite3.Error, subprocess.SubprocessError) as error:
        sys.exit(f"Migration preflight failed (nothing activated): {error}")
