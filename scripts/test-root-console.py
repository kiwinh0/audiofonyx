"""Root PTY regression test, using pinned checkout sources without networking.

Run through sudo on a Linux systemd host. The installer must cancel before
account/service creation even when sudo inherited a non-root SUDO_UID.
"""
import errno
import os
from pathlib import Path
import pty
import pwd
import select
import sys
import time
import types

ROOT = Path(__file__).resolve().parents[1]
WRAPPER = ROOT / "install.sh"


def state():
    try:
        uid = pwd.getpwnam("audiofonyx").pw_uid
    except KeyError:
        uid = None
    return uid, *(Path(path).exists() for path in
                  ("/opt/audiofonyx", "/var/lib/audiofonyx", "/etc/systemd/system/audiofonyx.service"))


def child():
    app = types.ModuleType("root_console")
    script = WRAPPER.read_text().split("<<'PY'\n", 1)[1].rsplit("\nPY\n", 1)[0]
    exec(compile(script, str(WRAPPER), "exec"), app.__dict__)

    def fetch(url, limit, hosts, *options, **kwargs):
        assert hosts == {"raw.githubusercontent.com"}
        name = url.rsplit("/", 1)[-1]
        assert name in app.SYSTEM_SOURCE_HASHES
        return (ROOT / "scripts" / name).read_bytes()

    app.fetch = fetch
    sys.argv = ["install.sh", "--channel", "beta", "--port", "18080"]
    sys.exit(app.main())


def main():
    assert os.geteuid() == 0, "root PTY test requires sudo"
    before = state()
    pid, fd = pty.fork()
    if pid == 0:
        child()
    output = bytearray()

    def see(fragment, answer):
        deadline = time.monotonic() + 15
        while fragment not in output and time.monotonic() < deadline:
            if select.select([fd], [], [], 0.1)[0]:
                try:
                    output.extend(os.read(fd, 4096))
                except OSError as err:
                    if err.errno == errno.EIO:
                        break
                    raise
        assert fragment in output, output.decode(errors="replace")
        if answer:
            os.write(fd, answer)

    try:
        # There may already be a managed configuration on a disposable QA host.
        see(b"Behind a reverse proxy or tunnel?", b"n\n")
        see(b"Install/update the system service?", b"n\n")
        see(b"Cancelled. Nothing was changed.", None)
        assert os.waitstatus_to_exitcode(os.waitpid(pid, 0)[1]) == 130
        assert state() == before, "Cancellation changed the installation state"
        print("Root-console cancellation passed.")
    finally:
        os.close(fd)
        try:
            os.kill(pid, 9)
            os.waitpid(pid, 0)
        except (ProcessLookupError, ChildProcessError):
            pass


if __name__ == "__main__":
    main()
