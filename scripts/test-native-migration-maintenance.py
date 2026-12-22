#!/usr/bin/env python3
"""Exercise activation, interrupted-switch recovery, and explicit rollback."""

from contextlib import closing
from pathlib import Path
import runpy
import sqlite3
import tempfile
import unittest
from unittest.mock import patch


MODULE = runpy.run_path(str(Path(__file__).with_name("native-migration-maintenance.py")))
ACTIVATE = MODULE["activate"]
ROLLBACK = MODULE["rollback"]
FINALIZE = MODULE["finalize"]
sha = MODULE["file_digest"]
MIGRATION = "a" * 64


class MigrationMaintenance(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        home = Path(temporary.name).resolve()
        self.generation = home / "generation-1010101010101010"
        self.data = self.generation / "data"
        self.data.mkdir(parents=True, mode=0o700)
        self.work = self.data / "migration-preflights" / "audiofonyx-migration-fixture"
        self.work.parent.mkdir(mode=0o700)
        self.work.mkdir(mode=0o700)
        self.db = self.data / "audiofonyx.db"
        with closing(sqlite3.connect(self.db)) as db:
            db.executescript(
                "CREATE TABLE schema_migrations(version INTEGER);"
                "INSERT INTO schema_migrations VALUES(26);"
                "CREATE TABLE items(value TEXT); INSERT INTO items VALUES('old');"
            )
        self.binary = self.generation / "audiofonyx"
        self.binary.write_bytes(b"old binary")
        self.release = self.generation / "release.json"
        self.release.write_text('{"version":"old"}')
        self.original = sha(self.db)

    def simulate_signed_preflight(self, *_, snapshotter, verify_prefix=None):
        snapshotter(self.db, self.work / "pre-migration.db")
        snapshotter(self.db, self.work / "candidate.db")
        with closing(sqlite3.connect(self.work / "candidate.db")) as db, db:
            db.execute("INSERT INTO schema_migrations VALUES(30)")
        (self.work / "previous-binary").write_bytes(self.binary.read_bytes())
        (self.work / "previous-release.json").write_bytes(self.release.read_bytes())
        (self.work / "candidate-binary").write_bytes(b"new binary")
        return self.work, {"candidate_version": "v0.1.0-beta.3", "candidate_archive_sha256": MIGRATION,
                           "source_schema": 26, "candidate_schema": 30}

    def run_activation(self):
        with patch.dict(MODULE["PREFLIGHT"], prepare_locked=self.simulate_signed_preflight):
            return ACTIVATE(self.generation, self.data, None, None, lambda: None)

    def schema(self):
        with closing(sqlite3.connect(self.db)) as db:
            return db.execute("SELECT max(version) FROM schema_migrations").fetchone()[0]

    def test_explicit_rollback_preserves_newer_copy(self):
        self.assertEqual(self.run_activation()["phase"], "active")
        self.assertEqual((self.schema(), self.binary.read_bytes()), (30, b"new binary"))
        with closing(sqlite3.connect(self.db)) as db, db:
            db.execute("INSERT INTO items VALUES('new write')")
        with self.assertRaisesRegex(ValueError, "discards writes"):
            ROLLBACK(self.generation, self.data, lambda: None)
        self.assertEqual(ROLLBACK(self.generation, self.data, lambda: None,
                                  accept_data_loss=True)["phase"], "rolled-back")
        self.assertEqual((self.schema(), self.binary.read_bytes()), (26, b"old binary"))
        with closing(sqlite3.connect(next(self.work.glob("before-explicit-rollback-*.db")))) as saved:
            self.assertEqual(saved.execute("SELECT value FROM items ORDER BY rowid DESC").fetchone(), ("new write",))

    def test_recovers_interrupted_switch(self):
        real_replace = MODULE["replace_verified"]
        def fail_second(source, target, digest, mode):
            if target == self.binary:
                raise RuntimeError("interrupted after DB switch")
            real_replace(source, target, digest, mode)
        with patch.dict(ACTIVATE.__globals__, replace_verified=fail_second), self.assertRaises(RuntimeError):
            self.run_activation()
        self.assertEqual((self.schema(), self.binary.read_bytes()), (30, b"old binary"))
        self.assertEqual(ROLLBACK(self.generation, self.data, lambda: None)["phase"], "rolled-back")
        self.assertEqual((self.schema(), self.binary.read_bytes()), (26, b"old binary"))

    def test_finalize_requires_acceptance_and_keeps_recovery(self):
        record = self.run_activation()
        with self.assertRaisesRegex(ValueError, "Accept the final"):
            FINALIZE(self.generation, self.data, lambda: None)
        current = self.generation / MODULE["JOURNAL"]
        old_journal = current.read_bytes()
        archive = self.work / "maintenance-final.json"
        # Retry after an interruption between storing the archive and
        # clearing the active transaction pointer.
        archive.write_bytes(old_journal)
        result = FINALIZE(self.generation, self.data, lambda: None, accept_final_state=True)
        self.assertEqual(result["accepted_phase"], record["phase"])
        self.assertFalse(current.exists())
        self.assertEqual(archive.read_bytes(), old_journal)
        self.assertEqual((self.work / "previous-binary").read_bytes(), b"old binary")

    def test_sidecar_blocks_before_writes(self):
        self.db.with_name("audiofonyx.db-wal").touch()
        with self.assertRaisesRegex(ValueError, "no sidecars"):
            self.run_activation()
        self.assertEqual(sha(self.db), self.original)
        self.assertFalse((self.generation / MODULE["JOURNAL"]).exists())


if __name__ == "__main__":
    unittest.main()
