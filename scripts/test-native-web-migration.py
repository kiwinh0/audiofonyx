#!/usr/bin/env python3
"""Verify protocol negotiation, activation recovery and deterministic packaging."""

from argparse import Namespace
from contextlib import closing
import errno
import importlib.util
import json
import os
from pathlib import Path
import runpy
import sqlite3
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch
from zipfile import ZipFile

BASE = Path(__file__).parent
PREP = runpy.run_path(str(BASE / "native-migration-preflight.py"))
MAINT = runpy.run_path(str(BASE / "native-migration-maintenance.py"))
def load(name, file):
    spec = importlib.util.spec_from_file_location(name, BASE / file)
    module = importlib.util.module_from_spec(spec)
    sys.modules[name] = module
    spec.loader.exec_module(module)
    return module

load("native_schema_maintenance", "native-migration-maintenance.py")
from native_web_migration import (
    REQUEST, VERIFIED, apply as apply_web, finalize_before_next_update,
    recover_before_start, remember_ready, trusted_launcher, verify_prefix,
)
from native_update_apply import _encoded, _replace

LEGACY = runpy.run_path(str(BASE / "native-install.py"))
OLD = "v0.1.0-beta.2"
NEW = "v0.1.0-beta.3"


class Negotiation(unittest.TestCase):
    def test_separate_schema_queue(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp).resolve()
            data = directory / "data"
            updates = data / "updates"
            updates.mkdir(parents=True, mode=0o700)
            pending = updates / LEGACY["PENDING"]
            for version, protocol, opted in [(OLD, 1, False), (NEW, 2, True)]:
                pending.write_text(json.dumps({"schema": protocol, "version": version}))
                pending.chmod(0o600)
                got = LEGACY["claim_update"](directory, negotiated=opted)
                self.assertEqual(got, (version, protocol) if opted else version)
                self.assertFalse(pending.exists())
            pending.write_text(json.dumps({"schema": 2, "version": NEW}))
            pending.chmod(0o600)
            with self.assertRaisesRegex(ValueError, "Invalid native update request"):
                LEGACY["claim_update"](directory)
            self.assertFalse(pending.exists())

    def test_insecure_queue_is_not_claimed(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp).resolve()
            data = directory / "data"
            updates = data / "updates"
            updates.mkdir(parents=True, mode=0o700)
            pending = updates / LEGACY["PENDING"]
            pending.write_text(json.dumps({"schema": 2, "version": NEW}))
            pending.chmod(0o644)
            with self.assertRaisesRegex(ValueError, "Invalid native update request file"):
                LEGACY["claim_update"](directory, negotiated=True)
            pending.unlink()
            target = directory / "foreign.json"
            target.write_text(json.dumps({"schema": 2, "version": NEW}))
            pending.symlink_to(target)
            with self.assertRaisesRegex(ValueError, "Invalid native update request file"):
                LEGACY["claim_update"](directory, negotiated=True)
            self.assertTrue(target.is_file())

    def test_supervisor_deterministic_and_untrusted_path_rejected(self):
        with tempfile.TemporaryDirectory() as temporary:
            tmp = Path(temporary).resolve()
            left, right = tmp / "left.pyz", tmp / "right.pyz"
            for target in (left, right):
                subprocess.run([sys.executable, "-B", str(BASE / "prepare-schema-supervisor.py"), str(target)],
                               check=True, capture_output=True, timeout=8)
            self.assertEqual(left.read_bytes(), right.read_bytes())
            with ZipFile(left) as package:
                self.assertEqual(sorted(package.namelist()), sorted([
                    "__main__.py", "native_update_apply.py", "native_update_snapshot.py",
                    "native_web_migration.py", "native_schema_maintenance.py", "native_schema_preflight.py",
                ]))
            with self.assertRaisesRegex(ValueError, "root-owned"):
                trusted_launcher(left)


class Recovery(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        home = Path(temporary.name).resolve()
        self.gen = home / "generation-1010101010101010"
        self.data = self.gen / "data"
        self.data.mkdir(parents=True, mode=0o700)
        self.work = self.data / "migration-preflights" / "audiofonyx-migration-fixture"
        self.work.parent.mkdir(mode=0o700)
        self.work.mkdir(mode=0o700)
        self.db = self.data / "audiofonyx.db"
        with closing(sqlite3.connect(self.db)) as db:
            db.executescript("CREATE TABLE schema_migrations(version INTEGER); INSERT INTO schema_migrations VALUES(26);")
        (self.gen / "audiofonyx").write_bytes(b"old")
        (self.gen / "release.json").write_bytes(_encoded({"version": OLD, "sha256": "a" * 64}))
        _replace(self.gen / REQUEST, _encoded({"before": OLD, "after": NEW}), 0o600)

    def migration_fixture(self, *_args, snapshotter, verify_prefix=None):
        snapshotter(self.db, self.work / "pre-migration.db")
        snapshotter(self.db, self.work / "candidate.db")
        with closing(sqlite3.connect(self.work / "candidate.db")) as db, db:
            db.execute("INSERT INTO schema_migrations VALUES(30)")
        (self.work / "previous-binary").write_bytes((self.gen / "audiofonyx").read_bytes())
        (self.work / "previous-release.json").write_bytes((self.gen / "release.json").read_bytes())
        (self.work / "candidate-binary").write_bytes(b"new")
        return self.work, {"candidate_version": NEW, "candidate_archive_sha256": "b" * 64,
                           "source_schema": 26, "candidate_schema": 30}

    def activate(self, *, probe=lambda *_: True):
        function = MAINT["activate"]
        with patch.dict(MAINT["PREFLIGHT"], prepare_locked=self.migration_fixture):
            function(self.gen, self.data, None, None, lambda: None, verify_empty=probe)

    def test_failed_probe_recovers_old_without_exposure(self):
        with self.assertRaisesRegex(ValueError, "isolated health"):
            self.activate(probe=lambda *_: False)
        recover_before_start(self.gen, self.data, lambda: None)
        self.assertEqual((self.gen / "audiofonyx").read_bytes(), b"old")
        self.assertFalse((self.gen / REQUEST).exists())

    def assert_standard_launcher_refuses(self, message):
        prefix = self.gen.parent
        (prefix / LEGACY["MARK"]).write_text(json.dumps(LEGACY["FORMAT_V2"]))
        (prefix / "active.json").write_text(json.dumps({"current": self.gen.name, "previous": None}))
        run_globals = LEGACY["run"].__globals__

        def do_not_start(*_args, **_kwargs):
            self.fail("An ordinary launcher reached process creation before schema recovery")

        with (
            patch.object(run_globals["platform"], "system", return_value="Linux"),
            patch.object(run_globals["signal"], "signal"),
            patch.dict(run_globals, checked_root=lambda *_args, **_kwargs: prefix,
                       process=do_not_start, system_account=lambda: True),
        ):
            for managed in (False, True):
                with self.subTest(managed=managed), self.assertRaisesRegex(ValueError, message):
                    LEGACY["run"](Namespace(action="serve", prefix=prefix, port=8080, listen_lan=False,
                                            enable_managed_apply=managed, enable_managed_migrations=False))
            with self.assertRaisesRegex(ValueError, message):
                LEGACY["run"](Namespace(action="system-uninstall", prefix=prefix))
            with self.assertRaisesRegex(ValueError, message):
                LEGACY["managed_serve"](self.gen, 8080, prefix / "release-public.pem")

    def test_recover_interruption_between_database_and_binary(self):
        def checkpoint(source, target, digest, mode):
            if target == self.gen / "audiofonyx":
                raise RuntimeError("interrupted before binary swap")
            MAINT["replace_verified"](source, target, digest, mode)
        with patch.dict(MAINT["activate"].__globals__, replace_verified=checkpoint):
            with self.assertRaisesRegex(RuntimeError, "interrupted"):
                self.activate()
        with closing(sqlite3.connect(self.db)) as db:
            self.assertEqual(db.execute("SELECT max(version) FROM schema_migrations").fetchone(), (30,))
        self.assertEqual((self.gen / "audiofonyx").read_bytes(), b"old")
        self.assertEqual(LEGACY["WEB_SCHEMA_TRANSACTION"], REQUEST)
        self.assertEqual(LEGACY["SCHEMA_MAINTENANCE_JOURNAL"], MAINT["JOURNAL"])
        self.assert_standard_launcher_refuses("Schema update recovery pending")
        # A missing marker does not make an interrupted maintenance journal safe.
        marker = self.gen / REQUEST
        contents = marker.read_bytes()
        marker.unlink()
        self.assert_standard_launcher_refuses("Interrupted schema maintenance")
        _replace(marker, contents, 0o600)
        recover_before_start(self.gen, self.data, lambda: None)
        with closing(sqlite3.connect(self.db)) as db:
            self.assertEqual(db.execute("SELECT max(version) FROM schema_migrations").fetchone(), (26,))
        self.assertEqual((self.gen / "audiofonyx").read_bytes(), b"old")
        self.assertFalse((self.gen / REQUEST).exists())

    def assert_consistent_original(self):
        MAINT["check_schema"](self.db, 26)
        self.assertEqual((self.gen / "audiofonyx").read_bytes(), b"old")
        self.assertEqual(json.loads((self.gen / "release.json").read_bytes())["version"], OLD)
        self.assertFalse(any(self.gen.rglob(".schema-write-*")))

    def simulate_partial_enospc(self, name):
        real_replace = MAINT["replace_verified"]
        copier = real_replace.__globals__["shutil"]

        def truncated_copy(source, destination, **_kwargs):
            destination.write(source.read(8))
            raise OSError(errno.ENOSPC, "Injected exhausted filesystem")

        def select_failure(source, target, digest, mode):
            if target == name:
                with patch.object(copier, "copyfileobj", side_effect=truncated_copy):
                    return real_replace(source, target, digest, mode)
            return real_replace(source, target, digest, mode)
        return select_failure

    def test_enospc_during_database_clone_leaves_live_generation_intact(self):
        target = self.work / "candidate.db"
        with patch.dict(MAINT["activate"].__globals__, replace_verified=self.simulate_partial_enospc(target)):
            with self.assertRaises(OSError) as caught:
                self.activate()
        self.assertEqual(caught.exception.errno, errno.ENOSPC)
        self.assertFalse(target.exists())
        self.assertFalse((self.gen / MAINT["JOURNAL"]).exists())
        self.assert_consistent_original()
        self.assert_standard_launcher_refuses("Schema update recovery pending")
        recover_before_start(self.gen, self.data, lambda: None)
        self.assertFalse((self.gen / REQUEST).exists())
        self.assert_consistent_original()

    def test_enospc_at_database_switch_does_not_publish_candidate(self):
        with patch.dict(MAINT["activate"].__globals__, replace_verified=self.simulate_partial_enospc(self.db)):
            with self.assertRaises(OSError) as caught:
                self.activate()
        self.assertEqual(caught.exception.errno, errno.ENOSPC)
        self.assert_consistent_original()
        self.assert_standard_launcher_refuses("Schema update recovery pending")
        recover_before_start(self.gen, self.data, lambda: None)
        self.assertFalse((self.gen / REQUEST).exists())
        self.assert_consistent_original()

    def test_enospc_after_database_switch_with_second_failure_during_recovery(self):
        release = self.gen / "release.json"
        with patch.dict(MAINT["activate"].__globals__, replace_verified=self.simulate_partial_enospc(release)):
            with self.assertRaises(OSError) as caught:
                self.activate()
        self.assertEqual(caught.exception.errno, errno.ENOSPC)
        MAINT["check_schema"](self.db, 30)
        self.assertEqual((self.gen / "audiofonyx").read_bytes(), b"new")
        self.assertEqual(json.loads(release.read_bytes())["version"], OLD)
        self.assert_standard_launcher_refuses("Schema update recovery pending")

        rollback = sys.modules["native_schema_maintenance"].rollback
        with patch.dict(rollback.__globals__, replace_verified=self.simulate_partial_enospc(self.db)):
            with self.assertRaises(OSError) as caught:
                recover_before_start(self.gen, self.data, lambda: None)
        self.assertEqual(caught.exception.errno, errno.ENOSPC)
        self.assert_standard_launcher_refuses("Schema update recovery pending")
        self.assertFalse(any(self.gen.rglob(".schema-write-*")))
        recover_before_start(self.gen, self.data, lambda: None)
        self.assertFalse((self.gen / REQUEST).exists())
        self.assert_consistent_original()
        recover_before_start(self.gen, self.data, lambda: None)
        self.assert_consistent_original()

    def test_enospc_archiving_recovery_does_not_poison_next_attempt(self):
        self.activate()
        remember_ready(self.gen, self.data, NEW)
        update = sys.modules["native_update_apply"]
        archive = self.work / "maintenance-final.json"

        def exhausted_write(fd, data, _mode):
            with os.fdopen(fd, "wb") as out:
                out.write(data[:8])
            raise OSError(errno.ENOSPC, "Injected exhausted archive")

        with patch.object(update, "_write_fd", side_effect=exhausted_write):
            with self.assertRaises(OSError) as caught:
                finalize_before_next_update(self.gen, self.data, lambda: None)
        self.assertEqual(caught.exception.errno, errno.ENOSPC)
        self.assertFalse(archive.exists())
        self.assertTrue((self.gen / MAINT["JOURNAL"]).exists())
        self.assertTrue((self.gen / REQUEST).exists())
        MAINT["check_schema"](self.db, 30)
        recover_before_start(self.gen, self.data, lambda: None)
        finalize_before_next_update(self.gen, self.data, lambda: None)
        self.assertTrue(archive.exists())
        self.assertFalse((self.gen / REQUEST).exists())
        MAINT["check_schema"](self.db, 30)
        self.assertEqual((self.gen / "audiofonyx").read_bytes(), b"new")

    def test_archive_does_not_replace_an_unexpected_file(self):
        self.activate()
        remember_ready(self.gen, self.data, NEW)
        archive = self.work / "maintenance-final.json"
        original_link = os.link

        def race(source, destination, **kwargs):
            destination.write_bytes(b"foreign archive")
            return original_link(source, destination, **kwargs)

        with patch.object(os, "link", side_effect=race):
            with self.assertRaises(FileExistsError):
                finalize_before_next_update(self.gen, self.data, lambda: None)
        self.assertEqual(archive.read_bytes(), b"foreign archive")
        self.assertTrue((self.gen / MAINT["JOURNAL"]).exists())
        self.assertFalse(any(self.work.glob(".schema-archive-*")))
        with self.assertRaisesRegex(ValueError, "Another recovery record"):
            finalize_before_next_update(self.gen, self.data, lambda: None)
        self.assertEqual(archive.read_bytes(), b"foreign archive")

    def test_stale_request_does_not_read_stage(self):
        self.gen.joinpath(REQUEST).unlink()
        def unexpected(*_):
            self.fail("stale request reached signed bundle verification")
        for version in (OLD, "v0.1.0-beta.1"):
            with self.assertRaisesRegex(ValueError, "older or equal"):
                apply_web(self.gen, self.data, version, {}, unexpected, lambda: None)
        self.assertFalse((self.gen / REQUEST).exists())

    def test_rewritten_history_is_rejected(self):
        signed_candidate = self.work / "signed-candidate"
        digest = "f" * 64
        signed_candidate.write_text(f"#!/bin/sh\nprintf '%s\\n' {digest}\n")
        signed_candidate.chmod(0o700)
        verify_prefix(signed_candidate, 26, digest)
        with self.assertRaisesRegex(ValueError, "rewrites the installed migration"):
            verify_prefix(signed_candidate, 26, "a" * 64)

    def test_completed_manual_journal_does_not_prevent_serving(self):
        # Offline maintenance deliberately retains an active backup for review.
        (self.gen / REQUEST).unlink()
        self.activate()
        LEGACY["require_schema_quiescent"](self.gen)
        MAINT["rollback"](self.gen, self.data, lambda: None, accept_data_loss=True)
        LEGACY["require_schema_quiescent"](self.gen)

    def test_committed_activation_cannot_auto_rollback(self):
        self.activate()
        with self.assertRaises(OSError):
            finalize_before_next_update(self.gen, self.data, lambda: None)
        # Exact restart observation is recorded independently. A real live write
        # must survive a later restart and journal archival.
        remember_ready(self.gen, self.data, NEW)
        with closing(sqlite3.connect(self.db)) as db, db:
            db.execute("CREATE TABLE new_data(value)")
            db.execute("INSERT INTO new_data VALUES('preserve')")
        recover_before_start(self.gen, self.data, lambda: None)
        finalize_before_next_update(self.gen, self.data, lambda: None)
        with closing(sqlite3.connect(self.db)) as db:
            self.assertEqual(db.execute("SELECT value FROM new_data").fetchone(), ("preserve",))
        self.assertFalse((self.gen / REQUEST).exists())
        self.assertTrue((self.work / VERIFIED).exists())
        self.assertTrue((self.work / "maintenance-final.json").exists())
        self.assertTrue((self.work / "pre-migration.db").exists())


if __name__ == "__main__":
    unittest.main()
