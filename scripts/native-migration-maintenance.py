#!/usr/bin/env python3
"""Offline native migration under a persistent systemd maintenance barrier."""

import argparse
from contextlib import closing
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import secrets
import shutil
import sqlite3
import stat
import subprocess
import sys

import native_update_apply as update

BASE = Path(__file__).parent
try:
    import native_schema_preflight
except ModuleNotFoundError as error:
    if error.name != "native_schema_preflight":
        raise
    PREFLIGHT = runpy.run_path(str(BASE / "native-migration-preflight.py"))
else:
    PREFLIGHT = vars(native_schema_preflight)
UNIT = "audiofonyx.service"
JOURNAL = ".native-schema-maintenance.json"
DATABASE = "audiofonyx.db"


def require_guard(prefix, unit):
    guard = Path("/etc/systemd/system") / (unit + ".d") / "90-schema-maintenance.conf"
    permit = guard.with_name("allow-start-after-schema-maintenance")
    content = f"[Unit]\nConditionPathExists={permit}\n"
    parent = guard.parent.lstat()
    st = guard.lstat()
    update._require(stat.S_ISDIR(parent.st_mode) and parent.st_uid == 0 and not parent.st_mode & 0o022 and
                    stat.S_ISREG(st.st_mode) and st.st_uid == 0 and not st.st_mode & 0o022 and
                    guard.resolve() == guard and guard.read_text() == content and
                    not os.path.lexists(permit), "Persistent systemd maintenance barrier is required")
    result = subprocess.run(
        ["/usr/bin/systemctl", "show", unit, "--property=LoadState,ActiveState,MainPID,DropInPaths,ExecStart"],
        env={"PATH": os.defpath, "LANG": "C"}, check=True, timeout=10,
        capture_output=True, text=True,
    )
    fields = dict(line.split("=", 1) for line in result.stdout.splitlines() if "=" in line)
    update._require(fields.get("LoadState") == "loaded" and
                    fields.get("ActiveState") in {"inactive", "failed"} and fields.get("MainPID") == "0" and
                    str(guard) in fields.get("DropInPaths", "").split() and
                    f"--prefix {prefix} " in fields.get("ExecStart", ""),
                    "Reload systemd and stop exactly this managed service first")


def file_digest(path):
    before = update._owned(path, stat.S_ISREG)
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW)
    with os.fdopen(fd, "rb") as source:
        after = os.fstat(source.fileno())
        update._require(os.path.samestat(before, after) and after.st_nlink == 1, "Path changed or is linked")
        return hashlib.file_digest(source, "sha256").hexdigest()


def replace_verified(source, target, expected, mode):
    update._require(file_digest(source) == expected, f"Corrupted recovery file: {source.name}")
    pending = target.with_name(".schema-write-" + secrets.token_hex(8))
    fd = os.open(pending, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, mode)
    try:
        with os.fdopen(fd, "wb") as out, source.open("rb") as contents:
            shutil.copyfileobj(contents, out, length=1 << 20)
            out.flush()
            os.fsync(out.fileno())
        update._require(file_digest(pending) == expected, "Replacement did not copy correctly")
        os.replace(pending, target)
        update._fsync_dir(target.parent)
    finally:
        pending.unlink(missing_ok=True)


def no_sidecars(db):
    update._require(all(not os.path.lexists(str(db) + suffix) for suffix in ("-wal", "-shm", "-journal")),
                    "SQLite must shut down cleanly with no sidecars before maintenance")


def cold_snapshot(source, destination, *, timeout=10.0):
    # The systemd barrier and launcher flock are already held. The original
    # SQLite must have cleanly stopped; there are no committed WAL frames to
    # merge. Do not open it using ordinary read-only WAL mode, which can create
    # empty WAL/SHM sidecars under Linux while the service is stopped.
    no_sidecars(source)
    update._owned(destination.parent, stat.S_ISDIR, private=True)
    update._require(not os.path.lexists(destination), "Snapshot already exists")
    expected = file_digest(source)
    replace_verified(source, destination, expected, 0o600)
    no_sidecars(source)
    update._require(file_digest(source) == expected, "Source database changed during snapshot")
    with closing(sqlite3.connect(destination.as_uri() + "?mode=ro&immutable=1", uri=True, timeout=timeout)) as handle:
        update._require(handle.execute("PRAGMA quick_check").fetchall() == [("ok",)], "Snapshot integrity check failed")
    return destination


def check_schema(db, expected):
    with closing(sqlite3.connect(db.as_uri() + "?mode=ro&immutable=1", uri=True, timeout=5)) as handle:
        update._require(handle.execute("PRAGMA quick_check").fetchall() == [("ok",)] and
                        handle.execute("SELECT MAX(version) FROM schema_migrations").fetchone() == (expected,),
                        "Database does not match the verified schema")


def files(generation, db, work):
    return {
        "database": (db, work / "pre-migration.db", work / "candidate.db", 0o600),
        "binary": (generation / "audiofonyx", work / "previous-binary", work / "candidate-binary", 0o700),
        "release": (generation / "release.json", work / "previous-release.json", work / "candidate-release.json", 0o600),
    }


def save(generation, record):
    update._replace(generation / JOURNAL, update._encoded(record), 0o600)


def load(generation, data_dir):
    record = update._json(update._read(generation / JOURNAL, update.MAX_JSON))
    phases = {"switching", "active", "rolling-back", "rolled-back"}
    update._require(isinstance(record, dict) and set(record) ==
                    {"phase", "directory", "schema_before", "schema_after", "files"} and
                    record["phase"] in phases and isinstance(record["directory"], str) and
                    re.fullmatch(r"audiofonyx-migration-[a-z0-9_]+", record["directory"]),
                    "Unrecognized schema maintenance journal")
    update._require(all(type(record[k]) is int and record[k] > 0 for k in ("schema_before", "schema_after")) and
                    record["schema_after"] > record["schema_before"] and
                    isinstance(record["files"], dict) and set(record["files"]) == {"database", "binary", "release"},
                    "Invalid migration journal metadata")
    for hashes in record["files"].values():
        update._require(isinstance(hashes, dict) and set(hashes) == {"before", "rollback", "after"} and
                        all(update._digest(v) for v in hashes.values()), "Bad migration journal hashes")
    parent = data_dir / "migration-preflights"
    work = parent / record["directory"]
    update._require(work.resolve() == work, "Unsafe migration work directory")
    update._owned(parent, stat.S_ISDIR, private=True)
    update._owned(work, stat.S_ISDIR, private=True)
    return record, work


def activate(generation, data_dir, args, native, guard, *, verify_empty=None, verify_prefix=None):
    db = data_dir / DATABASE
    no_sidecars(db)
    update._require(not os.path.lexists(generation / JOURNAL),
                    "A migration record already exists; inspect status or recover it first")
    source_hash = file_digest(db)
    work, report = PREFLIGHT["prepare_locked"](generation, args, data_dir, native, snapshotter=cold_snapshot, verify_prefix=verify_prefix)
    candidate_identity = {"version": report["candidate_version"], "sha256": report["candidate_archive_sha256"]}
    update._create(work / "candidate-release.json", update._encoded(candidate_identity), 0o600)
    paths = files(generation, db, work)
    if verify_empty is not None:
        empty = work / "preflight-empty"
        empty.mkdir(mode=0o700)
        update._require(verify_empty(work / "candidate-binary", empty, report["candidate_version"]) is True,
                        "Candidate failed isolated health or release verification")
    no_sidecars(db)
    no_sidecars(work / "candidate.db")
    update._require(file_digest(db) == source_hash, "Database changed while service was stopped")
    check_schema(db, report["source_schema"])
    check_schema(work / "pre-migration.db", report["source_schema"])
    check_schema(work / "candidate.db", report["candidate_schema"])
    record = {
        "phase": "switching", "directory": work.name,
        "schema_before": report["source_schema"], "schema_after": report["candidate_schema"],
        "files": {key: {"before": file_digest(target), "rollback": file_digest(old), "after": file_digest(new)}
                  for key, (target, old, new, _mode) in paths.items()},
    }
    guard()
    save(generation, record)
    for key, (target, _old, new, mode) in paths.items():
        update._require(file_digest(target) == record["files"][key]["before"],
                        "Installed files changed during the stopped transaction")
        replace_verified(new, target, record["files"][key]["after"], mode)
    check_schema(db, record["schema_after"])
    record["phase"] = "active"
    save(generation, record)
    return record


def rollback(generation, data_dir, guard, *, accept_data_loss=False):
    record, work = load(generation, data_dir)
    phase = record["phase"]
    update._require(phase != "rolled-back", "Already rolled back")
    db = data_dir / DATABASE
    no_sidecars(db)
    paths = files(generation, db, work)
    if phase == "active":
        update._require(accept_data_loss, "Stopping and rolling back discards writes since migration")
        for key in ("binary", "release"):
            update._require(file_digest(paths[key][0]) == record["files"][key]["after"],
                            "Installed release changed since migration; do not overwrite it")
        check_schema(db, record["schema_after"])
        # Preserve a second copy of the newer state before explicit rollback.
        rescue = work / ("before-explicit-rollback-" + secrets.token_hex(8) + ".db")
        cold_snapshot(db, rescue, timeout=90.0)
        record["files"]["database"]["after"] = file_digest(db)
        guard()
        record["phase"] = "rolling-back"
        save(generation, record)
    else:
        guard()
    observed = {}
    for key, (target, old, _new, _mode) in paths.items():
        hashes = record["files"][key]
        observed[key] = file_digest(target)
        update._require(observed[key] in hashes.values(), "Unknown live file; manual recovery required")
        update._require(file_digest(old) == hashes["rollback"], "Recovery data is damaged")
    for key, (target, old, _new, mode) in paths.items():
        expected = record["files"][key]["rollback"]
        if observed[key] != expected:
            replace_verified(old, target, expected, mode)
    check_schema(db, record["schema_before"])
    record["phase"] = "rolled-back"
    save(generation, record)
    return record


def archive_once(path, data):
    pending = path.with_name(".schema-archive-" + secrets.token_hex(8))
    fd = os.open(pending, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
    try:
        update._write_fd(fd, data, 0o600)
        # Publish only complete bytes, and never replace a file another
        # writer created while the temporary file was being synced.
        os.link(pending, path, follow_symlinks=False)
    finally:
        pending.unlink(missing_ok=True)


def finalize(generation, data_dir, guard, *, accept_final_state=False):
    record, work = load(generation, data_dir)
    update._require(accept_final_state, "Accept the final installed state before archiving recovery")
    phase = record["phase"]
    update._require(phase in {"active", "rolled-back"}, "Recover the interrupted transaction first")
    db = data_dir / DATABASE
    no_sidecars(db)
    selected = "after" if phase == "active" else "rollback"
    check_schema(db, record["schema_after"] if phase == "active" else record["schema_before"])
    paths = files(generation, db, work)
    for key in ("binary", "release"):
        update._require(file_digest(paths[key][0]) == record["files"][key][selected],
                        "Installed executable or release changed; do not finalize")
    for key, (_target, old, _new, _mode) in paths.items():
        update._require(file_digest(old) == record["files"][key]["rollback"], "Recovery data is damaged")
    guard()
    current = generation / JOURNAL
    archive = work / "maintenance-final.json"
    archived_journal = update._read(current, update.MAX_JSON)
    if os.path.lexists(archive):
        update._require(update._read(archive, update.MAX_JSON) == archived_journal,
                        "Another recovery record occupies the archive path")
    else:
        archive_once(archive, archived_journal)
    update._fsync_dir(work)
    current.unlink()
    update._fsync_dir(generation)
    return {"phase": "finalized", "accepted_phase": phase, "recovery_directory": str(work)}


def verify_installed_prefix(candidate, version, digest):
    info = subprocess.run([str(candidate), "migration-prefix-digest", str(version)],
                          cwd=candidate.parent, env={"PATH": os.defpath, "LANG": "C.UTF-8"},
                          capture_output=True, text=True, check=True, timeout=8)
    update._require(info.stdout.strip() == digest, "Signed candidate rewrites the installed migration history")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--prefix", type=Path, required=True)
    parser.add_argument("--unit", default=UNIT, help="exact managed Audiofonyx service name")
    parser.add_argument("--installer-transaction", action="store_true")
    action = parser.add_subparsers(dest="action", required=True)
    apply = action.add_parser("activate")
    for field in ("expect-current", "expect-version", "bundle", "manifest", "signature"):
        apply.add_argument("--" + field, required=True)
    apply.add_argument("--verify-prefix", action="store_true")
    revert = action.add_parser("rollback")
    revert.add_argument("--accept-data-loss", action="store_true")
    finish = action.add_parser("finalize")
    finish.add_argument("--accept-final-state", action="store_true")
    action.add_parser("status")
    args = parser.parse_args()
    update._allow_native(system=True)
    update._require(re.fullmatch(r"audiofonyx(?:-[a-z0-9-]{1,48})?\.service", args.unit), "Invalid Audiofonyx unit name")
    native = runpy.run_path(str(BASE / "native-install.py"))
    prefix = args.prefix.absolute()
    update._require(prefix.resolve() == prefix, "Use a canonical installed prefix")
    update._owned(prefix, stat.S_ISDIR, private=True)
    state = update._json(update._read(prefix / "active.json", update.MAX_JSON))
    update._require(isinstance(state, dict) and isinstance(state.get("current"), str) and
                    state["current"] == Path(state["current"]).name, "Invalid installed generation")
    generation = prefix / state["current"]
    data_dir = native["data_directory"](prefix, generation)
    def guard():
        require_guard(prefix, args.unit)
    guard()
    with PREFLIGHT["stopped_installation"](generation, data_dir, native) as generation:
        if args.installer_transaction:
            update._require(not os.path.lexists(generation / ".native-web-schema-v2.json") and
                            not os.path.lexists(data_dir / "updates" / "apply-pending.json"),
                            "A web update or its recovery is pending")
        if args.action == "activate":
            result = activate(generation, data_dir, args, native, guard,
                              verify_prefix=verify_installed_prefix if args.verify_prefix else None)
        elif args.action == "rollback":
            result = rollback(generation, data_dir, guard, accept_data_loss=args.accept_data_loss)
        elif args.action == "finalize":
            result = finalize(generation, data_dir, guard, accept_final_state=args.accept_final_state)
        else:
            result = load(generation, data_dir)[0]
    print(json.dumps(result, sort_keys=True))


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, sqlite3.Error, subprocess.SubprocessError) as error:
        sys.exit(f"Schema maintenance stopped; keep the systemd barrier in place: {error}")
