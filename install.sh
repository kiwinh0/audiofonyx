#!/usr/bin/env bash
# Install a signature-verified Audiofonyx system service.
set -euo pipefail
umask 077
# Parse the complete heredoc before running the installer on a pipe.
{
runner=(python3 -I -)
if (( EUID == 0 )); then
  export PATH=/usr/sbin:/usr/bin:/sbin:/bin
  cd /
  runner=(/usr/bin/python3 -I -)
fi
exec "${runner[@]}" "$@" <<'PY'
import argparse
from contextlib import ExitStack
import hashlib
import ipaddress
import io
import json
import os
from pathlib import Path
import platform
import re
import struct
import subprocess
import sys
import tarfile
import time
import zlib
from urllib.parse import urlsplit
from urllib.error import HTTPError
from urllib.request import build_opener, HTTPRedirectHandler, ProxyHandler, Request

API = "https://api.github.com/repos/kiwinh0/audiofonyx/releases"
ASSETS = "https://github.com/kiwinh0/audiofonyx/releases/download/"
ASSET_HOSTS = frozenset({"github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com"})
STABLE = re.compile(r"v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})")
BETA = re.compile(r"v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})-beta\.([1-9][0-9]{0,8})")
MAX_ARCHIVE = 64 << 20
MAX_BINARY = 96 << 20
RELEASE_NAMES = {"audiofonyx-linux-amd64.tar.gz", "audiofonyx-linux-arm64.tar.gz"}
# Set through the independently reviewed publisher key provisioning process.
OFFICIAL_PUBLIC_KEY_PEM = b"""-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEAlqgMw15gnzgIg7IddEMqEA65Qm5Tliq/0B7BWZAuRvc=
-----END PUBLIC KEY-----
"""


# This reviewed source revision provides the system supervisor even for the
# already-published beta. Each source is authenticated by the installer before
# loading it. Release packages themselves still require the Ed25519 signature.
SYSTEM_SOURCE_COMMIT = "49ca967132a19f3f7ce1fdd9844bfdc8897b6e98"
SYSTEM_SOURCE_HASHES = {
    "system-install.py": "f338b4ed8f325030844f57f7b971157ba5924ae2e9e6c5ae8186898e6d3b7fa4",
    "native-install.py": "82864f1ca1547d6e706bfc3c1e8e48df8a2923d872ac5dc7e727e2cf638882b1",
    "native_update_apply.py": "384ec4c4954aac1cd285a978fc5e0d7dddfb9bb43798721db6f8d4210c8030fc",
    "native_update_snapshot.py": "91dab55056c440330b377f795207be0be6dfb3b3e641d94fbe9ee622ab1e956c",
    "native_web_migration.py": "ced8993d1fd4b2389f2460898e2b7a09c8f871a0124d315bfb5f797e81cb5b63",
    "native-migration-maintenance.py": "891ac90f0c127b6bdbde695080e14e79b67ec3082afda7664552871c676974c9",
    "native-migration-preflight.py": "096455c8bd83da8e0ef054aab1c6d9075aa536ec7e360f29d29a375ab673a473",
}


def system_source(name):
    url = f"https://raw.githubusercontent.com/kiwinh0/audiofonyx/{SYSTEM_SOURCE_COMMIT}/scripts/{name}"
    body = fetch(url, 128 << 10, {"raw.githubusercontent.com"})
    require(hashlib.sha256(body).hexdigest() == SYSTEM_SOURCE_HASHES[name],
            f"System installer source checksum differs: {name}")
    return body


def download_system_archive(tag, key, work, ui=None):
    arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
    require(arch is not None, "Unsupported Linux architecture")
    filename = f"audiofonyx-linux-{arch}.tar.gz"
    base = ASSETS + tag + "/"
    if ui:
        ui.status("Downloading signed release manifest...")
    metadata = fetch(base + "audiofonyx-release.json", 32768, ASSET_HOSTS, True)
    signature = fetch(base + "audiofonyx-release.json.sig", 64, ASSET_HOSTS, True)
    if ui:
        ui.status("Verifying publisher signature...")
    item = signed_release(metadata, signature, key, tag, work)[filename]
    if ui:
        ui.success("Signature verified.")
        ui.status(f"Downloading Audiofonyx for Linux {arch.upper()}...")
    payload = fetch(base + filename, item["size"], ASSET_HOSTS, True)
    if ui:
        ui.status("Verifying checksum and architecture...")
    require(len(payload) == item["size"] and hashlib.sha256(payload).hexdigest() == item["sha256"],
            "Downloaded release archive does not match signed size and checksum")
    archive_binary(payload, arch)
    if ui:
        ui.success("Checksum and architecture verified.")
    path = work / filename
    path.write_bytes(payload)
    return path


def trusted_key(args):
    if args.trusted_key is None:
        key = OFFICIAL_PUBLIC_KEY_PEM
        require(key, "Official publisher key is not provisioned; refusing to discover or install a release")
    else:
        require(args.trusted_key.is_file() and not args.trusted_key.is_symlink(),
                "Use a regular independently obtained trusted public key file")
        with args.trusted_key.open("rb") as file:
            key = file.read(8193)
    require(0 < len(key) <= 8192, "Invalid trusted key size")
    return key


def install_system(args, reader, ui):
    key = trusted_key(args)
    module = {"__name__": "audiofonyx_system_install"}
    ui.status("Checking installer integrity...")
    source = system_source("system-install.py")
    exec(compile(source, "system-install.py", "exec"), module)
    if any(getattr(args, flag, None) for flag in ("enable_schema_updates", "migrate_schema", "finalize_schema")):
        require(callable(module.get("enable_schema_updates")) and
                all(name in SYSTEM_SOURCE_HASHES for name in ("native_web_migration.py",
                    "native-migration-maintenance.py", "native-migration-preflight.py")),
                "Reviewed schema supervisor sources are not pinned in this installer")
    ui.success("Installer manager verified.")
    request = build_opener(ProxyHandler({}), Redirects(frozenset()))
    return module["run"](args, reader, ui, key, system_source,
                         lambda tag, signing_key, work: download_system_archive(tag, signing_key, work, ui),
                         lambda channel: latest_stable() if channel == "stable" else latest_beta(),
                         proxy_pair, ask, port_number, request)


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


def latest_stable():
    try:
        raw = fetch(API + "/latest", 1 << 20, {"api.github.com"},
                    accept="application/vnd.github+json")
    except HTTPError as error:
        if error.code == 404:
            raise ValueError("No stable release is published. Select beta explicitly to install a beta.") from error
        raise
    record = json.loads(raw)
    require(type(record) is dict, "Unexpected GitHub stable release response")
    tag = record.get("tag_name")
    require(record.get("draft") is False and record.get("prerelease") is False and
            isinstance(tag, str) and STABLE.fullmatch(tag), "No matching stable release; beta is not selected automatically.")
    return tag


def latest_beta():
    """Newest release in the beta channel: a beta, or a stable that came after it."""
    candidates = set()
    for page in range(1, 6):
        raw = fetch(f"{API}?per_page=100&page={page}", 8 << 20, {"api.github.com"},
                    accept="application/vnd.github+json")
        records = json.loads(raw)
        require(type(records) is list and len(records) <= 100, "Unexpected GitHub releases listing")
        for record in records:
            require(type(record) is dict, "Unexpected GitHub release record")
            tag = record.get("tag_name")
            if record.get("draft") is False and isinstance(tag, str):
                beta, stable = BETA.fullmatch(tag), STABLE.fullmatch(tag)
                if beta and record.get("prerelease") is True:
                    major, minor, patch, number = map(int, beta.groups())
                    candidates.add(((major, minor, patch, 0, number), tag))
                elif stable and record.get("prerelease") is False:
                    candidates.add(((*map(int, stable.groups()), 1, 0), tag))
        if len(records) < 100:
            require(candidates, "No published Audiofonyx release was found")
            return max(candidates)[1]
    raise ValueError("GitHub release listing did not fit the discovery limit")


def verify_signed_bytes(metadata, signature, key, work, message):
    require(len(signature) == 64, "Expected raw Ed25519 signature")
    for filename, content in (("audiofonyx-release.json", metadata), ("audiofonyx-release.json.sig", signature), ("trusted.pem", key)):
        (work / filename).write_bytes(content)
    child = {"cwd": work, "env": {"PATH": os.defpath, "LANG": "C"}, "capture_output": True, "timeout": 10}
    result = subprocess.run(["openssl", "pkey", "-pubin", "-in", "trusted.pem",
                             "-outform", "DER", "-out", "trusted.der"], **child)
    require(result.returncode == 0, "Invalid trusted key")
    der = (work / "trusted.der").read_bytes()
    require(len(der) == 44 and der.startswith(bytes.fromhex("302a300506032b6570032100")),
            "Trusted key must be an Ed25519 PEM public key")
    result = subprocess.run(["openssl", "pkeyutl", "-verify", "-pubin", "-keyform", "DER",
                             "-inkey", "trusted.der", "-rawin", "-in", "audiofonyx-release.json",
                             "-sigfile", "audiofonyx-release.json.sig"], **child)
    require(result.returncode == 0, message)


def strict_object(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "Duplicate signed release metadata field")
        result[key] = value
    return result

def signed_release(raw, signature, key, version, work):
    channel = "beta" if BETA.fullmatch(version) else "stable"
    verify_signed_bytes(raw, signature, key, work, "Release metadata signature verification failed")
    body = json.loads(raw, object_pairs_hook=strict_object)
    require(type(body) is dict and set(body) == {"schema", "version", "channel", "assets"} and
            type(body["schema"]) is int and body["schema"] == 1 and
            body["version"] == version and body["channel"] == channel,
            "Signed release does not match the requested version and channel")
    assets = body["assets"]
    require(type(assets) is dict and set(assets) == RELEASE_NAMES, "Unexpected signed asset names")
    for item in assets.values():
        require(type(item) is dict and set(item) == {"sha256", "size"} and
                type(item["size"]) is int and 0 < item["size"] <= MAX_ARCHIVE and
                isinstance(item["sha256"], str) and re.fullmatch(r"[a-f0-9]{64}", item["sha256"]),
                "Invalid signed asset metadata")
    return assets

def archive_binary(raw, arch):
    # Keep in sync with the native installer's signed two-entry USTAR contract.
    d = zlib.decompressobj(31)
    unpacked = d.decompress(raw, MAX_BINARY + (1 << 20))
    require(d.eof and not d.unused_data and not d.unconsumed_tail, "Invalid or oversized gzip bundle")
    expected = [("audiofonyx", 0o755, MAX_BINARY), ("LICENSE", 0o644, 65536)]
    result = []
    end = 0
    with tarfile.open(fileobj=io.BytesIO(unpacked), mode="r:") as archive:
        for name, mode, limit in expected:
            item = archive.next()
            require(item and item.offset == end and item.offset_data == end + 512 and
                    unpacked[end+257:end+265] == b"ustar\x0000" and
                    item.name == name and item.type == tarfile.REGTYPE and item.mode == mode and
                    1 <= item.size <= limit, "Unexpected USTAR entry")
            result.append(archive.extractfile(item).read())
            end = item.offset_data + ((item.size + 511) // 512) * 512
        require(len(unpacked) >= end+1024 and not any(unpacked[end:]), "Unexpected extra archive data")
    binary = result[0]
    machine = {"amd64": 62, "arm64": 183}[arch]
    require(len(binary) >= 64 and binary[:7] == b"\x7fELF\x02\x01\x01" and machine and
            struct.unpack_from("<HH", binary, 16) == (2, machine), "Wrong static ELF architecture")
    phoff = struct.unpack_from("<Q", binary, 32)[0]
    size, count = struct.unpack_from("<HH", binary, 54)
    require(size == 56 and 0 < count <= 96 and 64 <= phoff <= len(binary) - size*count,
            "Invalid ELF program headers")
    kinds = [struct.unpack_from("<I", binary, phoff + i*size)[0] for i in range(count)]
    require(1 in kinds and not ({2,3} & set(kinds)), "Only static executables accepted")
    return binary


def port_number(raw):
    if not re.fullmatch(r"[0-9]{1,5}", raw) or not 1 <= int(raw) <= 65535:
        raise argparse.ArgumentTypeError("port must be a whole number from 1 to 65535")
    return int(raw)


class Terminal:
    # Compact ASCII wordmark, sized for a normal 80-column console.
    WORDMARK = (
        r"     _             _ _        __",
        r"    / \  _   _  __| (_) ___  / _| ___  _ __  _   ___  __",
        r"   / _ \| | | |/ _` | |/ _ \| |_ / _ \| '_ \| | | \ \/ /",
        r"  / ___ \ |_| | (_| | | (_) |  _| (_) | | | | |_| |>  <",
        r" /_/   \_\__,_|\__,_|_|\___/|_|  \___/|_| |_|\__, /_/\_\ ",
        r"                                             |___/",
    )
    BLUE = "1;94"
    CYAN = "1;96"
    GREEN = "1;92"
    GRAY = "90"
    RED = "1;91"
    BOLD = "1"

    def __init__(self, stream, tty=False):
        self.stream = stream
        self.tty = tty
        self.color = tty and "NO_COLOR" not in os.environ and os.environ.get("TERM", "") not in ("", "dumb")
        self.symbols = tty and (stream.encoding or "").lower().replace("-", "") == "utf8"

    def paint(self, message, style):
        return f"\033[{style}m{message}\033[0m" if self.color else message

    def banner(self):
        if self.color:
            print("\033[2J\033[H", end="", file=self.stream, flush=True)
        try:
            columns = os.get_terminal_size(self.stream.fileno()).columns or 80
        except (AttributeError, OSError):
            columns = 80
        self.say("")
        if self.tty and columns >= max(map(len, self.WORDMARK)) + 2:
            for line in self.WORDMARK:
                self.say(self.paint("  " + line, self.BLUE))
        else:
            self.say(self.paint("  Audiofonyx", self.BLUE))
        self.say("")
        self.say("  " + self.paint("Welcome to Audiofonyx.", self.BOLD))
        self.say(self.paint("  Your music and podcasts, ready to play.", self.GRAY))
        self.say("")

    def say(self, message=""):
        print(message, file=self.stream, flush=True)

    def status(self, message):
        marker = "•" if self.symbols else "*"
        self.say(f"  {self.paint(marker, self.BLUE)} {message}")

    def success(self, message):
        marker = "✓" if self.symbols else "OK"
        self.say(f"  {self.paint(marker, self.GREEN)} {message}")

    def detail(self, message):
        self.say(self.paint("    " + message, self.GRAY))

    def warning(self, message):
        self.say("  " + self.paint(message, self.RED))

    def prompt(self, message):
        print(self.paint(message, self.BOLD), file=self.stream, end="", flush=True)

    def access(self, label, url, primary=False):
        icon = "🚀 " if primary and self.symbols else ""
        self.say(f"  {icon}{label} {self.paint(url, self.CYAN)}")

def terminal(stack, unattended):
    if unattended:
        return None, Terminal(sys.stderr, sys.stderr.isatty())
    try:
        # A Bash process run through a pipeline can still have a real TTY.
        reader = stack.enter_context(open("/dev/tty", "r"))
        writer = stack.enter_context(open("/dev/tty", "w"))
        if reader.isatty() and writer.isatty():
            return reader, Terminal(writer, True)
    except OSError:
        pass
    return None, Terminal(sys.stderr)


def ask(reader, ui, question):
    ui.prompt(question)
    value = reader.readline()
    require(bool(value), "Installation cancelled before confirmation")
    return value.strip()


def proxy_pair(origin, peer):
    require(bool(origin) == bool(peer), "Pass both an HTTPS origin and the exact trusted proxy IP")
    if not origin:
        return None, None
    u = urlsplit(origin)
    require(u.scheme == "https" and u.hostname and u.username is None and u.password is None and
            not u.path and not u.query and not u.fragment and not re.search(r"\s", origin),
            "Enter an exact HTTPS origin, without a path or credentials")
    # Reading .port validates numeric range. Do not accept ranges or wildcards for the peer.
    require(u.port is None or 1 <= u.port <= 65535, "Invalid HTTPS origin port")
    addr = ipaddress.ip_address(peer)
    require(not addr.is_unspecified and not addr.is_multicast and "%" not in peer,
            "Enter a single proxy address, not a network or wildcard")
    return origin, str(addr)


def main():
    parser = argparse.ArgumentParser(prog="install.sh", description="Install a published, signed Audiofonyx Linux build")
    parser.add_argument("--trusted-key", type=Path,
                        help="independently obtained publisher Ed25519 public key (PEM)")
    parser.add_argument("--channel", choices=("stable", "beta"))
    parser.add_argument("--port", type=port_number)
    parser.add_argument("--public-origin")
    parser.add_argument("--trusted-proxy-ip")
    parser.add_argument("--reinstall", action="store_true", help="repair the authenticated system installation")
    parser.add_argument("--enable-schema-updates", action="store_true",
                        help="explicitly enable the reviewed schema supervisor on an existing Debian installation")
    parser.add_argument("--migrate-schema", metavar="VERSION",
                        help="perform explicit offline schema maintenance to this signed release")
    parser.add_argument("--confirm-backup", action="store_true",
                        help="confirm that the independent backup was verified before schema migration")
    parser.add_argument("--finalize-schema", action="store_true",
                        help="accept the running migrated version and archive its recovery record")
    parser.add_argument("--uninstall", action="store_true", help="remove the system service and retain data")
    parser.add_argument("--yes", action="store_true", help="use explicit options/defaults without prompts")
    args = parser.parse_args()
    require(sys.version_info >= (3, 11) and platform.system() == "Linux",
            "Python 3.11+ and Linux are required")
    require(not (args.reinstall and args.uninstall), "Choose reinstall or uninstall")
    special = sum(bool(x) for x in (args.enable_schema_updates, args.migrate_schema, args.finalize_schema))
    require(special <= 1, "Choose one schema maintenance operation")
    require(not args.confirm_backup or args.migrate_schema, "--confirm-backup requires --migrate-schema")
    if special:
        require(not any((args.reinstall, args.uninstall, args.channel, args.port, args.public_origin,
                         args.trusted_proxy_ip, args.trusted_key)),
                "Schema maintenance cannot be combined with installation or release options")
    require(os.getuid() == 0, "Audiofonyx: run this system installer with sudo or from a root console.")
    with ExitStack() as stack:
        reader, ui = terminal(stack, args.yes)
        ui.banner()
        return install_system(args, reader, ui)


if __name__ == "__main__":
    try:
        sys.exit(main())
    except KeyboardInterrupt:
        ui = Terminal(sys.stderr, sys.stderr.isatty())
        ui.say()
        ui.warning("Audiofonyx: installation cancelled.")
        sys.exit(130)
    except (OSError, EOFError, ValueError, subprocess.SubprocessError, tarfile.TarError,
            zlib.error, NotImplementedError) as err:
        Terminal(sys.stderr, sys.stderr.isatty()).warning(f"Audiofonyx: {err}")
        sys.exit(1)
PY
}
