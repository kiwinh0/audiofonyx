"""Offline behavior checks for explicit native schema supervisor opt-in."""

import io
import os
from pathlib import Path
import runpy
import tempfile
import unittest
from unittest.mock import patch
from zipfile import ZipFile

BASE = Path(__file__).parent
manager = runpy.run_path(str(BASE / "system-install.py"))
main = manager["enable_schema_updates"].__globals__


class UI:
    def status(self, _message):
        pass

    warning = detail = success = status


class SchemaEnable(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        root = Path(temporary.name)
        self.paths = dict(BASE=root, UNIT=root / "audiofonyx.service", LAUNCHER=root / "launcher.pyz",
                          STATE=root / "service.json", SCHEMA_LAUNCHER=root / "schema-launcher.pyz")
        self.config = {"schema": 1, "prefix": str(root / "native"), "port": 8012, "channel": "beta",
                       "origin": None, "peer": None}
        self.events = []
        self.precheck_error = None
        self.health_error = None
        self.loaded = {"ActiveState": "active", "MainPID": "123", "TasksCurrent": "2", "NeedDaemonReload": "no"}
        def ctl(*args, **_kwargs):
            self.events.append(args[0])
            if args[0] == "stop":
                self.loaded.update(ActiveState="inactive", MainPID="0", TasksCurrent="[not set]")
            elif args[0] == "start":
                self.loaded.update(ActiveState="active", MainPID="456", TasksCurrent="2")
            elif args[0] == "daemon-reload":
                self.loaded["NeedDaemonReload"] = "no"
        def service(*argv, launcher, capture):
            self.events.append("precheck")
            self.assertEqual(argv, ("--prefix", self.config["prefix"], "system-schema-enable-check"))
            self.assertTrue(capture)
            self.saved_archive = launcher.read_bytes()
            if self.precheck_error:
                raise self.precheck_error
            return type("Response", (), {"stdout": self.version + "\n"})()
        def health(port, version, request):
            self.events.append("health")
            self.assertEqual((port, version), (8012, self.version))
            if self.health_error:
                raise self.health_error
        options = dict(self.paths, account=lambda **_: False, root_directory=lambda _: None, systemctl=ctl,
                       service=service, schema_unit_properties=lambda **_: self.loaded, check_started=health)
        self.enterContext(patch.dict(main, options))
        self.enterContext(patch.object(main["platform"], "freedesktop_os_release", return_value={"ID": "debian"}))
        self.version = "v0.1.0-beta.3"
        real_exists = main["os"].path.lexists
        self.enterContext(patch.object(main["os"].path, "lexists", side_effect=lambda path:
                                       False if str(path) in ("/.dockerenv", "/run/.containerenv") else real_exists(path)))
        self.paths["UNIT"].write_text(main["unit_text"](self.config))
        self.paths["LAUNCHER"].write_bytes(b"unchanged original archive")
        self.state = []
        self.enterContext(patch.dict(main, safe_root_file=lambda path: path, save_state=lambda obj:self.state.append(obj)))

    def enable(self, config, reader=None, answer="yes", assume_yes=True):
        return main["enable_schema_updates"](config, reader, UI(), lambda name: (BASE/name).read_bytes(),
                                             lambda *_:answer, assume_yes, None)

    def test_explicit_opt_in_starts_same_release_and_keeps_original_archive(self):
        self.assertNotIn("--enable-managed-migrations", self.paths["UNIT"].read_text())
        self.assertEqual(self.enable(self.config), 0)
        self.assertEqual(self.events, ["stop", "precheck", "daemon-reload", "start", "health"])
        self.assertEqual(self.state, [dict(self.config, schema_updates=True)])
        self.assertEqual(self.paths["LAUNCHER"].read_bytes(), b"unchanged original archive")
        self.assertEqual(self.paths["SCHEMA_LAUNCHER"].read_bytes(), self.saved_archive)
        self.assertIn("--enable-managed-migrations", self.paths["UNIT"].read_text())
        with ZipFile(io.BytesIO(self.saved_archive)) as archive:
            for src, dest in main["SCHEMA_ARCHIVE"]:
                self.assertEqual(archive.read(dest), (BASE/src).read_bytes())

    def test_stable_installation_can_opt_in(self):
        self.version = "v0.1.0"
        self.assertEqual(self.enable(dict(self.config, channel="stable")), 0)
        self.assertIn("--enable-managed-migrations", self.paths["UNIT"].read_text())

    def outdated(self):
        self.enable(self.config)
        self.events.clear()
        self.state.clear()
        self.paths["SCHEMA_LAUNCHER"].write_bytes(b"earlier reviewed launcher")
        return dict(self.config, schema_updates=True)

    def test_enrolled_installation_moves_to_a_newer_launcher(self):
        config = self.outdated()
        unit = self.paths["UNIT"].read_text()
        self.assertEqual(self.enable(config), 0)
        self.assertEqual(self.events, ["stop", "precheck", "daemon-reload", "start", "health"])
        self.assertEqual(self.paths["SCHEMA_LAUNCHER"].read_bytes(), self.saved_archive)
        self.assertEqual(self.paths["UNIT"].read_text(), unit)
        self.assertEqual(self.state, [])

    def run_installer(self, config, **options):
        args = dict(uninstall=False, reinstall=False, channel=None, port=None, public_origin=None,
                    trusted_proxy_ip=None, yes=True)
        lock = tempfile.TemporaryFile("w")
        self.addCleanup(lock.close)
        fake_os = type("Os", (), {"__getattr__": lambda _, name: getattr(os, name)})()
        fake_os.geteuid = lambda: 0
        fake_os.open = lambda *_: os.dup(lock.fileno())
        fake_os.fstat = lambda _: type("Stat", (), {"st_uid": 0})()
        def unused(*_):
            self.fail("The ordinary installation must not run")
        with patch.dict(main, os=fake_os, state=lambda: config):
            return main["run"](type("Args", (), dict(args, **options))(), None, UI(), b"",
                               lambda name: (BASE/name).read_bytes(), unused, unused, unused, unused, unused, None)

    def test_ordinary_command_renews_an_enrolled_installation(self):
        config = self.outdated()
        self.assertEqual(self.run_installer(config), 0)
        self.assertEqual(self.events, ["show", "stop", "precheck", "daemon-reload", "start", "health"])
        self.assertEqual(self.paths["SCHEMA_LAUNCHER"].read_bytes(), self.saved_archive)
        self.assertEqual(self.paths["LAUNCHER"].read_bytes(), b"unchanged original archive")
        self.events.clear()
        self.assertEqual(self.run_installer(config), 0)
        self.assertEqual(self.events, ["show"])

    def test_enrolled_installation_refuses_other_options(self):
        config = self.outdated()
        for option in (dict(uninstall=True), dict(reinstall=True), dict(channel="beta"), dict(port=9000)):
            with self.subTest(option), self.assertRaisesRegex(ValueError, "does not accept these options"):
                self.run_installer(config, **option)
        self.assertEqual(self.paths["SCHEMA_LAUNCHER"].read_bytes(), b"earlier reviewed launcher")

    def test_pending_work_keeps_and_restarts_the_earlier_launcher(self):
        config = self.outdated()
        self.precheck_error = ValueError("pending journal")
        with self.assertRaisesRegex(ValueError, "pending journal"):
            self.enable(config)
        self.assertEqual(self.events, ["stop", "precheck", "start"])
        self.assertEqual(self.paths["SCHEMA_LAUNCHER"].read_bytes(), b"earlier reviewed launcher")

    def test_unexpected_launcher_without_opt_in_is_refused(self):
        self.paths["SCHEMA_LAUNCHER"].write_bytes(b"unexpected")
        with self.assertRaisesRegex(ValueError, "does not match the reviewed bytes"):
            self.enable(self.config)
        self.assertEqual(self.events, [])

    def test_fresh_custom_and_cancel_refuse_without_mutations(self):
        with self.assertRaisesRegex(ValueError, "existing managed Debian installation"):
            self.enable(None)
        self.assertEqual(self.enable(self.config, reader=True, answer="no"), 130)
        self.paths["UNIT"].write_bytes(b"custom service")
        with self.assertRaisesRegex(ValueError, "unmanaged service configuration"):
            self.enable(self.config)
        self.assertEqual(self.events, [])
        self.assertEqual(self.state, [])
        self.assertFalse(self.paths["SCHEMA_LAUNCHER"].exists())

    def test_existing_pending_state_refusal_restarts_only_original(self):
        self.precheck_error = ValueError("pending journal")
        with self.assertRaisesRegex(ValueError, "pending journal"):
            self.enable(self.config)
        self.assertEqual(self.events, ["stop", "precheck", "start"])
        self.assertFalse(self.paths["SCHEMA_LAUNCHER"].exists())
        self.assertEqual(self.state, [])

    def test_health_failure_never_automatically_replaces_enabled_launcher(self):
        self.health_error = ValueError("health check failed")
        with self.assertRaisesRegex(ValueError, "health check failed"):
            self.enable(self.config)
        self.assertEqual(self.events, ["stop", "precheck", "daemon-reload", "start", "health"])
        self.assertIn("--enable-managed-migrations", self.paths["UNIT"].read_text())

    def test_stopped_service_stays_stopped(self):
        self.loaded.update(ActiveState="inactive", MainPID="0", TasksCurrent="0")
        self.assertEqual(self.enable(self.config), 0)
        self.assertEqual(self.events, ["stop", "precheck", "daemon-reload"])

    def test_resumes_interruption_after_unit_write_without_starting_service(self):
        self.loaded.update(ActiveState="inactive", MainPID="0", TasksCurrent="0")
        self.enable(self.config)
        self.events.clear()
        self.loaded["NeedDaemonReload"] = "yes"
        self.assertEqual(self.enable(dict(self.config, schema_updates=True)), 0)
        self.assertEqual(self.events, ["daemon-reload"])
        self.assertEqual(self.loaded["ActiveState"], "inactive")

    def test_refuses_resume_if_old_service_was_restarted_before_reload(self):
        self.enable(self.config)
        self.events.clear()
        self.loaded["NeedDaemonReload"] = "yes"
        with self.assertRaisesRegex(ValueError, "Stop the old Audiofonyx unit"):
            self.enable(dict(self.config, schema_updates=True))
        self.assertEqual(self.events, [])


if __name__ == "__main__":
    unittest.main()
