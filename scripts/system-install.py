"""Privileged orchestration for the signed native Audiofonyx service.

Only root-owned files are read or written by this module. The launcher handles
all application binaries, databases and recovery state as the service account.
"""
import argparse
import grp
import fcntl
import json
import os
from pathlib import Path
import platform
import pwd
import re
import socket
import shutil
import stat
import subprocess
import sys
import tempfile
import time
import zipfile

BASE = Path("/opt/audiofonyx")
PREFIX = BASE / "native"
HOME = Path("/var/lib/audiofonyx")
LEGACY = HOME / ".local/share/audiofonyx-native"
UNIT = Path("/etc/systemd/system/audiofonyx.service")
STATE = BASE / "service.json"
LAUNCHER = BASE / "launcher.pyz"
SCHEMA_LAUNCHER = BASE / "schema-launcher.pyz"
SCHEMA_ARCHIVE = (
    ("native-install.py", "__main__.py"),
    ("native_update_apply.py", "native_update_apply.py"),
    ("native_update_snapshot.py", "native_update_snapshot.py"),
    ("native_web_migration.py", "native_web_migration.py"),
    ("native-migration-maintenance.py", "native_schema_maintenance.py"),
    ("native-migration-preflight.py", "native_schema_preflight.py"),
)
USER = "audiofonyx"
MARKER = "# Managed by the Audiofonyx system installer\n"
PATH = "/usr/sbin:/usr/bin:/sbin:/bin"


def require(condition, message):
    if not condition:
        raise ValueError(message)


def command(*args, check=True, **kwargs):
    return subprocess.run([str(x) for x in args], check=check, **kwargs)


def systemctl(*args, check=True, **kwargs):
    return command("systemctl", *args, check=check, **kwargs)


def service(*args, launcher=LAUNCHER, capture=False, input=None):
    return command("runuser", "-u", USER, "--", "env", "-i", f"HOME={HOME}",
                   f"PATH={PATH}", "LANG=C.UTF-8", sys.executable, "-I", launcher,
                   *args, capture_output=capture, text=True, input=input)


def report_service(ui, *args, **kwargs):
    # Keep useful subprocess diagnostics visible while aligning normal output
    # beneath the installer's progress messages.
    try:
        result = service(*args, capture=True, **kwargs)
    except subprocess.CalledProcessError as error:
        for line in ((error.stdout or "") + (error.stderr or "")).splitlines():
            ui.detail(line)
        raise
    for line in (result.stdout + result.stderr).splitlines():
        ui.detail(line)


def safe_root_file(path):
    info = path.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_uid == 0 and not info.st_mode & 0o022,
            f"Unmanaged or writable system file: {path}")
    return path


def write_root(path, data, mode=0o644):
    if os.path.lexists(path):
        safe_root_file(path)
    with tempfile.NamedTemporaryFile(dir=path.parent, prefix=".audiofonyx-", delete=False) as file:
        pending = Path(file.name)
        try:
            file.write(data)
            file.flush()
            os.fchmod(file.fileno(), mode)
            os.fsync(file.fileno())
            os.replace(pending, path)
            descriptor = os.open(path.parent, os.O_RDONLY | os.O_DIRECTORY)
            try:
                os.fsync(descriptor)
            finally:
                os.close(descriptor)
        finally:
            pending.unlink(missing_ok=True)


def state():
    if not os.path.lexists(BASE):
        require(not os.path.lexists(UNIT), "Existing unmanaged audiofonyx.service")
        return None
    info = BASE.lstat()
    require(stat.S_ISDIR(info.st_mode) and info.st_uid == 0 and not info.st_mode & 0o022,
            f"Refusing unmanaged {BASE}")
    require(os.path.lexists(STATE), f"Refusing unmanaged {BASE}")
    value = json.loads(safe_root_file(STATE).read_bytes())
    fields = {"schema", "prefix", "port", "channel", "origin", "peer"}
    require(type(value) is dict and (set(value) == fields or
            (set(value) == fields | {"schema_updates"} and value["schema_updates"] is True)) and
            value["schema"] == 1 and value["prefix"] in (str(PREFIX), str(LEGACY)) and
            type(value["port"]) is int and 1024 <= value["port"] <= 65535 and
            value["channel"] in ("stable", "beta"), "Invalid system installation state")
    if os.path.lexists(UNIT):
        require(safe_root_file(UNIT).read_text().startswith(MARKER), "Existing unmanaged audiofonyx.service")
    return value


def account(create):
    try:
        user = pwd.getpwnam(USER)
    except KeyError:
        require(create and not os.path.lexists(HOME), f"Cannot adopt unmanaged {HOME}")
        command("useradd", "--system", "--user-group", "--home-dir", HOME,
                "--create-home", "--shell", "/usr/sbin/nologin", USER)
        user = pwd.getpwnam(USER)
    require(user.pw_uid != 0 and user.pw_gid != 0 and
            grp.getgrnam(USER).gr_gid == user.pw_gid and user.pw_dir == str(HOME) and user.pw_shell == "/usr/sbin/nologin",
            "Incompatible audiofonyx service account")
    info = HOME.lstat()
    require(stat.S_ISDIR(info.st_mode) and info.st_uid == user.pw_uid and
            not info.st_mode & 0o022, "Incompatible audiofonyx home")
    return user


def legacy_defaults():
    # The previous root-console installer wrote its own private home tree.
    # Read that state as the service user, never as the privileged installer.
    try:
        pwd.getpwnam(USER)
    except KeyError:
        return None
    account(create=False)
    code = """
import json, pathlib, re
prefix = pathlib.Path("/var/lib/audiofonyx/.local/share/audiofonyx-native")
def read(path):
    if path.is_symlink() or path.stat().st_size > 8192:
        raise ValueError("Unsafe legacy metadata")
    return json.loads(path.read_bytes())
record = prefix / "active.json"
if record.exists():
    name = read(record)["current"]
    if not isinstance(name, str) or not re.fullmatch(r"generation-[0-9a-f]{16}", name):
        raise ValueError("Invalid legacy generation")
    generation = prefix / name
    version = read(generation / "release.json")["version"]
    file = generation / "serve-settings.json"
    values = read(file) if file.exists() else {}
    print(json.dumps({"channel": "beta" if "-beta." in version else "stable",
                      "port": values.get("port"), "origin": values.get("public_origin"),
                      "peer": values.get("trusted_proxy_ip")}))
else:
    print("null")
"""
    result = command("runuser", "-u", USER, "--", "/usr/bin/python3", "-I", "-c", code,
                     capture_output=True, text=True)
    require(len(result.stdout) <= 8192, "Unexpected previous installation settings")
    return json.loads(result.stdout)


def save_state(config):
    write_root(STATE, (json.dumps(config, indent=2) + "\n").encode(), 0o600)


def free_port(port):
    with socket.socket() as sock:
        sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            sock.bind(("0.0.0.0", port))
        except OSError as err:
            raise ValueError(f"Port {port} is already in use; choose another port") from err


def ensure_media_packages(ui):
    ui.status("Checking FFmpeg and ffprobe...")
    if not all(shutil.which(binary) for binary in ("ffmpeg", "ffprobe")):
        require(shutil.which("apt-get"), "Install FFmpeg and ffprobe using your system package manager")
        ui.status("Installing the FFmpeg system package...")
        command("apt-get", "update")
        command("apt-get", "install", "-y", "--no-install-recommends", "ffmpeg",
                env=dict(os.environ, DEBIAN_FRONTEND="noninteractive"))
    require(all(shutil.which(binary) for binary in ("ffmpeg", "ffprobe")),
            "FFmpeg or ffprobe is missing after package installation")
    ui.success("FFmpeg and ffprobe available.")


def unit_text(config, *, schema_updates=False):
    # The service never executes downloaded code as root. The root-owned
    # launcher supervises an unprivileged binary and its signed updates.
    managed = platform.freedesktop_os_release().get("ID") == "debian"
    mode = " --enable-managed-apply" if managed else ""
    require(not schema_updates or managed, "Schema updates require a managed Debian installation")
    launcher = SCHEMA_LAUNCHER if schema_updates else LAUNCHER
    if schema_updates:
        mode += " --enable-managed-migrations"
    return MARKER + f"""[Unit]
Description=Audiofonyx music and podcast server
Wants=network-online.target
After=network-online.target

[Service]
Type=simple
User={USER}
Group={USER}
WorkingDirectory={HOME}
Environment=HOME={HOME}
ExecStart=/usr/bin/python3 -I {launcher} --prefix {config["prefix"]} serve --port {config["port"]} --listen-lan{mode}
Restart=on-failure
RestartSec=5
TimeoutStopSec=30
KillMode=mixed
NoNewPrivileges=true
UMask=0077

[Install]
WantedBy=multi-user.target
"""


def check_started(port, tag, request):
    deadline = time.monotonic() + 30
    while time.monotonic() < deadline:
        try:
            base = f"http://127.0.0.1:{port}"
            with request.open(base + "/healthz", timeout=2) as health:
                require(health.status == 200, "Health check failed")
            with request.open(base + "/api/v1/system/info", timeout=2) as result:
                report = json.load(result)
                if report.get("name") == "Audiofonyx" and report.get("version") == tag:
                    with request.open(base + "/api/v1/auth/status", timeout=2) as result:
                        status = json.load(result)
                    require(status.get("setup_required") is False or
                            status.get("setup_code_required") is True,
                            "Uninitialized network setup is not protected")
                    require(systemctl("is-active", "--quiet", "audiofonyx.service", check=False).returncode == 0,
                            "Audiofonyx service is not active")
                    return
        except (OSError, ValueError):
            pass
        time.sleep(0.5)
    systemctl("status", "audiofonyx.service", "--no-pager", check=False)
    raise ValueError("Audiofonyx did not respond with the requested version; inspect journalctl -u audiofonyx")


def uninstall(config, reader, ui, ask, assume_yes):
    require(config is not None, "No system installation was found")
    if not assume_yes and (reader is None or ask(reader, ui, "  Remove service and retain all data? [y/N] ").lower() not in ("y", "yes")):
        ui.warning("Cancelled. Nothing was changed.")
        return 130
    if os.path.lexists(UNIT):
        ui.status("Stopping and disabling the system service...")
        systemctl("--quiet", "disable", "--now", "audiofonyx.service")
    if os.path.lexists(LAUNCHER):
        safe_root_file(LAUNCHER)
        ui.status("Removing the active executable...")
        report_service(ui, "--prefix", config["prefix"], "system-uninstall")
    if os.path.lexists(UNIT):
        UNIT.unlink()
        systemctl("daemon-reload")
    LAUNCHER.unlink(missing_ok=True)
    ui.say()
    ui.success(ui.paint("Uninstall complete!", ui.GREEN))
    ui.detail(f"Your data and recovery state are retained under {HOME} and {BASE}.")
    ui.say()
    return 0


def schema_unit_properties(*, allow_reload=False):
    names = ("FragmentPath", "DropInPaths", "NeedDaemonReload", "ActiveState", "MainPID", "TasksCurrent")
    result = systemctl("show", "audiofonyx.service", *(f"--property={name}" for name in names),
                       capture_output=True, text=True)
    fields = dict(line.split("=", 1) for line in result.stdout.splitlines() if "=" in line)
    require(fields.get("FragmentPath") == str(UNIT) and not fields.get("DropInPaths") and
            fields.get("NeedDaemonReload") in ({"no", "yes"} if allow_reload else {"no"}),
            "Unexpected service unit, overrides, or pending systemd reload")
    return fields


def root_directory(path):
    require(path.is_absolute() and path.resolve() == path, f"Unsafe system directory: {path}")
    for directory in (path, *path.parents):
        info = directory.lstat()
        require(stat.S_ISDIR(info.st_mode) and info.st_uid == 0 and not info.st_mode & 0o022,
                f"Unsafe system directory: {directory}")


def schema_dropin_directory(path):
    """Create a root-owned guard directory the unprivileged helper can traverse."""
    try:
        path.mkdir(mode=0o755)
    except FileExistsError:
        # Never change ownership or permissions of an existing directory.
        pass
    else:
        descriptor = os.open(path, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            info = os.fstat(descriptor)
            require(info.st_uid == 0 and not info.st_mode & 0o022,
                    f"Unsafe newly created maintenance directory: {path}")
            # install.sh deliberately uses umask 077 for private files.
            os.fchmod(descriptor, 0o755)
            os.fsync(descriptor)
        finally:
            os.close(descriptor)
    root_directory(path)
    require(path.lstat().st_mode & stat.S_IXOTH,
            f"Service cannot traverse existing maintenance directory: {path}")


def enable_schema_updates(config, reader, ui, read_source, ask, assume_yes, request):
    require(config and platform.freedesktop_os_release().get("ID") == "debian" and
            not any(os.path.lexists(p) for p in ("/.dockerenv", "/run/.containerenv")),
            "Schema update opt-in requires an existing managed Debian installation")
    account(create=False)
    root_directory(BASE)
    root_directory(UNIT.parent)
    original_unit = unit_text(config).encode()
    enabled_unit = unit_text(config, schema_updates=True).encode()
    seen_unit = safe_root_file(UNIT).read_bytes()
    require(seen_unit in (original_unit, enabled_unit) and
            (seen_unit == original_unit or config.get("schema_updates")),
            "Unexpected or unmanaged service configuration")
    question = ("  Renew it now? The server restarts if there is a newer one. [y/N] " if config.get("schema_updates")
                else "  Restart this service to enable schema updates? [y/N] ")
    if reader is not None and ask(reader, ui, question).lower() not in ("y", "yes"):
        ui.warning("Cancelled. Nothing was changed.")
        return 130
    require(reader is not None or assume_yes, "Use an interactive console or --yes")

    with tempfile.TemporaryDirectory(prefix=".schema-setup-", dir=BASE) as folder:
        folder = Path(folder)
        staged = folder / "launcher.pyz"
        with zipfile.ZipFile(staged, "x", compression=zipfile.ZIP_DEFLATED) as out:
            for local, internal in SCHEMA_ARCHIVE:
                out.writestr(zipfile.ZipInfo(internal), read_source(local), compress_type=zipfile.ZIP_DEFLATED)
        staged.chmod(0o644)
        folder.chmod(0o755)
        archive = staged.read_bytes()
        outdated = False
        if os.path.lexists(SCHEMA_LAUNCHER):
            outdated = safe_root_file(SCHEMA_LAUNCHER).read_bytes() != archive
            # Only an installation that already opted in may move to newer reviewed bytes.
            require(not outdated or (seen_unit == enabled_unit and config.get("schema_updates")),
                    "Installed schema launcher does not match the reviewed bytes")
        if seen_unit == enabled_unit and not outdated:
            require(os.path.lexists(SCHEMA_LAUNCHER), "Missing reviewed schema launcher; inspect the installation")
            fields = schema_unit_properties(allow_reload=True)
            idle = (fields.get("ActiveState") in {"inactive", "failed"} and fields.get("MainPID") == "0" and
                    fields.get("TasksCurrent") in {"0", "[not set]"})
            if fields.get("NeedDaemonReload") == "yes":
                require(idle, "Stop the old Audiofonyx unit before resuming the interrupted supervisor setup")
                systemctl("daemon-reload")
                schema_unit_properties()
            require(idle or fields.get("ActiveState") == "active", "Audiofonyx service is changing state; retry when settled")
            if idle:
                ui.detail("Schema updates are configured; the service remains stopped.")
            else:
                ui.success("Schema updates are already enabled and up to date.")
            return 0
        fields = schema_unit_properties()
        active = fields.get("ActiveState") == "active"
        # A launcher that is only outdated can start again until it is replaced.
        committed = bool(config.get("schema_updates")) and not outdated
        ui.status("Stopping Audiofonyx to check migration compatibility...")
        try:
            systemctl("stop", "audiofonyx.service")
            fields = schema_unit_properties()
            require(fields.get("ActiveState") in {"inactive", "failed"} and fields.get("MainPID") == "0" and
                    fields.get("TasksCurrent") in {"0", "[not set]"},
                    "The Audiofonyx service group did not stop completely")
            version = service("--prefix", config["prefix"], "system-schema-enable-check",
                              launcher=staged, capture=True).stdout.strip()
            require(re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+(-beta\.[1-9][0-9]*)?", version),
                    "Unexpected schema compatibility check response")
            # Mark the root configuration first so older installers refuse to
            # replace the supervisor even if staging is interrupted.
            if not committed:
                if not config.get("schema_updates"):
                    save_state(dict(config, schema_updates=True))
                committed = True
            if outdated or not os.path.lexists(SCHEMA_LAUNCHER):
                write_root(SCHEMA_LAUNCHER, archive)
            require(safe_root_file(UNIT).read_bytes() == seen_unit, "Service unit changed during opt-in")
            write_root(UNIT, enabled_unit)
            systemctl("daemon-reload")
            if active:
                systemctl("start", "audiofonyx.service")
                check_started(config["port"], version, request)
            else:
                ui.detail("The service was already stopped and remains stopped.")
        except BaseException:
            # After the durable opt-in, never downgrade automatically: a new
            # launcher may already have been started and accepted requests.
            if active and not committed:
                systemctl("start", "audiofonyx.service", check=False)
            raise
    ui.success("Update program renewed. The installed version has not changed." if outdated else
               "Schema updates enabled without changing the installed release.")
    return 0


def schema_maintenance(config, args, reader, ui, key, read_source, download, ask, request):
    require(config and platform.freedesktop_os_release().get("ID") == "debian" and
            not any(os.path.lexists(p) for p in ("/.dockerenv", "/run/.containerenv")),
            "Schema maintenance requires an existing managed Debian installation. Keep unmanaged installations intact and use the offline runbook.")
    account(create=False)
    root_directory(BASE)
    root_directory(UNIT.parent)
    enrolled = config.get("schema_updates", False)
    require(safe_root_file(UNIT).read_bytes() == unit_text(config, schema_updates=enrolled).encode(),
            "Unexpected or unmanaged service configuration; follow the offline runbook")
    root_directory((SCHEMA_LAUNCHER if enrolled else LAUNCHER).parent)
    safe_root_file(SCHEMA_LAUNCHER if enrolled else LAUNCHER)
    fields = schema_unit_properties()
    require(fields.get("ActiveState") == "active" and fields.get("MainPID", "0") != "0",
            "The exact managed release must be running; recover interrupted maintenance offline")
    unit = UNIT.name
    drop = UNIT.with_name(unit + ".d")
    barrier = drop / "90-schema-maintenance.conf"
    permit = drop / "allow-start-after-schema-maintenance"
    if os.path.lexists(drop):
        root_directory(drop)
        require(drop.lstat().st_mode & stat.S_IXOTH,
                f"Service cannot traverse existing maintenance directory: {drop}")
        require(not any(drop.iterdir()), "Existing service overrides or recovery barrier; follow the offline runbook")

    # Read service-owned state with the service UID, never as the root wrapper.
    inspect = """
import json, os, re, sys
from pathlib import Path
p = Path(sys.argv[1])
state = json.loads((p / 'active.json').read_text())
g = state.get('current')
if not isinstance(g, str) or re.fullmatch(r'generation-[a-f0-9]{16}', g) is None:
    raise SystemExit('Invalid managed generation')
g = p / g
if g.resolve() != g:
    raise SystemExit('Noncanonical managed generation')
data = Path(sys.argv[2]) if p == Path(sys.argv[3]) else g / 'data'
if os.path.lexists(g / '.native-web-schema-v2.json') or os.path.lexists(data / 'updates' / 'apply-pending.json'):
    raise SystemExit('A web update or its recovery is pending; finish it before offline maintenance')
print(json.dumps({'version': json.loads((g / 'release.json').read_text())['version'],
                  'maintenance': os.path.lexists(g / '.native-schema-maintenance.json')}))
"""
    child = ("runuser", "-u", USER, "--", "env", "-i", f"HOME={HOME}", f"PATH={PATH}", "LANG=C.UTF-8",
             "/usr/bin/python3", "-I")
    previous = json.loads(command(*child, "-c", inspect, config["prefix"], HOME / "data", PREFIX,
                                  capture_output=True, text=True, timeout=10).stdout)
    current = previous["version"]
    pattern = r"v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(?:-beta\.([1-9][0-9]{0,8}))?"
    def version(tag):
        match = re.fullmatch(pattern, tag)
        require(match, "Use a canonical release version")
        major, minor, patch, beta = match.groups()
        # A stable comes after every beta of the same number.
        return int(major), int(minor), int(patch), beta is None, int(beta or 0)
    version(current)
    check_started(config["port"], current, request)
    finalizing = args.finalize_schema
    if finalizing:
        require(previous["maintenance"], "No schema maintenance record to accept")
        question = "  Accept the running version and archive its retained recovery record? [y/N] "
    else:
        require(not previous["maintenance"], "A schema recovery record exists; inspect it or explicitly finalize the running version first")
        require(version(args.migrate_schema) > version(current), "Choose a strictly newer signed release")
        require(args.confirm_backup, "Verify an independent backup and pass --confirm-backup before schema maintenance")
        question = f"  Stop the service and migrate {current} to {args.migrate_schema}? [y/N] "
    if reader is not None and ask(reader, ui, question).lower() not in ("y", "yes"):
        ui.warning("Cancelled. Nothing was changed.")
        return 130
    require(reader is not None or args.yes, "Use an interactive console or --yes")

    with tempfile.TemporaryDirectory(prefix=".schema-maintenance-", dir=BASE) as folder:
        work = Path(folder)
        for local, _internal in SCHEMA_ARCHIVE:
            write_root(work / local, read_source(local))
        cli = ["--prefix", config["prefix"], "--unit", unit, "--installer-transaction"]
        if finalizing:
            cli += ["finalize", "--accept-final-state"]
        else:
            archive = download(args.migrate_schema, key, work)
            cli += ["activate", "--verify-prefix", "--expect-current", current, "--expect-version",
                    args.migrate_schema, "--bundle", str(archive), "--manifest", str(work / "audiofonyx-release.json"),
                    "--signature", str(work / "audiofonyx-release.json.sig")]
        for entry in work.iterdir():
            entry.chmod(0o644)
        work.chmod(0o755)
        schema_dropin_directory(drop)
        parent_fd = os.open(UNIT.parent, os.O_RDONLY | os.O_DIRECTORY)
        try:
            os.fsync(parent_fd)
        finally:
            os.close(parent_fd)
        require(not any(drop.iterdir()), "A service override appeared during preflight")
        content = f"[Unit]\nConditionPathExists={permit}\n".encode()
        write_root(barrier, content)
        systemctl("daemon-reload")
        try:
            systemctl("stop", unit)
            stopped = systemctl("show", unit, "--property=MainPID", "--property=TasksCurrent",
                                capture_output=True, text=True)
            props = dict(line.split("=", 1) for line in stopped.stdout.splitlines() if "=" in line)
            require(props.get("MainPID") == "0" and props.get("TasksCurrent") in ("", "0", "[not set]"),
                    "The systemd service still has processes; keep it stopped behind the barrier")
            runner = "import runpy,sys; p=sys.argv.pop(1); sys.path.insert(0,p); runpy.run_path(p+'/native-migration-maintenance.py',run_name='__main__')"
            command(*child, "-c", runner, work, *cli)
            barrier.unlink()
            systemctl("daemon-reload")
            systemctl("start", unit)
            check_started(config["port"], current if finalizing else args.migrate_schema, request)
        except BaseException:
            if not os.path.lexists(barrier):
                write_root(barrier, content)
            systemctl("daemon-reload", check=False)
            systemctl("stop", unit, check=False)
            ui.warning("Service stopped behind its maintenance barrier. Keep it stopped and follow the offline recovery runbook. No automatic rollback was attempted.")
            raise
        drop.rmdir()
    ui.success("Recovery record archived; retained backups were not deleted." if finalizing else
               "Exact migrated release is healthy. Recovery is retained until you explicitly finalize it.")
    return 0


def first_channel(latest, ui):
    """Channel proposed to a new installation: stable once there is one to install."""
    try:
        latest("stable")
    except ValueError:
        ui.detail("There is no stable version yet, so beta is proposed.")
        return "beta"
    return "stable"


def run(args, reader, ui, key, read_source, download, latest, proxy_pair, ask, port_number, request):
    require(os.geteuid() == 0, "System installation requires root")
    # systemd must be the real service manager (including Debian LXC). Test it
    # before creating an account or writing persistent paths.
    ui.status("Checking system compatibility...")
    systemctl("show", "--property=Version", "--value", stdout=subprocess.DEVNULL)
    ui.success("Linux systemd service manager available.")
    lock_path = Path("/run/lock/audiofonyx-installer.lock")
    fd = os.open(lock_path, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
    with os.fdopen(fd, "w") as lock:
        require(os.fstat(lock.fileno()).st_uid == 0, "Unsafe installer lock")
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        config = state()
        if getattr(args, "migrate_schema", None) or getattr(args, "finalize_schema", False):
            return schema_maintenance(config, args, reader, ui, key, read_source, download, ask, request)
        if getattr(args, "enable_schema_updates", False):
            return enable_schema_updates(config, reader, ui, read_source, ask, args.yes, request)
        if config and config.get("schema_updates"):
            # The ordinary install would replace the supervisor, so it only renews it.
            require(not (args.uninstall or args.reinstall or args.channel or args.port or
                         args.public_origin or args.trusted_proxy_ip),
                    "This installation has database updates enabled and does not accept these options. "
                    "Run the installer without options to renew it")
            ui.status("Existing installation with database updates found.")
            ui.detail("New versions are installed from its web page. The installer renews the program that applies them.")
            return enable_schema_updates(config, reader, ui, read_source, ask, args.yes, request)
        if args.uninstall:
            return uninstall(config, reader, ui, ask, args.yes)
        # New account/home or adoption of the earlier root-console beta.
        previous = config or legacy_defaults()
        channel = args.channel or (previous["channel"] if previous else "stable")
        port = args.port or (previous.get("port") if previous else None) or 8080
        origin, peer = proxy_pair(args.public_origin, args.trusted_proxy_ip)
        if previous and not origin:
            origin, peer = proxy_pair(previous.get("origin"), previous.get("peer"))
        if previous:
            ui.status("Existing installation found.")
            ui.detail(f"Channel: {channel}  |  Port: {port}")
        ui.say()
        if reader is not None:
            if args.port is None:
                while True:
                    try:
                        port = port_number(ask(reader, ui, f"  Desired port [{port}]: ") or str(port))
                        require(port >= 1024, "System service requires a port from 1024 to 65535")
                        break
                    except (ValueError, argparse.ArgumentTypeError) as error:
                        ui.warning(str(error))
            if args.channel is None:
                if not previous:
                    channel = first_channel(latest, ui)
                channel = ask(reader, ui, f"  Release channel (stable/beta) [{channel}]: ").lower() or channel
            if not args.public_origin:
                ui.detail("Using a reverse proxy or tunnel (Nginx, Caddy, Traefik, Cloudflare)?")
                ui.detail("If yes, Audiofonyx needs its HTTPS origin and the exact proxy IP.")
                default = "Y/n" if origin else "y/N"
                proxy = ask(reader, ui, f"  Behind a reverse proxy or tunnel? [{default}] ").lower()
                require(proxy in ("", "n", "no", "y", "yes"), "Choose yes or no")
                if proxy in ("n", "no"):
                    origin, peer = None, None
                elif proxy in ("y", "yes"):
                    origin, peer = proxy_pair(ask(reader, ui, "  Exact HTTPS origin: "),
                                              ask(reader, ui, "  Exact trusted proxy IP: "))
            if ask(reader, ui, "  Install/update the system service? [y/N] ").lower() not in ("y", "yes"):
                ui.warning("Cancelled. Nothing was changed.")
                return 130
        else:
            require(args.yes, "Use an interactive console or --yes")
        require(channel in ("stable", "beta"), "Choose stable or beta")
        require(1024 <= port <= 65535, "System service requires a port from 1024 to 65535")
        ui.say()
        ui.status(f"Checking latest release in the {channel} channel...")
        tag = latest(channel)
        require(tag != "v0.1.0-beta.1",
                "The first beta does not support browser setup or automatic tools. Select beta again when the next signed release is published.")
        ui.success(f"Selected {tag}.")
        # Work is root-owned. The service account may read public artifacts
        # only after the wrapper validates the release signature and checksum.
        with tempfile.TemporaryDirectory(prefix="audiofonyx-system-", dir="/opt") as directory:
            work = Path(directory)
            archive = download(tag, key, work)
            ensure_media_packages(ui)
            ui.status("Preparing the installation environment...")
            with zipfile.ZipFile(work / "launcher.pyz", "w", compression=zipfile.ZIP_DEFLATED) as out:
                for local, internal in (("native-install.py", "__main__.py"),
                                        ("native_update_apply.py", "native_update_apply.py"),
                                        ("native_update_snapshot.py", "native_update_snapshot.py")):
                    out.writestr(zipfile.ZipInfo(internal), read_source(local), compress_type=zipfile.ZIP_DEFLATED)
            for path in work.iterdir():
                path.chmod(0o644)
            work.chmod(0o755)
            active = systemctl("is-active", "--quiet", "audiofonyx.service", check=False).returncode == 0
            if not config:
                require(not active, "Unmanaged audiofonyx service is running")
                free_port(port)
                user = account(create=True)
                BASE.mkdir(mode=0o755)
                BASE.chmod(0o755)
                # Retain the data/paths of the previous root-console installer.
                legacy = command("runuser", "-u", USER, "--", "test", "-f", LEGACY / "active.json", check=False).returncode == 0
                prefix = LEGACY if legacy else PREFIX
                if not legacy:
                    PREFIX.mkdir(mode=0o700)
                    os.chown(PREFIX, user.pw_uid, user.pw_gid)
                config = {"schema": 1, "prefix": str(prefix), "port": port, "channel": channel,
                          "origin": origin, "peer": peer}
                save_state(config)
            else:
                account(create=False)
            old_config = config.copy()
            selection = dict(config, port=port, channel=channel, origin=origin, peer=peer)
            previous_unit = safe_root_file(UNIT).read_bytes() if os.path.lexists(UNIT) else None
            previous_launcher = safe_root_file(LAUNCHER).read_bytes() if os.path.lexists(LAUNCHER) else None
            if previous_unit:
                ui.status("Stopping the existing service...")
                systemctl("stop", "audiofonyx.service")
            try:
                free_port(port)
                ui.status(f"Installing {tag}...")
                ui.detail("Running the verified installation as audiofonyx.")
                command_line = ["--prefix", selection["prefix"], "install", "--system-update",
                                "--bundle", str(archive), "--manifest", str(work / "audiofonyx-release.json"),
                                "--signature", str(work / "audiofonyx-release.json.sig"), "--signed-release-manifest",
                                "--expect-version", tag, "--trusted-key", str(work / "trusted.pem"),
                                "--port", str(port)]
                if args.reinstall:
                    command_line += ["--repair"]
                if origin:
                    command_line += ["--public-origin", origin, "--trusted-proxy-ip", peer]
                report_service(ui, *command_line, launcher=work / "launcher.pyz")
                ui.success("Verified executable installed.")
                launch = work / "launcher.pyz"
                ui.status("Installing and checking recommended media tools...")
                report_service(ui, "--prefix", selection["prefix"], "system-tools", launcher=launch)
                ui.success("yt-dlp, QuickJS-ng, FFmpeg and ffprobe ready.")
                ui.status("Checking browser setup...")
                code = service("--prefix", selection["prefix"], "system-setup-link",
                               launcher=launch, capture=True).stdout.strip()
                require(not code or re.fullmatch(r"[A-Za-z0-9_-]{32}", code), "Unexpected setup link output")
                if code:
                    ui.success("Protected browser setup link created.")
                else:
                    ui.success("Existing administrator retained.")
                ui.status("Configuring the system service...")
                write_root(LAUNCHER, (work / "launcher.pyz").read_bytes())
                write_root(UNIT, unit_text(selection).encode())
                save_state(selection)
                systemctl("daemon-reload")
                ui.status("Starting Audiofonyx...")
                systemctl("--quiet", "enable", "--now", "audiofonyx.service")
                ui.status("Checking server health and version...")
                check_started(port, tag, request)
            except BaseException:
                # Restore service definition and configuration on failure.
                # Never replace live SQLite data with an older snapshot.
                if previous_unit:
                    write_root(UNIT, previous_unit)
                    if previous_launcher:
                        write_root(LAUNCHER, previous_launcher)
                    save_state(old_config)
                    systemctl("daemon-reload", check=False)
                    if active:
                        systemctl("start", "audiofonyx.service", check=False)
                else:
                    if os.path.lexists(UNIT):
                        systemctl("disable", "--now", "audiofonyx.service", check=False)
                        UNIT.unlink()
                        systemctl("daemon-reload", check=False)
                raise
            ui.say()
            ui.success(ui.paint("Installation complete!", ui.GREEN))
            ui.say()
            addresses = command("hostname", "-I", capture_output=True, text=True).stdout.split()
            urls = [f"http://{address}:{port}" for address in addresses if ":" not in address]
            if not urls:
                urls = [f"http://127.0.0.1:{port}"]
            if code:
                ui.access("Open Audiofonyx setup at:", urls[0] + "/login#setup=" + code, primary=True)
                for url in urls[1:]:
                    ui.access("Other setup address:", url + "/login#setup=" + code)
                if origin:
                    ui.access("Configured HTTPS setup:", origin + "/login#setup=" + code)
                ui.detail("Create your administrator in the browser. Keep this one-time link private.")
            else:
                ui.access("Open Audiofonyx at:", urls[0], primary=True)
                for url in urls[1:]:
                    ui.access("Other local address:", url)
                if origin:
                    ui.access("Configured HTTPS origin:", origin)
            ui.say()
            ui.detail(f"Version       {tag} ({channel} channel)")
            ui.detail("Service       Running | starts at boot")
            ui.detail(f"Data          {HOME}")
            ui.detail("Status        systemctl status audiofonyx")
            ui.say()
            return 0
