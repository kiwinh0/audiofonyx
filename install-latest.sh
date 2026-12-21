#!/usr/bin/env bash
# Run only a signature-verified Audiofonyx launcher for an official beta.
set -euo pipefail
umask 077
exec python3 -I - "$@" <<'PY'
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import subprocess
import sys
import tempfile
import time
from urllib.parse import urlsplit
from urllib.request import build_opener, HTTPRedirectHandler, ProxyHandler, Request

API = "https://api.github.com/repos/kiwinh0/audiofonyx/releases"
ASSETS = "https://github.com/kiwinh0/audiofonyx/releases/download/"
ASSET_HOSTS = frozenset({"github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com"})
BETA = re.compile(r"v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})-beta\.([1-9][0-9]{0,8})")
BOOTSTRAP_LIMIT = 32768
BOOTSTRAP_NAME = "audiofonyx-launcher.pyz"
# Set through the independently reviewed publisher key provisioning process.
OFFICIAL_PUBLIC_KEY_PEM = b""


def require(condition, message):
    if not condition:
        raise ValueError(message)


def allowed(url, hosts):
    u = urlsplit(url)
    return (u.scheme == "https" and u.hostname in hosts and u.port in (None, 443)
            and u.username is None and u.password is None)


class Redirects(HTTPRedirectHandler):
    max_redirections = 5
    def __init__(self, hosts):
        self.hosts = hosts

    def redirect_request(self, req, fp, code, msg, headers, newurl):
        require(allowed(newurl, self.hosts), "Unexpected GitHub release redirect")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


def fetch(url, limit, hosts, redirects=False, accept="application/octet-stream"):
    require(allowed(url, hosts), "Unexpected GitHub HTTPS origin")
    opener = build_opener(ProxyHandler({}), Redirects(hosts if redirects else frozenset()))
    request = Request(url, headers={"Accept": accept, "User-Agent": "Audiofonyx-install-latest"})
    with opener.open(request, timeout=12) as result:
        require(result.status == 200 and allowed(result.geturl(), hosts), "Unexpected release response")
        raw = bytearray()
        deadline = time.monotonic() + 40
        while len(raw) <= limit:
            require(time.monotonic() < deadline, "GitHub response exceeded time limit")
            chunk = result.read1(min(65536, limit + 1 - len(raw)))
            if not chunk:
                break
            raw.extend(chunk)
    require(0 < len(raw) <= limit, "GitHub response exceeds the accepted size")
    return bytes(raw)


def latest_beta():
    candidates = set()
    for page in range(1, 6):
        raw = fetch(f"{API}?per_page=100&page={page}", 8 << 20, {"api.github.com"},
                    accept="application/vnd.github+json")
        records = json.loads(raw)
        require(type(records) is list and len(records) <= 100, "Unexpected GitHub releases listing")
        for record in records:
            require(type(record) is dict, "Unexpected GitHub release record")
            tag = record.get("tag_name")
            if record.get("draft") is False and record.get("prerelease") is True and isinstance(tag, str):
                version = BETA.fullmatch(tag)
                if version:
                    candidates.add((tuple(map(int, version.groups())), tag))
        if len(records) < 100:
            require(candidates, "No published Audiofonyx beta was found")
            return max(candidates)[1]
    raise ValueError("GitHub release listing did not fit the discovery limit")


def verified_launcher(tag, key, work):
    base = ASSETS + tag + "/"
    metadata = fetch(base + "audiofonyx-bootstrap.txt", 1024, ASSET_HOSTS, True)
    signature = fetch(base + "audiofonyx-bootstrap.txt.sig", 64, ASSET_HOSTS, True)
    require(len(signature) == 64, "Expected raw Ed25519 signature")
    for filename, content in (("bootstrap.txt", metadata), ("bootstrap.sig", signature), ("trusted.pem", key)):
        (work / filename).write_bytes(content)
    child = {"cwd": work, "env": {"PATH": os.defpath, "LANG": "C"}, "capture_output": True, "timeout": 10}
    result = subprocess.run(["openssl", "pkey", "-pubin", "-in", "trusted.pem",
                             "-outform", "DER", "-out", "trusted.der"], **child)
    require(result.returncode == 0, "Invalid trusted key")
    der = (work / "trusted.der").read_bytes()
    require(len(der) == 44 and der.startswith(bytes.fromhex("302a300506032b6570032100")),
            "Trusted key must be an Ed25519 PEM public key")
    result = subprocess.run(["openssl", "pkeyutl", "-verify", "-pubin", "-keyform", "DER",
                             "-inkey", "trusted.der", "-rawin", "-in", "bootstrap.txt",
                             "-sigfile", "bootstrap.sig"], **child)
    require(result.returncode == 0, "Bootstrap signature verification failed")
    match = re.fullmatch(rb"([^ ]+) ([1-9][0-9]{0,4}) ([a-f0-9]{64}) audiofonyx-launcher\.pyz\n", metadata)
    require(match and match[1] == tag.encode("ascii"), "Signed bootstrap does not match the discovered beta")
    size = int(match[2])
    require(size <= BOOTSTRAP_LIMIT, "Signed bootstrap exceeds the size limit")
    payload = fetch(base + BOOTSTRAP_NAME, size, ASSET_HOSTS, True)
    require(len(payload) == size and hashlib.sha256(payload).hexdigest().encode("ascii") == match[3],
            "Bootstrap size or checksum does not match the authenticated metadata")
    launcher = work / BOOTSTRAP_NAME
    launcher.write_bytes(payload)
    return launcher


def main():
    parser = argparse.ArgumentParser(description="Install the newest published and signed Audiofonyx beta")
    parser.add_argument("--trusted-key", type=Path,
                        help="independently obtained publisher Ed25519 public key (PEM)")
    args = parser.parse_args()
    require(sys.version_info >= (3, 11) and platform.system() == "Linux" and os.getuid() != 0,
            "Python 3.11+ and unprivileged Linux are required")
    if args.trusted_key is None:
        key = OFFICIAL_PUBLIC_KEY_PEM
        require(key, "Official publisher key is not provisioned; refusing to discover or install a release")
    else:
        require(args.trusted_key.is_file() and not args.trusted_key.is_symlink(),
                "Use a regular independently obtained trusted public key file")
        with args.trusted_key.open("rb") as file:
            key = file.read(8193)
    require(0 < len(key) <= 8192, "Invalid trusted key size")
    with tempfile.TemporaryDirectory(prefix="audiofonyx-latest-") as directory:
        work = Path(directory)
        tag = latest_beta()
        launcher = verified_launcher(tag, key, work)
        print(f"Installing verified Audiofonyx {tag}", flush=True)
        return subprocess.run([sys.executable, "-I", str(launcher), "install", "--github-release", tag,
                               "--trusted-key", str(work / "trusted.pem")]).returncode


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, ValueError, subprocess.SubprocessError) as err:
        print(f"audiofonyx: {err}", file=sys.stderr)
        sys.exit(1)
PY
