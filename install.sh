#!/usr/bin/env bash
# Run only a signature-verified Audiofonyx launcher for an official release.
set -euo pipefail
umask 077
# Parse the complete heredoc before running the installer on a pipe.
{
runner=(python3 -I -)
# Trusted checkout compatibility: commands that take local artifacts still
# go through the original native installer, never through release discovery.
if [[ "${1-}" == serve || "${1-}" == status ]]; then
  action=$1
  shift
else
  action=
  for arg in "$@"; do
    case "$arg" in
      --bundle|--bundle=*|--manifest|--manifest=*|--signature|--signature=*|--expect-version|--expect-version=*|--github-release|--github-release=*) action=install; break ;;
    esac
  done
fi
if [[ -n "$action" ]]; then
  if (( EUID == 0 )) || [[ -z ${BASH_SOURCE[0]-} ]]; then
    echo "Audiofonyx: local artifact options require a trusted checkout without sudo." >&2
    exit 1
  fi
  basedir=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
  helper="$basedir/scripts/native-install.py"
  [[ -f "$helper" ]] || { printf '%s\n' 'Audiofonyx: local artifact options require a trusted checkout.' >&2; exit 1; }
  prefix=()
  [[ -z "${AUDIOFONYX_INSTALL_PREFIX-}" ]] || prefix=(--prefix "$AUDIOFONYX_INSTALL_PREFIX")
  exec python3 "$helper" "${prefix[@]}" "$action" "$@"
fi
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
import resource
import stat
import struct
import subprocess
import sys
import tarfile
import tempfile
import time
import zipfile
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
LEGACY_TAG = "v0.1.0-beta.1"
BOOTSTRAP_LIMIT = 32768
BOOTSTRAP_NAME = "audiofonyx-launcher.pyz"
# Set through the independently reviewed publisher key provisioning process.
OFFICIAL_PUBLIC_KEY_PEM = b"""-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEAlqgMw15gnzgIg7IddEMqEA65Qm5Tliq/0B7BWZAuRvc=
-----END PUBLIC KEY-----
"""


# This reviewed source revision provides the system supervisor even for the
# already-published beta. Each source is authenticated by the installer before
# loading it. Release packages themselves still require the Ed25519 signature.
SYSTEM_SOURCE_COMMIT = "16044a44622821b27f9384d6ed079af57370e2c0"
SYSTEM_SOURCE_HASHES = {
    "system-install.py": "f69516bf7941757f0da16c95e91b38170d3de87764342d9dbaff8accfb74fddd",
    "native-install.py": "e66779b78b242e1fd116ae60721da9083600f6752d1826b03c9e94f29b0e5655",
    "native_update_apply.py": "971ca69a263c3ddb37518f6b3d96286ec33ab3bafd3969dade4853578cacaa8d",
    "native_update_snapshot.py": "d76e482100ac979093b852044261e759b0761b6865d4091c4fe6aeaf38a74ba9",
}


def system_source(name):
    url = f"https://raw.githubusercontent.com/kiwinh0/audiofonyx/{SYSTEM_SOURCE_COMMIT}/scripts/{name}"
    body = fetch(url, 128 << 10, {"raw.githubusercontent.com"})
    require(hashlib.sha256(body).hexdigest() == SYSTEM_SOURCE_HASHES[name],
            f"System installer source checksum differs: {name}")
    return body


def download_system_archive(tag, key, work):
    arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
    require(arch is not None, "Unsupported Linux architecture")
    filename = f"audiofonyx-linux-{arch}.tar.gz"
    base = ASSETS + tag + "/"
    metadata = fetch(base + "audiofonyx-release.json", 32768, ASSET_HOSTS, True)
    signature = fetch(base + "audiofonyx-release.json.sig", 64, ASSET_HOSTS, True)
    item = signed_release(metadata, signature, key, tag, work)[filename]
    payload = fetch(base + filename, item["size"], ASSET_HOSTS, True)
    require(len(payload) == item["size"] and hashlib.sha256(payload).hexdigest() == item["sha256"],
            "Downloaded release archive does not match signed size and checksum")
    archive_binary(payload, arch)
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
    source = system_source("system-install.py")
    exec(compile(source, "system-install.py", "exec"), module)
    request = build_opener(ProxyHandler({}), Redirects(frozenset()))
    return module["run"](args, reader, ui, key, system_source, download_system_archive,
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


def verify_signed_bytes(metadata, signature, key, work, message):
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
    require(result.returncode == 0, message)


def verified_launcher(tag, key, work):
    base = ASSETS + tag + "/"
    metadata = fetch(base + "audiofonyx-bootstrap.txt", 1024, ASSET_HOSTS, True)
    signature = fetch(base + "audiofonyx-bootstrap.txt.sig", 64, ASSET_HOSTS, True)
    verify_signed_bytes(metadata, signature, key, work, "Bootstrap signature verification failed")
    match = re.fullmatch(rb"([^ ]+) ([1-9][0-9]{0,4}) ([a-f0-9]{64}) audiofonyx-launcher\.pyz\n", metadata)
    require(match and match[1] == tag.encode("ascii"), "Signed bootstrap does not match the discovered release")
    size = int(match[2])
    require(size <= BOOTSTRAP_LIMIT, "Signed bootstrap exceeds the size limit")
    payload = fetch(base + BOOTSTRAP_NAME, size, ASSET_HOSTS, True)
    require(len(payload) == size and hashlib.sha256(payload).hexdigest().encode("ascii") == match[3],
            "Bootstrap size or checksum does not match the authenticated metadata")
    launcher = work / BOOTSTRAP_NAME
    launcher.write_bytes(payload)
    return launcher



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


def export_launcher(binary, work):
    executable = work / "audiofonyx"
    executable.write_bytes(binary)
    executable.chmod(0o700)
    launcher = work / BOOTSTRAP_NAME

    def restrict_output():
        resource.setrlimit(resource.RLIMIT_FSIZE, (BOOTSTRAP_LIMIT, BOOTSTRAP_LIMIT))

    # File-size limit bounds output even if the embedded export misbehaves.
    # Run only the authenticated release tool, never a downloaded script.
    with launcher.open("xb") as output:
        result = subprocess.run(
            [str(executable), "release-launcher"], cwd=work, stdin=subprocess.DEVNULL,
            stdout=output, stderr=subprocess.DEVNULL, env={"PATH": os.defpath, "LANG": "C"},
            timeout=10, preexec_fn=restrict_output,
        )
    require(result.returncode == 0 and 0 < launcher.stat().st_size <= BOOTSTRAP_LIMIT,
            "The authenticated release could not export a bounded launcher")
    with zipfile.ZipFile(launcher) as payload:
        entries = payload.infolist()
        require(len(entries) == 3 and {item.filename for item in entries} ==
                {"__main__.py", "native_update_apply.py", "native_update_snapshot.py"} and
                all(0 < item.file_size <= (1 << 20) and not item.flag_bits & 1 for item in entries) and
                payload.testzip() is None, "Unexpected embedded launcher contents")
    return launcher


def release_install_args(tag, key, work):
    if tag == LEGACY_TAG:
        return verified_launcher(tag, key, work), ["--github-release", tag]
    arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
    require(arch is not None, "Unsupported Linux architecture")
    filename = f"audiofonyx-linux-{arch}.tar.gz"
    base = ASSETS + tag + "/"
    metadata = fetch(base + "audiofonyx-release.json", 32768, ASSET_HOSTS, True)
    signature = fetch(base + "audiofonyx-release.json.sig", 64, ASSET_HOSTS, True)
    item = signed_release(metadata, signature, key, tag, work)[filename]
    payload = fetch(base + filename, item["size"], ASSET_HOSTS, True)
    require(len(payload) == item["size"] and hashlib.sha256(payload).hexdigest() == item["sha256"],
            "Downloaded release archive does not match signed size and checksum")
    binary = archive_binary(payload, arch)
    path = work / filename
    path.write_bytes(payload)
    # The authenticated zipapp checks the same signed JSON and archive again,
    # without fetching the archive a second time or relying on a local digest.
    return export_launcher(binary, work), [
        "--bundle", str(path), "--manifest", str(work / "bootstrap.txt"),
        "--signature", str(work / "bootstrap.sig"), "--signed-release-manifest",
        "--expect-version", tag,
    ]


def port_number(raw):
    if not re.fullmatch(r"[0-9]{1,5}", raw) or not 1 <= int(raw) <= 65535:
        raise argparse.ArgumentTypeError("port must be a whole number from 1 to 65535")
    return int(raw)


class Terminal:
    def __init__(self, stream, tty=False):
        self.stream = stream
        self.color = tty and "NO_COLOR" not in os.environ and os.environ.get("TERM", "") not in ("", "dumb")
        self.tty = tty

    def banner(self):
        title = "Audiofonyx"
        if self.color:
            title = "\033[1;38;5;85m" + title + "\033[0m"
        icon = "♫  " if self.tty and (self.stream.encoding or "").lower() in {"utf-8", "utf8"} else ""
        self.say("")
        self.say(f"  {icon}{title}")
        self.say("     Native Linux installer")
        self.say("     ----------------------------------")
        self.say("")

    def say(self, message):
        print(message, file=self.stream, flush=True)

    def step(self, index, message):
        self.say(f"  [{index}/4] {message}")


def terminal(stack, unattended):
    if unattended:
        return None, Terminal(sys.stderr)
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
    print(question, file=ui.stream, end="", flush=True)
    value = reader.readline()
    require(bool(value), "Installation cancelled before confirmation")
    return value.strip()


def choices(args, reader, ui):
    channel = args.channel
    port = args.port
    if reader is not None:
        while channel is None:
            value = ask(reader, ui, "  Release channel [stable/beta, default stable]: ").lower() or "stable"
            if value in ("stable", "beta"):
                channel = value
            else:
                ui.say("  Choose stable or beta.")
        while port is None:
            value = ask(reader, ui, "  Server port [8080]: ") or "8080"
            try:
                port = port_number(value)
            except argparse.ArgumentTypeError as error:
                ui.say(f"  {error}.")
    return channel or "stable", port if port is not None else 8080


def settings_file(path, uid):
    info = path.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_uid == uid and info.st_size <= 8192,
            "Unsafe existing installation metadata; no changes made")
    return json.loads(path.read_bytes())


def installed_settings(prefix):
    if not prefix.exists() and not prefix.is_symlink():
        return None
    uid = os.getuid()
    folder = prefix.lstat()
    require(stat.S_ISDIR(folder.st_mode) and folder.st_uid == uid and
            stat.S_IMODE(folder.st_mode) == 0o700 and prefix == prefix.resolve(),
            "Default installation directory is not a private, owned directory")
    record = prefix / "active.json"
    if not record.exists() and not record.is_symlink():
        return None
    mark = settings_file(prefix / ".audiofonyx-native-install", uid)
    require(mark in ({"format": 1}, {"format": 2, "update_protocol": "same-schema-v1"}),
            "Unknown installation state; no changes made")
    current = settings_file(record, uid).get("current")
    require(isinstance(current, str) and re.fullmatch(r"generation-[0-9a-f]{16}", current),
            "Unknown active generation; no changes made")
    generation = prefix / current
    owned = generation.lstat()
    require(stat.S_ISDIR(owned.st_mode) and owned.st_uid == uid, "Unsafe active generation")
    meta = settings_file(generation / "release.json", uid)
    version = meta.get("version")
    require(isinstance(version, str) and re.fullmatch(r"[a-zA-Z0-9._+-]{1,100}", version),
            "Unrecognized installed version")
    settings = generation / "serve-settings.json"
    port = None
    if settings.exists() or settings.is_symlink():
        port = settings_file(settings, uid).get("port")
        require(port is None or type(port) is int and 1 <= port <= 65535, "Invalid stored port")
    return version, port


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
    parser.add_argument("--uninstall", action="store_true", help="remove the system service and retain data")
    parser.add_argument("--yes", action="store_true", help="use explicit options/defaults without prompts")
    args = parser.parse_args()
    require(sys.version_info >= (3, 11) and platform.system() == "Linux",
            "Python 3.11+ and Linux are required")
    require(not (args.reinstall and args.uninstall), "Choose reinstall or uninstall")
    if os.getuid() != 0:
        require(not (args.reinstall or args.uninstall), "System service options require sudo")
    with ExitStack() as stack:
        reader, ui = terminal(stack, args.yes)
        ui.banner()
        if os.getuid() == 0:
            return install_system(args, reader, ui)
        prefix = Path.home().resolve() / ".local/share/audiofonyx-native"
        existing = installed_settings(prefix)
        if existing:
            version, stored_port = existing
            address = f"127.0.0.1:{stored_port}" if stored_port else "loopback (legacy dynamic port)"
            ui.say(f"  Audiofonyx {version} is already installed on {address}.")
            ui.say("  Existing data and port were not changed. No service was started. Use the managed updater for a new version.")
            return 0
        channel, port = choices(args, reader, ui)
        origin, peer = proxy_pair(args.public_origin, args.trusted_proxy_ip)
        if reader is not None and not origin:
            answer = ask(reader, ui, "  Behind a reverse proxy or tunnel? [y/N] ").lower()
            require(answer in ("", "y", "yes", "n", "no"), "Choose yes or no for the reverse proxy")
            if answer in ("y", "yes"):
                origin, peer = proxy_pair(ask(reader, ui, "  Exact public HTTPS origin: "),
                                          ask(reader, ui, "  Exact trusted proxy IP address: "))
                require(origin, "Supply the HTTPS origin and proxy IP, or rerun without a proxy")
        if reader is not None:
            answer = ask(reader, ui, f"  Download and install {channel} on 127.0.0.1:{port}? [y/N] ").lower()
            if answer not in ("y", "yes"):
                ui.say("  Cancelled. Nothing was downloaded or changed.")
                return 130
        key = trusted_key(args)
        work = Path(stack.enter_context(tempfile.TemporaryDirectory(prefix="audiofonyx-latest-")))
        ui.step(1, f"Looking for the latest published {channel} release…")
        tag = latest_stable() if channel == "stable" else latest_beta()
        ui.step(2, f"Checking the publisher signature and launcher for {tag}…")
        launcher, install_args = release_install_args(tag, key, work)
        ui.step(3, f"Checking and installing the signed {tag} package (no system service)…")
        command = [sys.executable, "-I", str(launcher), "install", *install_args,
                   "--trusted-key", str(work / "trusted.pem"), "--port", str(port)]
        if origin:
            command += ["--public-origin", origin, "--trusted-proxy-ip", peer]
        result = subprocess.run(command)
        if result.returncode == 0:
            ui.step(4, f"Ready. Start Audiofonyx on 127.0.0.1:{port} with the command above. No service was started.")
        return result.returncode


if __name__ == "__main__":
    try:
        sys.exit(main())
    except KeyboardInterrupt:
        print("\nAudiofonyx: installation cancelled.", file=sys.stderr)
        sys.exit(130)
    except (OSError, EOFError, ValueError, subprocess.SubprocessError, tarfile.TarError,
            zipfile.BadZipFile, zlib.error, NotImplementedError) as err:
        print(f"audiofonyx: {err}", file=sys.stderr)
        sys.exit(1)
PY
}
