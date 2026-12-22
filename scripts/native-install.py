#!/usr/bin/env python3
"""Unprivileged signed package installer and Audiofonyx service supervisor."""
import argparse, contextlib, fcntl, hashlib, io, json, os, platform, re, secrets, shutil
import signal, stat, struct, subprocess, sys, tarfile, tempfile, time, zlib
import ipaddress, shlex, socket, pwd, sqlite3
import zipfile
from native_update_apply import BuildIdentity, VerifiedCandidate, apply_same_schema, recover_same_schema
from pathlib import Path
from urllib.request import build_opener, ProxyHandler, HTTPRedirectHandler
from urllib.parse import urlsplit

MARK = ".audiofonyx-native-install"
LOCK = ".install-lock"
DB = "audiofonyx.db"
FORMAT_V2 = {"format": 2, "update_protocol": "same-schema-v1"}
TRUSTED_KEY = "release-public.pem"
LAUNCHER = "launcher.pyz"
PENDING = "apply-pending.json"
WEB_SCHEMA_TRANSACTION = ".native-web-schema-v2.json"
SCHEMA_MAINTENANCE_JOURNAL = ".native-schema-maintenance.json"
MAX_ARCHIVE = 64 << 20
MAX_BINARY = 96 << 20
SYSTEM_PREFIX = Path("/opt/audiofonyx/native")
SYSTEM_HOME = Path("/var/lib/audiofonyx")
SYSTEM_DATA = SYSTEM_HOME / "data"
SETUP_CODE = ".setup-code"

def system_account():
    account = pwd.getpwuid(os.getuid())
    return account.pw_name == "audiofonyx" and Path(account.pw_dir) == SYSTEM_HOME

def data_directory(prefix, generation):
    return SYSTEM_DATA if prefix == SYSTEM_PREFIX else generation / "data"

def check_system_data(path, create=False):
    if path == SYSTEM_DATA:
        require(system_account(), "System data requires the audiofonyx account")
        if create:
            path.mkdir(mode=0o700, exist_ok=True)
        require(path.resolve() == path, "No symlinks in system data path")
        owned_type(path, stat.S_ISDIR)
        require(stat.S_IMODE(path.stat().st_mode) == 0o700, "System data must be private")
    return path

class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None

REQUEST = build_opener(ProxyHandler({}), NoRedirect())


def require(ok, msg):
    if not ok:
        raise ValueError(msg)

def checked_root(p, create=False):
    require(os.getuid() != 0 and platform.system() == "Linux", "Unprivileged Linux only")
    p = Path(os.path.abspath(p))
    legacy = SYSTEM_HOME / ".local/share/audiofonyx-native"
    scratch = p.is_relative_to("/tmp") and p != Path("/tmp")
    require((p in (legacy, SYSTEM_PREFIX) and system_account()) or (scratch and p.name.startswith("audiofonyx-")),
            "Use a managed system directory or an audiofonyx-* test directory")
    require(p == p.resolve(), "No symlinks in installer path")
    if create:
        p.mkdir(mode=0o700, exist_ok=True)
    s = p.stat()
    require(stat.S_ISDIR(s.st_mode) and s.st_uid == os.getuid() and stat.S_IMODE(s.st_mode) == 0o700,
            "Sandbox must be a pre-existing, owned mode-0700 directory")
    return p

def atomic(path, value):
    temp = path.with_name(".pending-" + secrets.token_hex(8))
    with temp.open("x") as f:
        json.dump(value, f)
        f.write("\n")
        f.flush()
        os.fsync(f.fileno())
    os.replace(temp, path)
    fd = os.open(path.parent, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)

def bundle(path, digest, arch=None):
    require(re.fullmatch(r"[a-fA-F0-9]{64}", digest), "Explicit trusted SHA-256 required")
    path = Path(path)
    require(path.is_file() and not path.is_symlink(), "Local regular archive required")
    with path.open("rb") as file:
        raw = file.read(MAX_ARCHIVE + 1)
    require(len(raw) <= MAX_ARCHIVE and hashlib.sha256(raw).hexdigest() == digest.lower(), "Bundle digest mismatch")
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
    machine = ({"amd64": 62, "arm64": 183}.get(arch) if arch is not None
               else {"x86_64": 62, "aarch64": 183}.get(platform.machine()))
    require(len(binary) >= 64 and binary[:7] == b"\x7fELF\x02\x01\x01" and machine and
            struct.unpack_from("<HH", binary, 16) == (2, machine), "Wrong static ELF architecture")
    phoff = struct.unpack_from("<Q", binary, 32)[0]
    size, count = struct.unpack_from("<HH", binary, 54)
    require(size == 56 and 0 < count <= 96 and 64 <= phoff <= len(binary) - size*count,
            "Invalid ELF program headers")
    kinds = [struct.unpack_from("<I", binary, phoff + i*size)[0] for i in range(count)]
    require(1 in kinds and not ({2,3} & set(kinds)), "Only static executables accepted")
    return result

def bounded_regular(file, limit):
    path = Path(file)
    require(path.is_file() and not path.is_symlink(),
            "Use regular local manifest, signature and trusted key files")
    with path.open("rb") as source:
        data = source.read(limit + 1)
    require(0 < len(data) <= limit, "Local verification input exceeds bounds")
    return data

def verify_signed_bytes(manifest, sig, key):
    require(len(sig) == 64, "Expected raw 64-byte Ed25519 signature")
    # OpenSSL does cryptographic verification. DER SPKI identifies the key algorithm only.
    with tempfile.TemporaryDirectory(prefix="audiofonyx-verify-") as work:
        w = Path(work)
        for n,b in (("manifest",manifest),("signature",sig),("public.pem",key)):
            (w/n).write_bytes(b)
        options = {"cwd": w, "env": {"PATH": os.defpath, "LANG": "C"},
                   "check": False, "capture_output": True, "timeout": 10}
        result = subprocess.run(["openssl", "pkey", "-pubin", "-in", "public.pem",
                                 "-outform", "DER", "-out", "public.der"], **options)
        require(result.returncode == 0, "Invalid trusted public key")
        der = (w/"public.der").read_bytes()
        require(len(der) == 44 and der.startswith(bytes.fromhex("302a300506032b6570032100")),
                "Trusted key must be an Ed25519 PEM public key")
        result = subprocess.run(["openssl", "pkeyutl", "-verify", "-pubin", "-keyform", "DER",
                                 "-inkey", "public.der", "-rawin", "-in", "manifest",
                                 "-sigfile", "signature"], **options)
        require(result.returncode == 0, "Manifest signature verification failed")

def verified_bundle(a):
    arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
    require(arch is not None, "Unsupported Linux architecture")
    filename = f"audiofonyx-linux-{arch}.tar.gz"
    require(Path(a.bundle).name == filename, f"Use the official local bundle name: {filename}")
    manifest = bounded_regular(a.manifest, 32768)
    sig = bounded_regular(a.signature, 64)
    key = bounded_regular(a.trusted_key, 8192)
    verify_signed_bytes(manifest, sig, key)
    names = {}
    for line in manifest.decode("ascii").splitlines():
        match = re.fullmatch(r"([0-9a-f]{64})  (audiofonyx-linux-(?:amd64|arm64)\.tar\.gz)", line)
        require(match and match[2] not in names, "Malformed or duplicate signed manifest entry")
        names[match[2]] = match[1]
    require(set(names) == {"audiofonyx-linux-amd64.tar.gz", "audiofonyx-linux-arm64.tar.gz"},
            "Signed manifest must list both official architectures exactly once")
    return names[filename], bundle(a.bundle, names[filename])

RELEASE_NAMES = {"audiofonyx-linux-amd64.tar.gz", "audiofonyx-linux-arm64.tar.gz"}
BETA_VERSION = re.compile(r"v(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})-beta\.[1-9][0-9]{0,8}")

STABLE_VERSION = re.compile(r"v(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})")
SERVE_SETTINGS = "serve-settings.json"

def release_channel(version):
    if isinstance(version, str) and STABLE_VERSION.fullmatch(version):
        return "stable"
    if isinstance(version, str) and BETA_VERSION.fullmatch(version):
        return "beta"
    raise ValueError("Use an explicit vX.Y.Z or vX.Y.Z-beta.N tag")

def checked_port(port, *, allow_ephemeral):
    require(type(port) is int and (0 if allow_ephemeral else 1) <= port <= 65535,
            "Use a loopback port between " + ("0" if allow_ephemeral else "1") + " and 65535")
    return port

PUBLIC_ORIGIN_ENV = "AUDIOFONYX_PUBLIC_ORIGIN"
PROXY_PEER_ENV = "AUDIOFONYX_TRUSTED_PROXY_IP"

def checked_proxy(origin, peer):
    if origin in (None, "") and peer in (None, ""):
        return {}
    require(type(origin) is str and type(peer) is str and bool(origin and peer),
            "Public HTTPS origin and exact proxy IP must be supplied together")
    try:
        addr = ipaddress.ip_address(peer)
        parsed = urlsplit(origin)
        port = parsed.port
    except ValueError as exc:
        raise ValueError("Invalid public HTTPS origin or exact proxy IP") from exc
    require("%" not in peer and not addr.is_unspecified and not addr.is_multicast,
            "Trusted proxy must be a single exact IP")
    require(parsed.scheme == "https" and origin == "https://" + parsed.netloc and
            parsed.netloc == parsed.netloc.lower() and not parsed.username and
            parsed.password is None and not parsed.netloc.endswith(":") and parsed.hostname is not None,
            "Use a canonical HTTPS origin without a path")
    host = parsed.hostname
    if ":" in host:
        require("%" not in host and ipaddress.ip_address(host).version == 6,
                "Invalid IPv6 HTTPS origin")
        authority = "[" + host + "]"
    else:
        require(len(host) <= 253 and all(re.fullmatch(r"[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?", label)
                                        for label in host.split(".")), "Invalid HTTPS hostname")
        authority = host
    if port is not None:
        require(1 <= port <= 65535 and port != 443, "Invalid or redundant HTTPS port")
        authority += f":{port}"
    require(parsed.netloc == authority, "Use a canonical HTTPS origin")
    return {PUBLIC_ORIGIN_ENV: origin, PROXY_PEER_ENV: peer}

def serve_configuration(generation, override):
    file = generation / SERVE_SETTINGS
    state = {}
    if os.path.lexists(file):
        owned_type(file, stat.S_ISREG)
        state = json.loads(bounded_regular(file, 1024), object_pairs_hook=strict_object)
        require(type(state) is dict and bool(state) and set(state) <=
                {"port", "public_origin", "trusted_proxy_ip"}, "Invalid stored serve settings")
    saved = checked_port(state["port"], allow_ephemeral=False) if "port" in state else 0
    port = saved if override is None else checked_port(override, allow_ephemeral=True)
    proxy = checked_proxy(state.get("public_origin"), state.get("trusted_proxy_ip"))
    env = checked_proxy(os.environ.get(PUBLIC_ORIGIN_ENV), os.environ.get(PROXY_PEER_ENV))
    return port, env or proxy

def check_serve_port(port, host="127.0.0.1"):
    if port in (None, 0):
        return
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as listener:
        listener.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            listener.bind((host, port))
        except OSError as exc:
            raise ValueError(f"Port {port} is unavailable; choose another port") from exc

def strict_object(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "Duplicate signed release metadata field")
        result[key] = value
    return result

def signed_release(raw, signature, key, version):
    channel = release_channel(version)
    verify_signed_bytes(raw, signature, key)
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

def verified_local_release(a):
    arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
    require(arch is not None, "Unsupported Linux architecture")
    filename = f"audiofonyx-linux-{arch}.tar.gz"
    require(Path(a.bundle).name == filename, f"Use the official local bundle name: {filename}")
    raw = bounded_regular(a.manifest, 32768)
    sig = bounded_regular(a.signature, 64)
    key = bounded_regular(a.trusted_key, 8192)
    item = signed_release(raw, sig, key, a.expect_version)[filename]
    require(Path(a.bundle).stat().st_size == item["size"], "Local archive does not match signed size")
    return item["sha256"], bundle(a.bundle, item["sha256"], arch)


def stop(proc):
    if proc.poll() is None:
        proc.terminate()
        try:
            proc.wait(timeout=12)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()
            raise ValueError("Server did not stop gracefully")

def owned_type(path, pred, missing=False):
    if missing and not path.exists() and not path.is_symlink():
        return
    info = path.lstat()
    require(info.st_uid == os.getuid() and pred(info.st_mode), "Unsafe installer path")

@contextlib.contextmanager
def process(g, serve_port=None, managed_key=None, proxy_env=None, data_dir=None, lan=False, migration_capability=None):
    host = "0.0.0.0" if lan else "127.0.0.1"
    check_serve_port(serve_port, host)
    data_dir = check_system_data(data_dir or g / "data")
    owned_type(g, stat.S_ISDIR)
    owned_type(g/"audiofonyx", stat.S_ISREG)
    owned_type(data_dir, stat.S_ISDIR)
    owned_type(g/"server.log", stat.S_ISREG, missing=True)
    env = native_environment(g)
    if lan:
        setup_link_code(g, data_dir)
        # Even if the DB is replaced between our check and startup, the server
        # must refuse unprotected first-admin setup on a network listener.
        env["AUDIOFONYX_REQUIRE_SETUP_CODE"] = "1"
    if serve_port is not None:
        proxy_env = proxy_env or {}
        env.update(checked_proxy(proxy_env.get(PUBLIC_ORIGIN_ENV), proxy_env.get(PROXY_PEER_ENV)))
        for name in ("AUDIOFONYX_PASSKEY_RP_ID", "AUDIOFONYX_PASSKEY_ORIGIN",
                     "AUDIOFONYX_UPDATE_PUBLIC_KEY", "AUDIOFONYX_UPDATE_MODE"):
            if name in os.environ:
                env[name] = os.environ[name]
    if managed_key:
        env["AUDIOFONYX_UPDATE_PUBLIC_KEY"] = public_key_hex(managed_key)
        env["AUDIOFONYX_UPDATE_MODE"] = "native"
        env["AUDIOFONYX_UPDATE_MANAGED_APPLY"] = "1"
        # Tells the server that this launcher also applies stable releases.
        env["AUDIOFONYX_UPDATE_STABLE"] = "1"
        if migration_capability:
            env["AUDIOFONYX_UPDATE_SCHEMA_MIGRATION"] = migration_capability
    addr = f"{host}:{0 if serve_port is None else serve_port}"
    with (g / "server.log").open("w+") as log:
        proc = subprocess.Popen([str(g/"audiofonyx"), "--addr", addr, "--data-dir", str(data_dir)],
                                env=env, cwd=g, stdout=log, stderr=log)
        try:
            deadline = time.monotonic() + 16
            while time.monotonic() < deadline:
                require(proc.poll() is None, "Audiofonyx exited before ready")
                log.seek(0)
                hit = re.search(r'http server listening" addr=(?:127\.0\.0\.1|0\.0\.0\.0|\[::\]):([0-9]+)', log.read(1 << 20))
                if hit:
                    url = "http://127.0.0.1:" + hit[1]
                    with REQUEST.open(url + "/healthz", timeout=3) as health:
                        require(health.status == 200, "Unhealthy Audiofonyx")
                    with REQUEST.open(url + "/api/v1/system/info", timeout=3) as info:
                        report = json.load(info)
                    require(report["name"] == "Audiofonyx", "Wrong service")
                    yield proc, url, report["version"]
                    return
                time.sleep(0.10)
            raise ValueError("Audiofonyx readiness timed out")
        finally:
            stop(proc)

def write_file(path, data, mode):
    with open(path, "xb") as f:
        f.write(data)
        os.fchmod(f.fileno(), mode)
        f.flush()
        os.fsync(f.fileno())

def public_key_hex(key):
    owned_type(key, stat.S_ISREG)
    result = subprocess.run(["openssl", "pkey", "-pubin", "-in", str(key),
                             "-outform", "DER"], check=True, stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE, timeout=5, env={"PATH": os.defpath})
    prefix = bytes.fromhex("302a300506032b6570032100")
    require(result.stdout.startswith(prefix) and len(result.stdout) == len(prefix)+32,
            "Trusted Ed25519 public key required")
    return result.stdout[len(prefix):].hex()


def make_launcher():
    invoked = Path(sys.argv[0])
    if invoked.is_file() and zipfile.is_zipfile(invoked):
        return invoked.read_bytes()
    source = Path(__file__).resolve().parent
    blob = io.BytesIO()
    with zipfile.ZipFile(blob, "w", compression=zipfile.ZIP_DEFLATED) as out:
        for local, internal in (("native-install.py", "__main__.py"),
                                ("native_update_apply.py", "native_update_apply.py"),
                                ("native_update_snapshot.py", "native_update_snapshot.py")):
            out.writestr(internal, (source / local).read_bytes())
    return blob.getvalue()


def identify(executable):
    env = {"PATH": os.defpath, "LANG": "C.UTF-8"}
    def output(flag):
        return subprocess.run([str(executable), flag], check=True, stdout=subprocess.PIPE,
                              stderr=subprocess.PIPE, cwd=executable.parent, env=env,
                              timeout=8, text=True).stdout.strip()
    version = re.fullmatch(r"Audiofonyx (v[^ ]+) \(commit [^\r\n]+\)", output("--version"))
    require(version and release_channel(version[1]) in {"beta", "stable"}, "Candidate has no release identity")
    return BuildIdentity(version[1], output("--migration-digest"))


def probe_empty(executable, empty_data, version):
    # The helper's scratch DB stays independent of the installed media paths.
    base = empty_data.parent
    probe = base / "isolated"
    probe.mkdir(mode=0o700)
    write_file(probe / "audiofonyx", executable.read_bytes(), 0o700)
    (probe / "data").mkdir(mode=0o700)
    with process(probe) as (_, _, observed):
        return observed == version


def staged_verifier(generation, trusted, data_dir=None):
    def verify(version):
        release_channel(version)  # Only canonical versions name a directory.
        directory = (data_dir or generation / "data") / "updates" / version
        owned_type(directory.parent, stat.S_ISDIR)
        owned_type(directory, stat.S_ISDIR)
        raw = bounded_regular(directory / "audiofonyx-release.json", 32768)
        sig = bounded_regular(directory / "audiofonyx-release.json.sig", 64)
        assets = signed_release(raw, sig, bounded_regular(trusted, 16384), version)
        arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
        require(arch is not None, "Unsupported architecture")
        name = f"audiofonyx-linux-{arch}.tar.gz"
        archive = directory / name
        owned_type(archive, stat.S_ISREG)
        require(archive.stat().st_size == assets[name]["size"], "Staged archive size differs")
        digest = assets[name]["sha256"]
        executable, _ = bundle(archive, digest)
        return VerifiedCandidate(version, digest, executable)
    return verify


def claim_update(generation, data_dir=None, *, negotiated=False):
    group = (data_dir or generation / "data") / "updates"
    pending = group / PENDING
    if not os.path.lexists(pending):
        return None
    owned_type(group, stat.S_ISDIR)
    info = pending.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_uid == os.getuid() and
            stat.S_IMODE(info.st_mode) == 0o600, "Invalid native update request file")
    claimed = group / (".apply-claimed-" + secrets.token_hex(8))
    os.replace(pending, claimed)
    try:
        request = json.loads(bounded_regular(claimed, 1024), object_pairs_hook=strict_object)
        require(isinstance(request, dict) and set(request) == {"schema", "version"} and
                type(request["schema"]) is int and request["schema"] in ((1, 2) if negotiated else (1,)) and
                isinstance(request["version"], str), "Invalid native update request")
        release_channel(request["version"])
        return (request["version"], request["schema"]) if negotiated else request["version"]
    finally:
        claimed.unlink()


def require_schema_quiescent(generation):
    """Refuse an interrupted schema switch without the v2 recovery supervisor."""
    require(not os.path.lexists(generation / WEB_SCHEMA_TRANSACTION),
            "Schema update recovery pending; resume the same schema supervisor before changing the launcher")
    journal = generation / SCHEMA_MAINTENANCE_JOURNAL
    if os.path.lexists(journal):
        owned_type(journal, stat.S_ISREG)
        require(stat.S_IMODE(journal.stat().st_mode) == 0o600, "Invalid schema maintenance journal permissions")
        record = json.loads(bounded_regular(journal, 64 << 10), object_pairs_hook=strict_object)
        require(type(record) is dict and record.get("phase") in ("active", "rolled-back"),
                "Interrupted schema maintenance must be recovered before changing or starting the installation")


def schema_enable_precheck(generation, data_dir, trusted):
    """Read-only compatibility check under the unprivileged installation lock."""
    for path in (generation / SCHEMA_MAINTENANCE_JOURNAL, generation / ".native-update-journal.json",
                 data_dir / "updates" / PENDING):
        require(not os.path.lexists(path), "Finish the pending update or maintenance before changing supervisors")
    owned_type(generation / "audiofonyx", stat.S_ISREG)
    owned_type(generation / "release.json", stat.S_ISREG)
    public_key_hex(trusted)
    identity = json.loads(bounded_regular(generation / "release.json", 4096), object_pairs_hook=strict_object)
    build = identify(generation / "audiofonyx")
    require(type(identity) is dict and set(identity) == {"version", "sha256"} and
            identity["version"] == build.version and
            isinstance(identity["sha256"], str) and re.fullmatch(r"[a-f0-9]{64}", identity["sha256"]),
            "Supervisor opt-in requires a compatible installed release")
    db = data_dir / DB
    owned_type(db, stat.S_ISREG)
    require(not any(os.path.lexists(Path(str(db) + sidecar)) for sidecar in ("-wal", "-shm", "-journal")),
            "Stop all database writers before changing supervisors")
    with contextlib.closing(sqlite3.connect(db.as_uri() + "?mode=ro&immutable=1", uri=True, timeout=5)) as connection:
        (schema,), = connection.execute("SELECT max(version) FROM schema_migrations").fetchall()
    require(type(schema) is int and schema > 0, "Invalid installed schema")
    prefix_digest = subprocess.run(
        [str(generation / "audiofonyx"), "migration-prefix-digest", str(schema)],
        cwd=generation, env={"PATH": os.defpath, "LANG": "C.UTF-8"}, check=True, capture_output=True,
        text=True, timeout=8,
    ).stdout.strip()
    require(re.fullmatch(r"[a-f0-9]{64}", build.migration_sha256) and prefix_digest == build.migration_sha256,
            "The installed executable does not support verified schema migration")
    return build.version


def managed_serve(generation, port, trusted, proxy_env=None, data_dir=None, lan=False, migration=None):
    if migration is None:
        require_schema_quiescent(generation)
    require(platform.freedesktop_os_release().get("ID") == "debian", "Managed apply requires Debian")
    require(not any(os.path.lexists(p) for p in ("/.dockerenv", "/run/.containerenv")),
            "Container installations cannot apply native updates")
    require(1 <= port <= 65535, "Managed apply needs a fixed loopback port")
    recover_same_schema(generation, data_dir=data_dir)
    child = None

    def stopped():
        require(child is None or child.poll() is not None, "Refusing schema maintenance while the server is running")

    if migration:
        migration.recover_before_start(generation, data_dir or generation / "data", stopped)
    while True:
        target = None
        options = {"migration_capability": migration.CAPABILITY} if migration else {}
        with process(generation, port, managed_key=trusted, proxy_env=proxy_env, data_dir=data_dir, lan=lan, **options) as (proc, url, version):
            child = proc
            if migration:
                migration.remember_ready(generation, data_dir or generation / "data", version)
            print(json.dumps({"url": url, "version": version}), flush=True)
            while target is None:
                try:
                    code = proc.wait(timeout=1)
                except subprocess.TimeoutExpired:
                    try:
                        target = claim_update(generation, data_dir, negotiated=bool(migration))
                    except (OSError, ValueError, TypeError) as err:
                        print(f"Audiofonyx discarded an invalid update request: {err}", file=sys.stderr, flush=True)
                else:
                    require(code == 0, "Audiofonyx exited unexpectedly")
                    return
        try:
            protocol = 1
            if migration:
                target, protocol = target
                migration.finalize_before_next_update(generation, data_dir or generation / "data", stopped)
            verify = staged_verifier(generation, trusted, data_dir)
            if migration and protocol == 2:
                backup = migration.apply(generation, data_dir or generation / "data", target, globals(), verify, stopped)
            else:
                backup = apply_same_schema(generation, target, verify, identify, probe_empty, data_dir=data_dir)
            print(f"Audiofonyx prepared {target}. Previous binary and SQLite snapshot: {backup}", flush=True)
        except (OSError, ValueError, sqlite3.Error, subprocess.SubprocessError) as err:
            print(f"Audiofonyx update not applied: {err}", file=sys.stderr, flush=True)
        if migration:
            migration.recover_before_start(generation, data_dir or generation / "data", stopped)
        else:
            require_schema_quiescent(generation)
        # Re-read and recover the binary/identity pair before exposing the service.
        # If a changed binary starts real workers but is unhealthy, do not roll
        # back its data (or silently pretend it is on the previous release).
        recover_same_schema(generation, data_dir=data_dir)


def has_admin(data_dir):
    db = data_dir / DB
    if not db.exists():
        return False
    owned_type(db, stat.S_ISREG)
    with contextlib.closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True, timeout=5)) as conn:
        return bool(conn.execute(
            "SELECT completed=1 OR EXISTS(SELECT 1 FROM users) FROM first_admin_setup WHERE singleton=1"
        ).fetchone()[0])

def native_environment(generation):
    directory = generation / "home"
    owned_type(directory, stat.S_ISDIR, missing=True)
    directory.mkdir(mode=0o700, exist_ok=True)
    return {"PATH": os.defpath, "LANG": "C.UTF-8", "HOME": str(directory), "TMPDIR": str(directory)}

def require_native_features(generation):
    executable = generation / "audiofonyx"
    owned_type(executable, stat.S_ISREG)
    result = subprocess.run([str(executable), "--native-capabilities"], cwd=generation,
                            env=native_environment(generation), capture_output=True, text=True, timeout=10)
    require(result.returncode == 0 and
            {"browser-setup-v1", "prepare-tools-v1"} <= set(result.stdout.split()),
            "This signed release does not support protected browser setup and automatic tools")

def setup_link_code(generation, data_dir, create=False):
    require_native_features(generation)
    path = data_dir / SETUP_CODE
    if has_admin(data_dir):
        if os.path.lexists(path):
            owned_type(path, stat.S_ISREG)
            path.unlink()
        return ""
    if not os.path.lexists(path):
        require(create, "Run the installer to generate a protected setup link")
        write_file(path, secrets.token_urlsafe(24).encode("ascii"), 0o600)
    owned_type(path, stat.S_ISREG)
    require(stat.S_IMODE(path.stat().st_mode) == 0o600, "Setup code file must be private")
    raw = bounded_regular(path, 32)
    require(re.fullmatch(rb"[A-Za-z0-9_-]{32}", raw), "Invalid setup code file")
    return raw.decode("ascii")

def provision_tools(generation, data_dir):
    require_native_features(generation)
    subprocess.run([str(generation / "audiofonyx"), "--prepare-tools", "--data-dir", str(data_dir)],
                   cwd=generation, env=native_environment(generation), check=True, timeout=900)


def run(a):
    require(platform.system() == "Linux" and os.getuid() != 0, "Unprivileged Linux only")
    is_install = a.action == "install"
    system_install = getattr(a, "system_update", False)
    if system_install or getattr(a, "listen_lan", False) or a.action in ("system-setup-link", "system-tools", "system-uninstall", "system-schema-enable-check"):
        require(system_account(), "System service commands require the audiofonyx account")
    if is_install:
        chosen_port = getattr(a, "port", None)
        if chosen_port is not None:
            checked_port(chosen_port, allow_ephemeral=False)
        chosen_proxy = checked_proxy(getattr(a, "public_origin", None), getattr(a, "trusted_proxy_ip", None))
        require(all((a.bundle, a.manifest, a.signature, a.expect_version)),
                "Local install requires bundle, manifest, signature and expected version")
        verify = verified_local_release if getattr(a, "signed_release_manifest", False) else verified_bundle
        digest, (binary, license_text) = verify(a)
    p = checked_root(a.prefix, create=is_install)
    mark = p / MARK
    if is_install and not mark.exists():
        require(not any(p.iterdir()), "Unmanaged non-empty destination; no files changed")
        atomic(mark, FORMAT_V2)
    require(mark.is_file() and not mark.is_symlink(), "Uninitialized installer directory")
    installer_format = json.loads(mark.read_text())
    require(installer_format in ({"format": 1}, FORMAT_V2), "Unknown installer format")
    fd = os.open(p / LOCK, os.O_WRONLY | os.O_CREAT | os.O_NOFOLLOW, 0o600)
    with os.fdopen(fd, "w") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError as exc:
            raise ValueError("Stop managed test service before changing installer state") from exc
        record = p / "active.json"
        owned_type(record, stat.S_ISREG, missing=True)
        state = json.loads(record.read_text()) if record.exists() else {"current": None, "previous": None}
        require(set(state) == {"current", "previous"} and all(
            x is None or re.fullmatch(r"generation-[a-f0-9]{16}", x) and (p/x).resolve() == p/x
            for x in state.values()), "Invalid generation record")
        current, previous = state["current"], state["previous"]
        active_generation = p / current if current else None
        data_dir = check_system_data(data_directory(p, active_generation), create=is_install) if p == SYSTEM_PREFIX else (
            active_generation / "data" if active_generation else None)
        schema_requested = a.action == "serve" and getattr(a, "enable_managed_migrations", False)
        if active_generation is not None and a.action != "status" and not schema_requested:
            require_schema_quiescent(active_generation)
        if a.action == "status":
            print(json.dumps(state))
        elif a.action == "system-schema-enable-check":
            require(current and installer_format == FORMAT_V2, "No compatible managed installation")
            print(schema_enable_precheck(active_generation, data_dir, p / TRUSTED_KEY))
        elif a.action == "system-setup-link":
            require(current, "Not installed")
            print(setup_link_code(active_generation, data_dir, create=True))
        elif a.action == "system-tools":
            require(current, "Not installed")
            provision_tools(active_generation, data_dir)
        elif a.action == "system-uninstall":
            require(current, "Not installed")
            binary = active_generation / "audiofonyx"
            retained = active_generation / "uninstalled-binary"
            if binary.exists():
                owned_type(binary, stat.S_ISREG)
                owned_type(retained, stat.S_ISREG, missing=True)
                os.replace(binary, retained)
            print("Application stopped and executable retained privately for recovery.")
        elif a.action == "serve":
            require(current, "Not installed")
            def interrupt(signum, frame):
                raise KeyboardInterrupt
            signal.signal(signal.SIGTERM, interrupt)
            port, proxy_env = serve_configuration(p/current, getattr(a, "port", None))
            lan = getattr(a, "listen_lan", False)
            if lan:
                if (p/current/".native-update-journal.json").exists():
                    recover_same_schema(p/current, data_dir=data_dir, system=True)
                require(port > 0, "A system service needs a fixed network port")
            require(not schema_requested or a.enable_managed_apply, "Schema migration requires managed apply")
            if a.enable_managed_apply:
                require(installer_format == FORMAT_V2, "Installation has no journal-aware launcher")
                release = p/current/"release.json"
                owned_type(release, stat.S_ISREG)
                identity = json.loads(bounded_regular(release, 4096), object_pairs_hook=strict_object)
                require(type(identity) is dict, "Invalid release identity")
                release_channel(identity.get("version"))
                migration = None
                if schema_requested:
                    import native_web_migration as migration
                    migration.trusted_launcher(Path(sys.argv[0]).absolute())
                managed_serve(p/current, port, p/TRUSTED_KEY, proxy_env=proxy_env, data_dir=data_dir, lan=lan, migration=migration)
                return
            require(not (p/current/".native-update-journal.json").exists(),
                    "Resume the managed launcher to recover its update journal")
            with process(p/current, port, proxy_env=proxy_env, data_dir=data_dir, lan=lan) as (proc, url, version):
                print(json.dumps({"url": url, "version": version}), flush=True)
                require(proc.wait() == 0, "Audiofonyx exited unexpectedly")
        else:
            identity = {"sha256": digest, "version": a.expect_version}
            if current:
                owned_type(p/current/"release.json", stat.S_ISREG)
                previous_identity = json.loads((p/current/"release.json").read_text())
                if system_install:
                    require(bounded_regular(p/TRUSTED_KEY, 16384) == bounded_regular(a.trusted_key, 16384),
                            "Existing installation uses another release key")
                    candidate = VerifiedCandidate(a.expect_version, digest, binary)
                    repair = getattr(a, "repair", False)
                    executable = p/current/"audiofonyx"
                    retained = p/current/"uninstalled-binary"
                    if not executable.exists() and retained.exists():
                        owned_type(retained, stat.S_ISREG)
                        os.replace(retained, executable)
                    owned_type(executable, stat.S_ISREG)
                    backup = None
                    if previous_identity != identity or repair or executable.read_bytes() != binary:
                        # System CLI updates use the same verified transaction as the web updater.
                        backup = apply_same_schema(p/current, a.expect_version, lambda _version: candidate,
                                                   identify, probe_empty, data_dir=data_dir, repair=repair, system=True)
                    if backup:
                        print(f"Previous binary and SQLite snapshot: {backup}")
                    # Settings are persisted under the existing installation lock.
                    if chosen_port is not None:
                        settings = {"port": chosen_port}
                        if chosen_proxy:
                            settings.update({"public_origin": chosen_proxy[PUBLIC_ORIGIN_ENV],
                                             "trusted_proxy_ip": chosen_proxy[PROXY_PEER_ENV]})
                        atomic(p/current/SERVE_SETTINGS, settings)
                else:
                    require(previous_identity == identity,
                            "Another release is already installed; no automatic upgrade is available")
                print("Existing installation retained.")
                return
            generation = "generation-" + secrets.token_hex(8)
            pending = p / generation
            pending.mkdir(mode=0o700)
            try:
                write_file(pending/"audiofonyx", binary, 0o700)
                write_file(pending/"LICENSE", license_text, 0o600)
                (pending/"data").mkdir(mode=0o700)
                atomic(pending/"release.json", identity)
                selected = {"port": chosen_port} if chosen_port is not None else {}
                if chosen_proxy:
                    selected.update({"public_origin": chosen_proxy[PUBLIC_ORIGIN_ENV],
                                     "trusted_proxy_ip": chosen_proxy[PROXY_PEER_ENV]})
                if selected:
                    atomic(pending/SERVE_SETTINGS, selected)
                with process(pending) as (_, _, version):
                    require(version == a.expect_version, "Unexpected Audiofonyx version")
            except BaseException:
                shutil.rmtree(pending)
                raise
            trusted = p / TRUSTED_KEY
            trust_bytes = bounded_regular(a.trusted_key, 16384)
            if os.path.lexists(trusted):
                owned_type(trusted, stat.S_ISREG)
                require(trusted.read_bytes() == trust_bytes, "Existing release key differs")
            else:
                write_file(trusted, trust_bytes, 0o600)
            if not system_install:
                launcher = p / LAUNCHER
                source = make_launcher()
                if launcher.exists() or launcher.is_symlink():
                    owned_type(launcher, stat.S_ISREG)
                    require(launcher.read_bytes() == source, "Existing launcher does not match this installer")
                else:
                    write_file(launcher, source, 0o700)
            atomic(record, {"current": generation, "previous": current})
            if system_install:
                print("Verified Audiofonyx executable installed.")
            else:
                serve_suffix = " --port 8080" if chosen_port is None else ""
                print(f"Audiofonyx lab install ready. Probe with: python3 {shlex.quote(str(launcher))} --prefix {shlex.quote(str(p))} serve{serve_suffix}")

def main():
    os.umask(0o077)
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("--prefix", required=True, help="managed system or private QA directory")
    commands = arg.add_subparsers(dest="action", required=True)
    commands.add_parser("status")
    commands.add_parser("system-setup-link")
    commands.add_parser("system-schema-enable-check")
    commands.add_parser("system-tools")
    commands.add_parser("system-uninstall")
    serve = commands.add_parser("serve")
    serve.add_argument("--port", type=int, help="override the saved loopback port (0 selects an unused port)")
    serve.add_argument("--listen-lan", action="store_true")
    serve.add_argument("--enable-managed-apply", action="store_true", help="enable verified same-schema native updates (Debian only)")
    serve.add_argument("--enable-managed-migrations", action="store_true", help="enable negotiated schema maintenance in the separately installed supervisor")
    cmd = commands.add_parser("install")
    cmd.add_argument("--system-update", action="store_true")
    cmd.add_argument("--repair", action="store_true")
    cmd.add_argument("--bundle")
    cmd.add_argument("--port", type=int, help="save a fixed loopback port for this new installation")
    cmd.add_argument("--public-origin", help="canonical HTTPS address; requires --trusted-proxy-ip")
    cmd.add_argument("--trusted-proxy-ip", help="exact immediate proxy address; requires --public-origin")
    cmd.add_argument("--manifest")
    cmd.add_argument("--signature")
    cmd.add_argument("--signed-release-manifest", action="store_true",
                     help="verify local release JSON instead of legacy SHA256SUMS")
    cmd.add_argument("--trusted-key", required=True)
    cmd.add_argument("--expect-version")
    try:
        run(arg.parse_args())
    except KeyboardInterrupt:
        return 0
    except (OSError, EOFError, ImportError, ValueError, sqlite3.Error, tarfile.TarError, zlib.error, KeyError, subprocess.SubprocessError) as err:
        print(f"audiofonyx-offline: {err}", file=sys.stderr)
        return 1
    return 0

if __name__ == "__main__":
    sys.exit(main())
