#!/usr/bin/env python3
"""Verify a published Audiofonyx beta and assemble its OCI runtime context."""
import argparse
import hashlib
import json
import shutil
import sys
import tempfile
import time
from pathlib import Path
from urllib.parse import urlsplit
from urllib.request import Request, build_opener, ProxyHandler, HTTPRedirectHandler

import importlib
installer = importlib.import_module("native-install")

REPO = "kiwinh0/audiofonyx"
API = f"https://api.github.com/repos/{REPO}/releases/tags/"
RELEASE_ROOT = f"https://github.com/{REPO}/releases/download/"
MAX_METADATA = 128 << 10
MANIFEST = "audiofonyx-release.json"
SIGNATURE = MANIFEST + ".sig"
REQUIRED = {MANIFEST, SIGNATURE, *installer.RELEASE_NAMES}


def release_url_allowed(url):
    u = urlsplit(url)
    return (u.scheme == "https" and u.username is None and u.password is None and
            u.port in (None, 443) and u.hostname in {"github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com"})

class ReleaseRedirect(HTTPRedirectHandler):
    max_redirections = 5
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        installer.require(release_url_allowed(newurl), "Release redirect is not an allowed GitHub HTTPS origin")
        return super().redirect_request(req, fp, code, msg, headers, newurl)

def remote_bytes(version, filename, maximum):
    # urllib default TLS validation, no inherited proxies or application credentials.
    opener = build_opener(ProxyHandler({}), ReleaseRedirect())
    with opener.open(RELEASE_ROOT + version + "/" + filename, timeout=15) as result:
        installer.require(release_url_allowed(result.geturl()) and result.status == 200, "Unexpected release response")
        raw = bytearray()
        deadline = time.monotonic() + 90
        while len(raw) <= maximum:
            installer.require(time.monotonic() < deadline, "Release download time limit exceeded")
            part = result.read1(min(65536, maximum + 1 - len(raw)))
            if not part:
                break
            raw.extend(part)
    installer.require(0 < len(raw) <= maximum, "Release exceeds expected size limit")
    return bytes(raw)


def checked_version(tag):
    installer.require(len(tag) <= 64 and installer.BETA_VERSION.fullmatch(tag),
                      "Only signed beta tags are supported; stable signing is not configured")


def public_metadata(tag):
    checked_version(tag)
    request = Request(API + tag, headers={
        "Accept": "application/vnd.github+json",
        "User-Agent": "Audiofonyx-GHCR-release-verifier",
    })
    with installer.REQUEST.open(request, timeout=15) as result:
        installer.require(result.status == 200 and result.geturl() == API + tag,
                          "Unexpected official release API response")
        raw = result.read(MAX_METADATA + 1)
    installer.require(0 < len(raw) <= MAX_METADATA, "Release metadata exceeds limit")
    return json.loads(raw, object_pairs_hook=installer.strict_object)


def validated_sizes(tag, metadata):
    checked_version(tag)
    installer.require(type(metadata) is dict and metadata.get("tag_name") == tag
                      and metadata.get("draft") is False
                      and metadata.get("prerelease") is True
                      and isinstance(metadata.get("published_at"), str)
                      and bool(metadata["published_at"]),
                      "Expected an official, already-published prerelease")
    installer.require(isinstance(metadata.get("assets"), list), "Missing release assets")
    sizes = {}
    for asset in metadata["assets"]:
        if not isinstance(asset, dict) or asset.get("name") not in REQUIRED:
            continue
        name = asset["name"]
        size = asset.get("size")
        installer.require(name not in sizes and asset.get("state") == "uploaded"
                          and asset.get("browser_download_url") ==
                          RELEASE_ROOT + tag + "/" + name
                          and type(size) is int and 0 < size <= installer.MAX_ARCHIVE,
                          "Invalid, duplicate or noncanonical official asset metadata")
        sizes[name] = size
    installer.require(set(sizes) == REQUIRED and sizes[SIGNATURE] == 64
                      and sizes[MANIFEST] <= 32768, "Missing or invalid signed release assets")
    return sizes


def prepare(tag, key, destination, dockerfile, metadata, fetch):
    sizes = validated_sizes(tag, metadata)
    installer.require(not destination.exists() and not destination.is_symlink(),
                      "Runtime context destination must not exist")

    def get(name):
        raw = fetch(tag, name, sizes[name])
        installer.require(len(raw) == sizes[name], "Official asset size changed")
        return raw

    raw = get(MANIFEST)
    sig = get(SIGNATURE)
    signed_assets = installer.signed_release(raw, sig, key, tag)
    with tempfile.TemporaryDirectory(prefix="audiofonyx-ghcr-",
                                     dir=destination.parent) as temp:
        staging = Path(temp)
        context = staging / "runtime"
        context.mkdir(mode=0o700)
        licenses = []
        for arch in ("amd64", "arm64"):
            name = f"audiofonyx-linux-{arch}.tar.gz"
            expected = signed_assets[name]
            installer.require(expected["size"] == sizes[name],
                              "Official asset length differs from signed manifest")
            downloaded = get(name)
            installer.require(hashlib.sha256(downloaded).hexdigest() == expected["sha256"],
                              "Official asset checksum differs from signed manifest")
            archive = staging / name
            archive.write_bytes(downloaded)
            binary, license_bytes = installer.bundle(archive, expected["sha256"], arch)
            target = context / arch
            target.mkdir(mode=0o700)
            target_file = target / "audiofonyx"
            target_file.write_bytes(binary)
            target_file.chmod(0o755)
            licenses.append(license_bytes)
        installer.require(licenses[0] == licenses[1], "Architecture licenses disagree")
        (context / "LICENSE").write_bytes(licenses[0])
        shutil.copyfile(dockerfile, context / "Dockerfile")
        context.rename(destination)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", required=True)
    parser.add_argument("--public-key", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    checked_version(args.version)
    key = installer.bounded_regular(args.public_key, 8192)
    dockerfile = Path(__file__).resolve().parents[1] / "Dockerfile.ghcr"
    prepare(args.version, key, args.output, dockerfile, public_metadata(args.version),
            remote_bytes)
    print("Both signed release architectures verified and staged for OCI image assembly.")


if __name__ == "__main__":
    try:
        main()
    except (OSError, EOFError, ValueError, KeyError) as err:
        print(f"ghcr release verifier: {err}", file=sys.stderr)
        sys.exit(1)
