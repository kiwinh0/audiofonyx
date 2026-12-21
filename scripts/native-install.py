#!/usr/bin/env python3
"""Install a local signed Audiofonyx bundle on Linux as the current user."""
import argparse, contextlib, fcntl, hashlib, io, json, os, platform, re, secrets, shutil
import signal, stat, struct, subprocess, sys, tarfile, tempfile, time, zlib
from pathlib import Path
from urllib.request import build_opener, ProxyHandler, HTTPRedirectHandler

MARK = ".audiofonyx-native-install"
LOCK = ".install-lock"
DB = "audiofonyx.db"
MAX_ARCHIVE = 64 << 20
MAX_BINARY = 96 << 20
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
    default = Path.home().resolve() / ".local/share/audiofonyx-native"
    scratch = p.is_relative_to("/tmp") and p != Path("/tmp")
    require(p == default or (scratch and p.name.startswith("audiofonyx-")),
            "Use the default per-user directory or an audiofonyx-* test directory")
    require(p == p.resolve(), "No symlinks in installer path")
    if create:
        if p == default:
            p.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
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

def bundle(path, digest):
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
    machine = {"x86_64": 62, "aarch64": 183}.get(platform.machine())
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

def verified_bundle(a):
    arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
    require(arch is not None, "Unsupported Linux architecture")
    filename = f"audiofonyx-linux-{arch}.tar.gz"
    require(Path(a.bundle).name == filename, f"Use the official local bundle name: {filename}")
    manifest = bounded_regular(a.manifest, 32768)
    sig = bounded_regular(a.signature, 64)
    key = bounded_regular(a.trusted_key, 8192)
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
    names = {}
    for line in manifest.decode("ascii").splitlines():
        match = re.fullmatch(r"([0-9a-f]{64})  (audiofonyx-linux-(?:amd64|arm64)\.tar\.gz)", line)
        require(match and match[2] not in names, "Malformed or duplicate signed manifest entry")
        names[match[2]] = match[1]
    require(set(names) == {"audiofonyx-linux-amd64.tar.gz", "audiofonyx-linux-arm64.tar.gz"},
            "Signed manifest must list both official architectures exactly once")
    return names[filename], bundle(a.bundle, names[filename])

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
def process(g):
    owned_type(g, stat.S_ISDIR)
    owned_type(g/"audiofonyx", stat.S_ISREG)
    owned_type(g/"data", stat.S_ISDIR)
    owned_type(g/"server.log", stat.S_ISREG, missing=True)
    home = g / "home"
    owned_type(home, stat.S_ISDIR, missing=True)
    home.mkdir(mode=0o700, exist_ok=True)
    env = {"PATH": os.defpath, "LANG": "C.UTF-8", "HOME": str(home), "TMPDIR": str(home)}
    with (g / "server.log").open("w+") as log:
        proc = subprocess.Popen([str(g/"audiofonyx"), "--addr", "127.0.0.1:0", "--data-dir", str(g/"data")],
                                env=env, cwd=g, stdout=log, stderr=log)
        try:
            deadline = time.monotonic() + 16
            while time.monotonic() < deadline:
                require(proc.poll() is None, "Audiofonyx exited before ready")
                log.seek(0)
                hit = re.search(r'http server listening" addr=(127\.0\.0\.1:[0-9]+)', log.read(1 << 20))
                if hit:
                    url = "http://" + hit[1]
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

def run(a):
    is_install = a.action == "install"
    if is_install:
        digest, (binary, license_text) = verified_bundle(a)
    p = checked_root(a.prefix, create=is_install)
    mark = p / MARK
    if is_install and not mark.exists():
        require(not any(p.iterdir()), "Unmanaged non-empty destination; no files changed")
        atomic(mark, {"format": 1})
    require(mark.is_file() and not mark.is_symlink() and json.loads(mark.read_text()) == {"format": 1},
            "Uninitialized installer directory")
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
        if a.action == "status":
            print(json.dumps(state))
        elif a.action == "serve":
            require(current, "Not installed")
            def interrupt(signum, frame):
                raise KeyboardInterrupt
            signal.signal(signal.SIGTERM, interrupt)
            with process(p/current) as (proc, url, version):
                print(json.dumps({"url": url, "version": version}), flush=True)
                require(proc.wait() == 0, "Audiofonyx exited unexpectedly")
        else:
            identity = {"sha256": digest, "version": a.expect_version}
            if current:
                owned_type(p/current/"release.json", stat.S_ISREG)
                require(json.loads((p/current/"release.json").read_text()) == identity,
                        "Another release is already installed; no automatic upgrade is available")
                print("Already installed; existing data untouched.")
                return
            generation = "generation-" + secrets.token_hex(8)
            pending = p / generation
            pending.mkdir(mode=0o700)
            try:
                write_file(pending/"audiofonyx", binary, 0o700)
                write_file(pending/"LICENSE", license_text, 0o600)
                (pending/"data").mkdir(mode=0o700)
                atomic(pending/"release.json", identity)
                with process(pending) as (_, _, version):
                    require(version == a.expect_version, "Unexpected Audiofonyx version")
            except BaseException:
                shutil.rmtree(pending)
                raise
            atomic(record, {"current": generation, "previous": current})
            print("Audiofonyx installed. Run ./install.sh serve to start it on loopback.")

def main():
    os.umask(0o077)
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("--prefix", default=str(Path.home()/".local/share/audiofonyx-native"),
                     help="default per-user directory; scratch paths are also supported")
    commands = arg.add_subparsers(dest="action", required=True)
    for name in ("status", "serve"):
        commands.add_parser(name)
    cmd = commands.add_parser("install")
    cmd.add_argument("--bundle", required=True)
    cmd.add_argument("--manifest", required=True)
    cmd.add_argument("--signature", required=True)
    cmd.add_argument("--trusted-key", required=True)
    cmd.add_argument("--expect-version", required=True)
    try:
        run(arg.parse_args())
    except KeyboardInterrupt:
        return 0
    except (OSError, EOFError, ValueError, tarfile.TarError, zlib.error, KeyError, subprocess.TimeoutExpired) as err:
        print(f"audiofonyx-offline: {err}", file=sys.stderr)
        return 1
    return 0

if __name__ == "__main__":
    sys.exit(main())
