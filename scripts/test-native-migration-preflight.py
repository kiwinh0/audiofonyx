#!/usr/bin/env python3
"""Exercise the inactive migration rehearsal, without a running service."""

from contextlib import closing
import json
from pathlib import Path
import runpy
import sqlite3
import subprocess
import sys
import tempfile
import unittest

from native_update_apply import BuildIdentity

MODULE = runpy.run_path(str(Path(__file__).with_name("native-migration-preflight.py")))
OLD = BuildIdentity("v0.1.0-beta.2", "1" * 64)
NEW = BuildIdentity("v0.1.0-beta.3", "2" * 64)


class VerifyMigrationClone(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name).resolve()
        self.source = self.root / "audiofonyx.db"
        with closing(sqlite3.connect(self.source)) as db:
            db.executescript(
                "CREATE TABLE schema_migrations(version INTEGER);"
                "INSERT INTO schema_migrations VALUES(26);"
                "CREATE TABLE fixture(value TEXT); INSERT INTO fixture VALUES('keep me');"
            )
        self.original = self.source.read_bytes()
        self.previous = self.root / "installed-binary"
        self.previous.write_bytes(b"fixture executable")
        self.directory = self.root / "audiofonyx-migration-fixture"
        self.directory.mkdir(mode=0o700)
        self.candidate = self.directory / "fixture-candidate"

    def prepare(self, body):
        self.candidate.write_text(f"#!{sys.executable}\n" + body)
        self.candidate.chmod(0o700)
        return MODULE["clone_and_verify"](
            self.directory, self.source, self.previous,
            {"version": OLD.version, "sha256": "3" * 64}, OLD,
            self.candidate, NEW, "4" * 64,
        )

    def assert_recovery_untouched(self):
        self.assertEqual(self.source.read_bytes(), self.original)
        snapshot = self.directory / "pre-migration.db"
        with closing(sqlite3.connect(snapshot.as_uri() + "?mode=ro", uri=True)) as db:
            self.assertEqual(db.execute("PRAGMA quick_check").fetchone(), ("ok",))
            self.assertEqual(db.execute("SELECT max(version) FROM schema_migrations").fetchone(), (26,))
            self.assertEqual(db.execute("SELECT value FROM fixture").fetchone(), ("keep me",))
        self.assertEqual((self.directory / "previous-binary").read_bytes(),
                         self.previous.read_bytes())

    def test_journal_never_activates(self):
        journal = self.prepare(
            "import json, sqlite3, sys\n"
            "assert sys.argv[1] == 'verify-migration-clone'\n"
            "with sqlite3.connect(sys.argv[2]) as db:\n"
            "    db.execute('INSERT INTO schema_migrations VALUES(27)')\n"
            f"print(json.dumps({{'schema': 27, 'migration_sha256': '{NEW.migration_sha256}'}}))\n"
        )
        self.assertEqual(journal["state"], "verified-clone-only")
        self.assertIs(journal["activated"], False)
        self.assertEqual((journal["source_schema"], journal["candidate_schema"]), (26, 27))
        self.assertEqual(json.loads((self.directory / "preflight.json").read_text()), journal)
        self.assert_recovery_untouched()

    def test_candidate_failure_keeps_recovery_without_success_record(self):
        with self.assertRaises(subprocess.CalledProcessError):
            self.prepare("raise SystemExit(7)\n")
        self.assertFalse((self.directory / "preflight.json").exists())
        self.assert_recovery_untouched()

    def test_wrong_digest_report_is_rejected(self):
        with self.assertRaisesRegex(ValueError, "expected forward migration"):
            self.prepare("import json\n"
                         f"print(json.dumps({{'schema': 27, 'migration_sha256': '{OLD.migration_sha256}'}}))\n")
        self.assertFalse((self.directory / "preflight.json").exists())
        self.assert_recovery_untouched()


if __name__ == "__main__":
    unittest.main()
