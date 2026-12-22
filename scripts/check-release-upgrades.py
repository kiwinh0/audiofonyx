#!/usr/bin/env python3
"""Fail closed unless a beta's historic migration and reviewed routes agree."""

import argparse
import hashlib
import importlib
import json
from pathlib import Path
import re
import subprocess
import sys
import urllib.error

ROOT = Path(__file__).resolve().parents[1]
SQL = "internal/database/migrations"
BASELINES = "docs/release-upgrade-baselines.json"
WORKLOAD = ("cmd", "internal", "web", "scripts", "install.sh", "go.mod", "go.sum", "Makefile",
            "Dockerfile", "Dockerfile.ghcr", ".github/workflows/release-beta.yml")
BETA = re.compile(r"v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})-beta\.([1-9][0-9]{0,8})")
SHA = re.compile(r"[0-9a-f]{64}")
COMMIT = re.compile(r"[0-9a-f]{40}")
NAME = re.compile(r"([0-9]+)_[a-zA-Z0-9_-]+\.sql")
ARCH = {"amd64", "arm64"}
OBSERVATIONS = {
    "same-schema": ("signed-package", "existing-admin-and-media", "exact-restart", "recovery-copy"),
    "default-refusal": ("same-schema-guard", "original-version", "unchanged-db"),
    "offline-maintenance": ("signed-package", "verified-backup", "existing-admin-and-media", "exact-restart", "rollback"),
    "schema-supervisor-opt-in": ("signed-package", "explicit-opt-in-and-consent", "existing-admin-and-media",
                                 "exact-restart", "rollback"),
}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT, timeout=15)


def version(value):
    match = BETA.fullmatch(value) if isinstance(value, str) else None
    require(match, f"Not a canonical beta tag: {value}")
    return tuple(map(int, match.groups()))


def revision(value):
    require(value == "HEAD" or isinstance(value, str) and COMMIT.fullmatch(value),
            "Use HEAD or a full commit ID")
    return git("rev-parse", "--verify", value + "^{commit}").decode().strip()


def fields(items):
    result = {}
    for key, value in items:
        require(key not in result, f"Duplicate evidence field: {key}")
        result[key] = value
    return result


def blob(commit, path, mode="100644"):
    # Reject symlinks, submodules and executable metadata, even if their Git
    # bytes happen to have the expected shape.
    tree = git("ls-tree", commit, "--", path).decode().splitlines()
    require(len(tree) == 1 and tree[0].startswith(f"{mode} blob ") and tree[0].endswith("\t" + path),
            f"Missing or nonregular review file: {path} at {commit}")
    return git("show", f"{commit}:{path}")


def migrations(commit):
    entries = git("ls-tree", "-r", "--name-only", commit, "--", SQL + "/").decode().splitlines()
    selected = {}
    for file in entries:
        if not file.endswith(".sql"):
            continue
        name = file.removeprefix(SQL + "/")
        match = NAME.fullmatch(name)
        require(match is not None, f"Unexpected migration path: {file}")
        number = int(match[1])
        require(number > 0 and number not in selected, f"Invalid or duplicate migration: {name}")
        selected[number] = (number, name, blob(commit, file))
    require(selected, f"No embedded migrations at {commit}")
    return tuple(selected[number] for number in sorted(selected))


def digest(migration_set):
    # Same serialization as internal/database.digestMigrations.
    result = hashlib.sha256()
    for number, name, body in migration_set:
        name = name.encode()
        result.update(str(number).encode() + b":" + str(len(name)).encode() + b":" + name
                      + b":" + str(len(body)).encode() + b":" + body)
    return result.hexdigest()


def workload_digest(commit):
    return hashlib.sha256(git("ls-tree", "-z", commit, "--", *WORKLOAD)).hexdigest()


def ancestry(older, newer):
    try:
        git("merge-base", "--is-ancestor", older, newer)
    except subprocess.CalledProcessError:
        raise ValueError(f"{older} is not an ancestor of {newer}") from None


def routes(old, new, launcher):
    require(new[:len(old)] == old, "Candidate deletes, inserts into, or rewrites applied SQL")
    require(launcher in {"same-schema-v1", "schema-v2-opt-in"}, "Unknown historical launcher policy")
    if old == new:
        return ("same-schema",)
    result = ("default-refusal", "offline-maintenance")
    return (*result, "schema-supervisor-opt-in") if launcher == "schema-v2-opt-in" else result


def historical(candidate, target, verify_published=False):
    catalog = json.loads(blob(candidate, BASELINES), object_pairs_hook=fields)
    require(type(catalog) is dict, "Invalid historical baseline catalog")
    prior = {tag for tag in git("tag", "--list").decode().splitlines()
             if BETA.fullmatch(tag) and version(tag) < version(target)}
    known = {tag for tag in catalog if version(tag) < version(target)}
    require(known and known == prior,
            f"Historical beta tags do not match review baselines: missing={sorted(prior-known)}, stale={sorted(known-prior)}")
    current = migrations(candidate)
    matrix = {}
    for tag in sorted(known, key=version):
        pin = catalog[tag]
        require(type(pin) is dict and set(pin) ==
                {"commit", "launcher", "manifest_sha256", "amd64_sha256", "arm64_sha256"},
                f"Invalid baseline fields: {tag}")
        require(isinstance(pin["commit"], str) and COMMIT.fullmatch(pin["commit"]) and all(
            isinstance(pin[name], str) and SHA.fullmatch(pin[name])
            for name in ("manifest_sha256", "amd64_sha256", "arm64_sha256")),
            f"Invalid baseline pin: {tag}")
        require(git("rev-parse", "--verify", f"refs/tags/{tag}^{{commit}}").decode().strip() == pin["commit"],
                f"Historical tag was moved: {tag}")
        ancestry(pin["commit"], candidate)
        old = migrations(pin["commit"])
        matrix[tag] = dict(pin, schema=old[-1][0], migration_digest=digest(old),
                           routes=routes(old, current, pin["launcher"]))
        if verify_published:
            verify_manifest(tag, pin)
    return current, matrix


def verify_manifest(tag, pin):
    # Verify original publisher bytes with their historical public key,
    # never credentials or a replacement key adjacent to the download.
    ghcr = importlib.import_module("prepare-ghcr-release")
    current = ghcr.public_metadata(tag)
    sizes = ghcr.validated_sizes(tag, current)
    manifest = ghcr.remote_bytes(tag, ghcr.MANIFEST, sizes[ghcr.MANIFEST])
    signature = ghcr.remote_bytes(tag, ghcr.SIGNATURE, sizes[ghcr.SIGNATURE])
    require(hashlib.sha256(manifest).hexdigest() == pin["manifest_sha256"], f"Published manifest changed: {tag}")
    install = blob(pin["commit"], "install.sh", mode="100755")
    key = re.search(rb'OFFICIAL_PUBLIC_KEY_PEM = b"""(-----BEGIN PUBLIC KEY-----\n.+?-----END PUBLIC KEY-----\n)"""',
                    install, re.S)
    require(key, f"Historical publisher public key not found: {tag}")
    assets = ghcr.installer.signed_release(manifest, signature, key[1], tag)
    for arch in sorted(ARCH):
        name = f"audiofonyx-linux-{arch}.tar.gz"
        require(assets[name] == {"sha256": pin[f"{arch}_sha256"], "size": sizes[name]},
                f"Published signed {arch} package changed: {tag}")


def check_receipt(payload, candidate, target, current, matrix):
    require(type(payload) is dict and set(payload) ==
            {"target", "tested_commit", "schema", "migration_digest", "workload_digest", "trials"},
            "Invalid upgrade receipt fields")
    tested = payload["tested_commit"]
    require(isinstance(tested, str) and COMMIT.fullmatch(tested), "Receipt needs the exact tested commit")
    ancestry(tested, candidate)
    expected_workload = workload_digest(candidate)
    require(payload["target"] == target and payload["schema"] == current[-1][0] and
            payload["migration_digest"] == digest(current) and
            payload["workload_digest"] == expected_workload == workload_digest(tested),
            "Upgrade evidence does not match candidate schema and runtime sources")
    require(type(payload["trials"]) is list, "Invalid upgrade trials")
    missing = {(tag, route) for tag, old in matrix.items() for route in old["routes"]}
    for trial in payload["trials"]:
        require(type(trial) is dict and set(trial) ==
                {"from", "from_commit", "arch", "base_archive_sha256", "route", "observations",
                 "candidate_archive_sha256", "fixture", "report", "report_sha256"}, "Invalid upgrade trial fields")
        tag, route, arch = trial["from"], trial["route"], trial["arch"]
        require(all(isinstance(value, str) for value in (tag, route, arch)) and
                (tag, route) in missing and arch in ARCH, "Unexpected or duplicate upgrade trial")
        old = matrix[tag]
        require(trial["from_commit"] == old["commit"] and trial["base_archive_sha256"] == old[f"{arch}_sha256"],
                "Trial is not bound to the published source package")
        archive = trial["candidate_archive_sha256"]
        require(trial["fixture"] == "debian13-systemd" and isinstance(archive, str) and SHA.fullmatch(archive),
                "A signed candidate archive and real isolated Debian systemd fixture are required")
        require(trial["observations"] == list(OBSERVATIONS[route]), f"Missing required observations: {tag} {route}")
        path = trial["report"]
        require(isinstance(path, str) and re.fullmatch(r"docs/release-upgrade-evidence/[a-zA-Z0-9._-]+\.md", path),
                "A tracked maintainer report is required")
        report = blob(candidate, path)
        require(100 <= len(report) <= 64 << 10 and
                hashlib.sha256(report).hexdigest() == trial["report_sha256"] and
                all(value.encode() in report for value in (tag, route, arch, tested, archive,
                                                            old[f"{arch}_sha256"])),
                "Trial report is missing, altered, or not specific to this route")
        missing.remove((tag, route))
    require(not missing, f"Missing direct upgrade rehearsals: {sorted(missing)}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", required=True, help="prospective canonical release tag")
    parser.add_argument("--candidate", default="HEAD", help="HEAD or exact candidate commit")
    parser.add_argument("--audit-only", action="store_true", help="print expectations, never authorizes drafting")
    parser.add_argument("--verify-published", action="store_true", help="verify pinned prior published signatures over HTTPS")
    args = parser.parse_args()
    version(args.version)
    candidate = revision(args.candidate)
    new, matrix = historical(candidate, args.version, args.verify_published)
    print(json.dumps({"candidate": candidate, "target": args.version, "schema": new[-1][0],
                      "migration_digest": digest(new), "workload_digest": workload_digest(candidate),
                      "historical": matrix}, indent=2, sort_keys=True))
    if args.audit_only:
        print("Audit only: this command does not approve any release.")
        return
    receipt = f"docs/release-upgrade-evidence/{args.version}.json"
    check_receipt(json.loads(blob(candidate, receipt), object_pairs_hook=fields), candidate, args.version, new, matrix)
    print("Release upgrade evidence is bound to this candidate; protected reviewer approval is still required.")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.SubprocessError, urllib.error.URLError) as error:
        print(f"Release upgrade gate refused: {error}", file=sys.stderr)
        raise SystemExit(1) from error
