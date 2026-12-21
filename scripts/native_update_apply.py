"""Journal-aware signed native update and repair transaction.

The system supervisor and CLI hold the installation lock. Both paths
independently authenticate candidates, preserve the previous executable and
SQLite snapshot, and recover incomplete executable/identity switches.
"""

from dataclasses import dataclass
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import secrets
import shutil
import stat

from native_update_snapshot import make_snapshot

JOURNAL = ".native-update-journal.json"
MARK = ".audiofonyx-native-install"
MAX_EXEC = 96 << 20
MAX_JSON = 16 << 10
BETA = re.compile(r"v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})-beta\.(0|[1-9][0-9]{0,8})")
STABLE = re.compile(r"v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})")
DIGEST = re.compile(r"[a-f0-9]{64}")


@dataclass(frozen=True)
class VerifiedCandidate:
    # Produced only by the caller's independent signed-manifest/archive verifier.
    version: str
    archive_sha256: str
    executable: bytes


@dataclass(frozen=True)
class BuildIdentity:
    version: str
    migration_sha256: str


def _require(ok, message):
    if not ok:
        raise ValueError(message)


def _beta(version):
    parsed = BETA.fullmatch(version) if isinstance(version, str) else None
    _require(parsed is not None, "A canonical beta version is required")
    return tuple(map(int, parsed.groups()))


def _version(version, system=False):
    if system and isinstance(version, str):
        stable = STABLE.fullmatch(version)
        if stable:
            return (*map(int, stable.groups()), 1, 0)
    major, minor, patch, beta = _beta(version)
    return major, minor, patch, 0, beta


def _digest(value):
    return isinstance(value, str) and DIGEST.fullmatch(value) is not None


def _sha(data):
    return hashlib.sha256(data).hexdigest()


def _owned(path, kind, private=False):
    st = path.lstat()
    _require(st.st_uid == os.getuid() and kind(st.st_mode), f"Unsafe {path.name}")
    if private:
        _require(stat.S_IMODE(st.st_mode) == 0o700, f"Private mode required for {path.name}")
    return st


def _read(path, limit):
    before = _owned(path, stat.S_ISREG)
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW)
    with os.fdopen(fd, "rb") as file:
        _require(os.path.samestat(before, os.fstat(file.fileno())), "File changed on open")
        data = file.read(limit + 1)
    _require(0 < len(data) <= limit, "Unexpected file size")
    return data


def _json(data):
    def pairs(values):
        result = {}
        for key, value in values:
            _require(key not in result, "Duplicate JSON field")
            result[key] = value
        return result
    return json.loads(data, object_pairs_hook=pairs)


def _encoded(data):
    return (json.dumps(data, sort_keys=True, separators=(",", ":")) + "\n").encode()


def _fsync_dir(path):
    fd = os.open(path, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def _write_fd(fd, data, mode):
    with os.fdopen(fd, "wb") as file:
        os.fchmod(file.fileno(), mode)
        file.write(data)
        file.flush()
        os.fsync(file.fileno())


def _create(path, data, mode):
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, mode)
    _write_fd(fd, data, mode)


def _replace(path, data, mode):
    pending = path.with_name(".update-write-" + secrets.token_hex(8))
    # Do not clean up a path that we failed to reserve ourselves.
    fd = os.open(pending, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, mode)
    try:
        _write_fd(fd, data, mode)
        os.replace(pending, path)
        _fsync_dir(path.parent)
    finally:
        pending.unlink(missing_ok=True)


def _generation(path, data_dir=None):
    path = Path(path).absolute()
    _require(path.resolve() == path and re.fullmatch(r"generation-[a-f0-9]{16}", path.name),
             "Managed generation required")
    root = path.parent
    _owned(root, stat.S_ISDIR, private=True)
    _owned(path, stat.S_ISDIR, private=True)
    _owned(data_dir or path / "data", stat.S_ISDIR, private=True)
    _require(_json(_read(root / MARK, MAX_JSON)) == {"format": 2, "update_protocol": "same-schema-v1"},
             "Requires a journal-aware managed launcher")
    state = _json(_read(root / "active.json", MAX_JSON))
    _require(isinstance(state, dict) and set(state) == {"current", "previous"} and
             state["current"] == path.name, "Generation is not active")
    return path


def _allow_native(system=False):
    _require(platform.system() == "Linux" and os.geteuid() != 0, "Unprivileged Linux only")
    _require(platform.freedesktop_os_release().get("ID") in ({"debian", "ubuntu"} if system else {"debian"}), "Managed Debian only (Ubuntu system CLI is also supported)")
    _require(not (os.environ.get("container", "").lower() in {"docker", "podman", "oci"} or
                 any(os.path.lexists(p) for p in ("/.dockerenv", "/run/.containerenv"))),
             "Container packages are not managed by the native updater")


def apply_same_schema(generation, expected_version, verify_staged, probe, preflight_empty, *, data_dir=None, repair=False, system=False):
    """Apply under caller's existing managed flock; no real service is started.

    verify_staged(expected_version) returns VerifiedCandidate for authenticated
    exact bytes. probe(executable) returns BuildIdentity, issuing only offline
    version/digest checks. preflight_empty(executable, empty_data, version)
    returns True only for healthy isolated startup; bound all subprocesses.
    """
    _allow_native(system)
    return _apply(generation, expected_version, verify_staged, probe, preflight_empty, data_dir=data_dir, repair=repair, system=system)


def recover_same_schema(generation, *, data_dir=None, system=False):
    """Run before managed serve/apply; restores only an uncommitted executable and identity."""
    _allow_native(system)
    return _recover(_generation(generation, data_dir))


def _identity(data, system=False):
    info = _json(data)
    _require(isinstance(info, dict) and set(info) == {"sha256", "version"} and
             _digest(info["sha256"]), "Invalid release identity")
    _version(info["version"], system)
    return info


def _journal(generation):
    path = generation / JOURNAL
    if not os.path.lexists(path):
        return None
    j = _json(_read(path, MAX_JSON))
    _require(isinstance(j, dict) and set(j) == {"phase", "transaction", "prior", "selected"} and
             j["phase"] in ("prepared", "committed") and isinstance(j["transaction"], str) and
             re.fullmatch(r"update-[a-f0-9]{16}", j["transaction"]), "Unrecognized update journal")
    for pair in (j["prior"], j["selected"]):
        _require(isinstance(pair, list) and len(pair) == 2 and all(map(_digest, pair)),
                 "Unrecognized update identity pair")
    return j


def _recover(generation):
    j = _journal(generation)
    if j is None:
        return None
    directory = generation / j["transaction"]
    _owned(directory, stat.S_ISDIR, private=True)
    binary, release = generation / "audiofonyx", generation / "release.json"
    observed = [_sha(_read(binary, MAX_EXEC)), _sha(_read(release, MAX_JSON))]
    if j["phase"] == "committed":
        _require(observed == j["selected"], "Committed files do not match journal; stop")
        state = "committed"
    else:
        _require(all(v in (j["prior"][i], j["selected"][i]) for i, v in enumerate(observed)),
                 "Unknown installed identity; manual recovery required")
        previous_binary = _read(directory / "previous-binary", MAX_EXEC)
        previous_release = _read(directory / "previous-release.json", MAX_JSON)
        _require([_sha(previous_binary), _sha(previous_release)] == j["prior"],
                 "Recovery files do not match the journal")
        if observed[0] != j["prior"][0]:
            _replace(binary, previous_binary, 0o700)
        if observed[1] != j["prior"][1]:
            _replace(release, previous_release, 0o600)
        # Recovery is retryable; never restore the database in this helper.
        state = "restored"
    (generation / JOURNAL).unlink()
    _fsync_dir(generation)
    return state


def _apply(generation, expected_version, verify_staged, probe, preflight_empty,
           checkpoint=lambda _phase: None, *, data_dir=None, repair=False, system=False):
    generation = _generation(generation, data_dir)
    _recover(generation)
    binary = generation / "audiofonyx"
    release = generation / "release.json"
    original_binary = _read(binary, MAX_EXEC)
    original_release = _read(release, MAX_JSON)
    original = _identity(original_release, system)
    requested, installed = _version(expected_version, system), _version(original["version"], system)
    _require(requested >= installed, "Refusing an older release")
    candidate = verify_staged(expected_version)
    _require(isinstance(candidate, VerifiedCandidate) and candidate.version == expected_version and
             _digest(candidate.archive_sha256) and isinstance(candidate.executable, bytes) and
             0 < len(candidate.executable) <= MAX_EXEC, "Signed staged release does not match request")
    if requested == installed:
        _require(candidate.archive_sha256 == original["sha256"], "The same release label has a different artifact")
        if candidate.executable == original_binary and not repair:
            return None
        _require(repair, "Installed binary differs; use explicit repair")
    current = None
    if requested != installed:
        current = probe(binary)
        _require(isinstance(current, BuildIdentity) and current.version == original["version"] and
                 _digest(current.migration_sha256), "Current binary identity could not be verified")

    transaction = generation / ("update-" + secrets.token_hex(8))
    transaction.mkdir(mode=0o700)
    try:
        new_binary = transaction / "candidate-binary"
        _create(new_binary, candidate.executable, 0o700)
        result = probe(new_binary)
        _require(isinstance(result, BuildIdentity) and result.version == expected_version and
                 _digest(result.migration_sha256) and (current is None or result.migration_sha256 == current.migration_sha256),
                 "Different build version or migration set; no same-schema update")
        empty = transaction / "preflight-empty"
        empty.mkdir(mode=0o700)
        _require(preflight_empty(new_binary, empty, expected_version) is True,
                 "Candidate failed empty-data health or version verification")
        _require(_read(new_binary, MAX_EXEC) == candidate.executable, "Candidate changed during preflight")
        new_release = _encoded({"sha256": candidate.archive_sha256, "version": expected_version})
        _create(transaction / "previous-binary", original_binary, 0o700)
        _create(transaction / "previous-release.json", original_release, 0o600)
        data = data_dir or generation / "data"
        database = data / "audiofonyx.db"
        if os.path.lexists(database):
            make_snapshot(database, transaction / "database-snapshot.sqlite")
        else:
            _require(not any(data.iterdir()), "Database missing in a non-empty data directory")
        _fsync_dir(transaction)
        _require(_read(binary, MAX_EXEC) == original_binary and _read(release, MAX_JSON) == original_release,
                 "Installed files changed while preparing update")
        j = {"phase": "prepared", "transaction": transaction.name,
             "prior": [_sha(original_binary), _sha(original_release)],
             "selected": [_sha(candidate.executable), _sha(new_release)]}
        _replace(generation / JOURNAL, _encoded(j), 0o600)
        checkpoint("prepared")
        _replace(binary, candidate.executable, 0o700)
        checkpoint("binary_swapped")
        _replace(release, new_release, 0o600)
        checkpoint("release_swapped")
        _require([_sha(_read(binary, MAX_EXEC)), _sha(_read(release, MAX_JSON))] == j["selected"],
                 "Installed candidate did not match the selected identity")
        j["phase"] = "committed"
        _replace(generation / JOURNAL, _encoded(j), 0o600)
        checkpoint("committed")
    except Exception:
        if _journal(generation) is not None:
            _recover(generation)
        else:
            shutil.rmtree(transaction)
        raise
    _recover(generation)
    return transaction
