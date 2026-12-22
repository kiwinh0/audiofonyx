"""Opt-in protocol v2 for a separately installed, privileged-owned launcher.

The application and its service account remain unprivileged. The launcher
accepts only signed archives and private queue data. The installation flock
must already be held while these functions execute.
"""

from argparse import Namespace
import os
from pathlib import Path
import platform
import stat
import subprocess

import native_schema_maintenance as maintenance
import native_update_apply as update

CAPABILITY = "migrate-clone-v2"
REQUEST = ".native-web-schema-v2.json"
VERIFIED = ".native-web-schema-v2-ready.json"


def trusted_launcher(path):
    path = Path(path)
    update._require(path.is_absolute() and path.resolve() == path and path.suffix == ".pyz",
                    "Schema updates require a separately installed supervisor archive")
    for item in (path, *path.parents):
        info = item.lstat()
        proper_type = stat.S_ISREG(info.st_mode) if item == path else stat.S_ISDIR(info.st_mode)
        update._require(proper_type and info.st_uid == 0 and not info.st_mode & 0o022,
                        "Schema supervisor and all ancestors must be root-owned and nonwritable")


def _version_request(generation):
    path = generation / REQUEST
    if not os.path.lexists(path):
        return None
    record = update._json(update._read(path, update.MAX_JSON))
    update._require(type(record) is dict and set(record) == {"before", "after"} and
                    all(isinstance(record[k], str) for k in ("before", "after")) and
                    update._version(record["after"]) > update._version(record["before"]),
                    "Invalid schema supervisor transaction identity")
    return record


def _unlink(path):
    path.unlink(missing_ok=True)
    update._fsync_dir(path.parent)


def _installed_version(generation):
    return update._identity(update._read(generation / "release.json", update.MAX_JSON))["version"]


def _assert_active(generation, record):
    _, data = record
    for name in ("binary", "release"):
        paths = {"binary": "audiofonyx", "release": "release.json"}
        expected = data["files"][name]["after"]
        update._require(maintenance.file_digest(generation / paths[name]) == expected,
                        "Previously committed schema transaction identity changed")


def recover_before_start(generation, data_dir, guard):
    """Recover interrupted pre-exposure changes; never restore an active DB."""
    marker = _version_request(generation)
    journal = generation / maintenance.JOURNAL
    if not os.path.lexists(journal):
        _unlink(generation / REQUEST)
        return
    record, work = maintenance.load(generation, data_dir)
    if marker is None:
        update._require(record["phase"] in {"active", "rolled-back"},
                        "Interrupted manual schema maintenance must be recovered first")
        return
    phase = record["phase"]
    if phase in {"switching", "rolling-back"}:
        maintenance.rollback(generation, data_dir, guard)
        phase = "rolled-back"
    if phase == "rolled-back":
        update._require(_installed_version(generation) == marker["before"], "Wrong restored release")
        maintenance.finalize(generation, data_dir, guard, accept_final_state=True)
        _unlink(generation / REQUEST)
        return
    update._require(phase == "active" and _installed_version(generation) == marker["after"],
                    "Wrong committed release; assisted recovery required")
    _assert_active(generation, (work, record))


def remember_ready(generation, data_dir, observed_version):
    """Called after the exact version and health have answered on startup."""
    marker = _version_request(generation)
    if marker is None:
        return
    record, work = maintenance.load(generation, data_dir)
    update._require(record["phase"] == "active" and marker["after"] == observed_version,
                    "Unexpected version after schema upgrade")
    _assert_active(generation, (work, record))
    update._replace(work / VERIFIED, update._encoded(marker), 0o600)


def finalize_before_next_update(generation, data_dir, guard):
    """Archive accepted recovery only after observed healthy web activation."""
    if not os.path.lexists(generation / maintenance.JOURNAL):
        return
    marker = _version_request(generation)
    record, work = maintenance.load(generation, data_dir)
    update._require(marker is not None and record["phase"] == "active" and
                    update._json(update._read(work / VERIFIED, update.MAX_JSON)) == marker,
                    "Finish the prior schema maintenance before another update")
    maintenance.finalize(generation, data_dir, guard, accept_final_state=True)
    _unlink(generation / REQUEST)


def verify_prefix(candidate, schema, prior_digest):
    update._require(type(schema) is int and schema > 0 and update._digest(prior_digest),
                    "Invalid installed migration history")
    output = subprocess.run(
        [str(candidate), "migration-prefix-digest", str(schema)],
        cwd=candidate.parent, env={"PATH": os.defpath, "LANG": "C.UTF-8"},
        capture_output=True, check=True, timeout=8, text=True,
    ).stdout.strip()
    update._require(output == prior_digest, "Signed candidate rewrites the installed migration history")


def apply(generation, data_dir, target, native, verify_staged, guard):
    """Migrate only a staged, authenticated, explicit newer release."""
    prior = _installed_version(generation)
    update._require(update._version(target) > update._version(prior), "Refusing an older or equal release")
    update._require(not os.path.lexists(generation / REQUEST), "Previous schema transaction is pending")
    guard()
    # Independently validate the staged archive before entering the migration
    # transaction. The maintenance path below re-verifies it under the same lock.
    verify_staged(target)
    arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
    update._require(arch is not None, "Unsupported managed migration architecture")
    stage = data_dir / "updates" / target
    update._require(stage.resolve() == stage, "Staging path may not contain symlinks")
    update._owned(stage.parent, stat.S_ISDIR, private=True)
    update._owned(stage, stat.S_ISDIR, private=True)
    args = Namespace(expect_current=prior, expect_version=target,
                     manifest=stage / "audiofonyx-release.json",
                     signature=stage / "audiofonyx-release.json.sig",
                     bundle=stage / f"audiofonyx-linux-{arch}.tar.gz")
    # Write ownership of this transaction before changing any installed files.
    update._replace(generation / REQUEST, update._encoded({"before": prior, "after": target}), 0o600)
    return maintenance.activate(generation, data_dir, args, native, guard, verify_empty=native["probe_empty"],
                                verify_prefix=verify_prefix)
