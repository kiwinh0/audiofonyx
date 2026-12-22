"""Regressions for installer-orchestrated offline schema maintenance."""

from argparse import Namespace
import json
import os
import stat
from pathlib import Path
import runpy
import subprocess
import tempfile
import unittest
from unittest.mock import patch

SOURCE = Path(__file__).parent
manager = runpy.run_path(str(SOURCE / "system-install.py"))
main = manager["schema_maintenance"].__globals__


class UI:
    def warning(self, _message):
        pass

    success = warning


class SchemaMaintenance(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        base = Path(temporary.name)
        unit = base / "audiofonyx.service"
        launcher = base / "launcher.pyz"
        self.barrier = base / "audiofonyx.service.d" / "90-schema-maintenance.conf"
        self.config = dict(prefix=str(base / "native"), port=8012, channel="beta")
        self.args = Namespace(migrate_schema="v0.1.0-beta.3", finalize_schema=False,
                              confirm_backup=True, yes=True)
        self.installed = "v0.1.0-beta.2"
        self.events = []
        self.pending = False
        self.fail_activation = False
        self.fail_health = False
        self.enterContext(patch.object(main["platform"], "freedesktop_os_release",
                                       return_value={"ID": "debian"}))
        lexists = main["os"].path.lexists
        self.enterContext(patch.object(main["os"].path, "lexists", side_effect=lambda path:
                                       False if str(path) in ("/.dockerenv", "/run/.containerenv") else lexists(path)))
        self.enterContext(patch.dict(main, dict(BASE=base, PREFIX=base / "native", UNIT=unit,
            LAUNCHER=launcher, root_directory=lambda _: None, safe_root_file=lambda p: p,
            account=lambda **_: False, schema_unit_properties=lambda: dict(ActiveState="active", MainPID="123"),
            command=self.command, systemctl=self.systemctl, check_started=self.health)))
        actual_fstat = os.fstat
        actual_open = os.open
        private_dropin_fds = set()
        def open_path(path, flags, *args, **kwargs):
            descriptor = actual_open(path, flags, *args, **kwargs)
            if path == self.barrier.parent:
                private_dropin_fds.add(descriptor)
            return descriptor
        def file_stat(descriptor):
            info = actual_fstat(descriptor)
            return os.stat_result((*info[:4], 0, *info[5:])) if descriptor in private_dropin_fds else info
        self.enterContext(patch.object(os, "open", side_effect=open_path))
        self.enterContext(patch.object(os, "fstat", side_effect=file_stat))
        launcher.write_bytes(b"untouched")
        unit.write_text(main["unit_text"](self.config))

    def command(self, *args, **_kwargs):
        if any("Invalid managed generation" in str(x) for x in args):
            return subprocess.CompletedProcess(args, 0, stdout=json.dumps(
                dict(version=self.installed, maintenance=self.pending)))
        self.assertTrue(self.barrier.is_file())
        self.assertEqual(stat.S_IMODE(self.barrier.parent.stat().st_mode), 0o755)
        self.assertEqual(stat.S_IMODE(self.barrier.stat().st_mode), 0o644)
        self.assertIn("activate" if not self.args.finalize_schema else "finalize", args)
        self.events.append("activate" if not self.args.finalize_schema else "finalize")
        if self.fail_activation:
            raise OSError("fixture activation failure; do not start")

    def systemctl(self, action, *_args, **_kwargs):
        self.events.append(action)
        if action == "stop":
            self.assertTrue(self.barrier.is_file())
        if action == "start":
            self.assertFalse(self.barrier.exists())
        if action == "show":
            return subprocess.CompletedProcess([], 0, stdout="MainPID=0\nTasksCurrent=[not set]\n")

    def health(self, _port, version, _request):
        self.events.append("health-" + version)
        if self.fail_health and version == self.args.migrate_schema:
            raise ValueError("fixture new version did not become healthy")

    def download(self, tag, _key, work):
        self.events.append("download")
        self.assertEqual(tag, self.args.migrate_schema)
        self.assertFalse(self.barrier.exists())
        archive = work / "audiofonyx-linux-arm64.tar.gz"
        archive.write_bytes(b"test archive")
        return archive

    def execute(self):
        return main["schema_maintenance"](self.config, self.args, None, UI(), b"test public key",
            lambda name: (SOURCE / name).read_bytes(), self.download, None, None)

    def test_backup_and_unaccepted_previous_journal_refuse_before_stop(self):
        self.args.confirm_backup = False
        with self.assertRaisesRegex(ValueError, "confirm-backup"):
            self.execute()
        self.args.confirm_backup = True
        self.pending = True
        with self.assertRaisesRegex(ValueError, "recovery record exists"):
            self.execute()
        self.assertNotIn("stop", self.events)
        self.assertNotIn("download", self.events)
        self.assertFalse(self.barrier.exists())

    def test_channels_are_ordered_and_only_a_newer_release_migrates(self):
        self.config["channel"] = "stable"
        for installed, target, allowed in (("v0.1.0-beta.2", "v0.1.0", True), ("v0.1.0", "v0.2.0-beta.1", True),
                                           ("v0.1.0", "v0.1.0-beta.9", False), ("v0.1.0", "v0.1.0", False)):
            with self.subTest(installed=installed, target=target):
                self.installed, self.args.migrate_schema = installed, target
                self.events.clear()
                if allowed:
                    self.assertEqual(self.execute(), 0)
                    self.assertIn("health-" + target, self.events)
                else:
                    with self.assertRaisesRegex(ValueError, "strictly newer"):
                        self.execute()
                    self.assertNotIn("stop", self.events)

    def test_activation_failure_keeps_barrier_without_start(self):
        self.fail_activation = True
        with self.assertRaisesRegex(OSError, "fixture activation failure"):
            self.execute()
        self.assertTrue(self.barrier.is_file())
        self.assertNotIn("start", self.events)
        self.assertEqual(self.events.count("activate"), 1)

    def test_failed_health_reinstates_barrier_and_never_rolls_back(self):
        self.fail_health = True
        with self.assertRaisesRegex(ValueError, "did not become healthy"):
            self.execute()
        self.assertTrue(self.barrier.is_file())
        self.assertEqual(self.events.count("activate"), 1)
        self.assertEqual(self.events.count("start"), 1)
        self.assertEqual(self.events.count("stop"), 2)

    def test_finalization_requires_separate_call_without_any_download(self):
        self.pending = True
        self.args.migrate_schema = None
        self.args.finalize_schema = True
        self.assertEqual(self.execute(), 0)
        self.assertEqual(self.events.count("finalize"), 1)
        self.assertNotIn("download", self.events)
        self.assertFalse(self.barrier.exists())

    def test_finalize_then_migrate_recreates_dropin_under_installer_umask(self):
        previous = os.umask(0o077)
        try:
            self.pending = True
            self.args.migrate_schema = None
            self.args.finalize_schema = True
            self.assertEqual(self.execute(), 0)
            self.assertFalse(self.barrier.parent.exists())
            self.pending = False
            self.args.migrate_schema = "v0.1.0-beta.3"
            self.args.finalize_schema = False
            self.assertEqual(self.execute(), 0)
            self.assertFalse(self.barrier.parent.exists())
        finally:
            os.umask(previous)

    def test_existing_untraversable_dropin_is_not_modified(self):
        self.barrier.parent.mkdir(mode=0o700)
        with self.assertRaisesRegex(ValueError, "cannot traverse existing maintenance directory"):
            self.execute()
        self.assertEqual(stat.S_IMODE(self.barrier.parent.stat().st_mode), 0o700)
        self.assertNotIn("stop", self.events)
        self.assertNotIn("download", self.events)


if __name__ == "__main__":
    unittest.main()
