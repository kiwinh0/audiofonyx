from contextlib import closing
import os
from pathlib import Path
import sqlite3
import stat
import tempfile
import unittest

from native_update_snapshot import make_snapshot


class NativeUpdateSnapshotTests(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name).resolve()
        self.source = self.root / "installed.sqlite"
        self.destination = self.root / "snapshot.sqlite"

    def test_committed_wal_and_media_paths_are_preserved(self):
        sentinel = self.root / "external-media.wav"
        sentinel.write_bytes(b"untouched test media")
        with closing(sqlite3.connect(self.source)) as original:
            original.execute("PRAGMA journal_mode=WAL")
            original.execute("PRAGMA wal_autocheckpoint=0")
            original.execute("CREATE TABLE music (path TEXT)")
            original.execute("INSERT INTO music VALUES (?)", (str(sentinel),))
            original.commit()
            self.assertTrue(Path(str(self.source) + "-wal").stat().st_size > 0)

            self.assertEqual(make_snapshot(self.source, self.destination), self.destination)
            self.assertEqual(stat.S_IMODE(self.destination.stat().st_mode), 0o600)
            with closing(sqlite3.connect(self.destination)) as copy:
                self.assertEqual(copy.execute("SELECT path FROM music").fetchone(), (str(sentinel),))
                copy.execute("DELETE FROM music")
                copy.commit()
            self.assertEqual(original.execute("SELECT path FROM music").fetchone(), (str(sentinel),))
            self.assertEqual(sentinel.read_bytes(), b"untouched test media")

    def test_does_not_replace_an_existing_snapshot(self):
        with closing(sqlite3.connect(self.source)) as original:
            original.execute("CREATE TABLE x (value)")
        self.destination.write_bytes(b"preserved")
        with self.assertRaises(FileExistsError):
            make_snapshot(self.source, self.destination)
        self.assertEqual(self.destination.read_bytes(), b"preserved")

    def test_rejects_symlink_and_insecure_parent(self):
        self.source.write_bytes(b"fixture")
        linked = self.root / "link"
        linked.symlink_to(self.source)
        with self.assertRaises(ValueError):
            make_snapshot(linked, self.destination)
        working = self.root / "not-private"
        working.mkdir()
        os.chmod(working, 0o755)
        with self.assertRaises(ValueError):
            make_snapshot(self.source, working / "copy.sqlite")
        self.assertFalse((working / "copy.sqlite").exists())

    def test_failed_sqlite_backup_removes_only_the_new_snapshot(self):
        self.source.write_bytes(b"not a database")
        with self.assertRaises(sqlite3.Error):
            make_snapshot(self.source, self.destination)
        self.assertFalse(self.destination.exists())
        self.assertEqual(self.source.read_bytes(), b"not a database")
