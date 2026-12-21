"""Private SQLite snapshot primitive for a future stopped native update.

No commands, install detection, archive handling, service control or activation
are exposed here. Caller must hold the managed install lock and authenticate
the candidate before using its own output. The original data directory is not
relocated and the helper never copies/re-writes indexed media paths.
"""

from contextlib import closing
import os
from pathlib import Path
import sqlite3
import stat
import time


def _owned_type(path, kind):
    info = path.lstat()
    if info.st_uid != os.getuid() or not kind(info.st_mode):
        raise ValueError(f"Unexpected file type or ownership: {path.name}")
    return info


def make_snapshot(source, destination, *, timeout=10.0):
    """Clone committed SQLite state (including WAL) into a new private file."""
    source = Path(source).absolute()
    destination = Path(destination).absolute()
    if source.resolve() != source or destination.resolve() != destination:
        raise ValueError("Snapshots require unsymlinked source and destination paths")
    _owned_type(source, stat.S_ISREG)
    parent_info = _owned_type(destination.parent, stat.S_ISDIR)
    if stat.S_IMODE(parent_info.st_mode) != 0o700:
        raise ValueError("Snapshot requires a private mode-0700 directory")

    # Reserve exclusively before SQLite opens the destination, so an existing
    # installed database or previously preserved recovery copy is never replaced.
    fd = os.open(destination, os.O_CREAT | os.O_EXCL | os.O_WRONLY | os.O_NOFOLLOW, 0o600)
    os.close(fd)

    deadline = time.monotonic() + timeout
    def progress(_status, _remaining, _total):
        if time.monotonic() >= deadline:
            raise TimeoutError("Timed out creating SQLite snapshot")

    try:
        # Do not use immutable=1: SQLite must include committed WAL pages.
        # Avoid the server's ordinary database.Open path, which runs migrations.
        with closing(sqlite3.connect(source.as_uri() + "?mode=ro", uri=True, timeout=timeout)) as original:
            with closing(sqlite3.connect(destination.as_uri() + "?mode=rw", uri=True, timeout=timeout)) as copy:
                original.backup(copy, pages=64, progress=progress, sleep=0.05)
                copy.set_progress_handler(lambda: int(time.monotonic() >= deadline), 1000)
                result = copy.execute("PRAGMA quick_check").fetchall()
                if result != [("ok",)]:
                    raise ValueError("Snapshot failed SQLite integrity check")
        fd = os.open(destination, os.O_RDONLY | os.O_NOFOLLOW)
        try:
            os.fsync(fd)
        finally:
            os.close(fd)
        fd = os.open(destination.parent, os.O_RDONLY | os.O_DIRECTORY)
        try:
            os.fsync(fd)
        finally:
            os.close(fd)
    except BaseException:
        destination.unlink(missing_ok=True)
        raise
    return destination
