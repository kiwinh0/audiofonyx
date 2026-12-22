from contextlib import closing
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest

from native_update_apply import BuildIdentity, JOURNAL, VerifiedCandidate, _apply, _recover


class SimulatedInterruption(BaseException):
    """Test checkpoint that bypasses in-process exception recovery."""


class SameSchemaApplyTests(unittest.TestCase):
    def fixture(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        root = Path(temporary.name).resolve()
        name = "generation-abcdef0123456789"
        g = root / name
        g.mkdir(mode=0o700)
        (g / "data").mkdir(mode=0o700)
        (root / ".audiofonyx-native-install").write_text('{"format":2,"update_protocol":"same-schema-v1"}')
        (root / "active.json").write_text(json.dumps({"current": name, "previous": None}))
        (g / "audiofonyx").write_bytes(b"synthetic old bytes")
        (g / "release.json").write_text(json.dumps({"sha256": "1" * 64, "version": "v1.0.0-beta.1"}))
        with closing(sqlite3.connect(g / "data" / "audiofonyx.db")) as db:
            db.execute("CREATE TABLE library (media TEXT)")
            db.execute("INSERT INTO library VALUES (?)", (str(g / "data" / "library.wav"),))
            db.commit()
        (g / "data" / "library.wav").write_bytes(b"fixture media")
        return g

    def arguments(self, g, different_digest=False, healthy=True):
        def verify(version):
            self.assertEqual(version, "v1.0.0-beta.2")
            return VerifiedCandidate(version, "2" * 64, b"synthetic authenticated candidate")
        def probe(executable):
            if executable == g / "audiofonyx":
                self.assertEqual(executable.read_bytes(), b"synthetic old bytes")
                return BuildIdentity("v1.0.0-beta.1", "3" * 64)
            self.assertEqual(executable.read_bytes(), b"synthetic authenticated candidate")
            return BuildIdentity("v1.0.0-beta.2", ("4" if different_digest else "3") * 64)
        def preflight(executable, empty_path, version):
            self.assertEqual(executable.parent, empty_path.parent)
            self.assertNotEqual(empty_path, g / "data")
            self.assertFalse(any(empty_path.iterdir()))
            self.assertEqual(version, "v1.0.0-beta.2")
            return healthy
        return g, "v1.0.0-beta.2", verify, probe, preflight

    def assert_data_unchanged(self, g, before):
        self.assertEqual((g / "data" / "audiofonyx.db").read_bytes(), before)
        self.assertEqual((g / "data" / "library.wav").read_bytes(), b"fixture media")
        self.assertEqual(json.loads((g.parent / "active.json").read_text())["current"], g.name)

    def test_selects_new_pair_and_retains_previous_and_db_snapshot(self):
        g = self.fixture()
        before = (g / "data" / "audiofonyx.db").read_bytes()
        previous_release = (g / "release.json").read_bytes()
        tx = _apply(*self.arguments(g))
        self.assertEqual((g / "audiofonyx").read_bytes(), b"synthetic authenticated candidate")
        self.assertEqual(json.loads((g / "release.json").read_text())["version"], "v1.0.0-beta.2")
        self.assertEqual((tx / "previous-binary").read_bytes(), b"synthetic old bytes")
        self.assertEqual((tx / "previous-release.json").read_bytes(), previous_release)
        with closing(sqlite3.connect(tx / "database-snapshot.sqlite")) as db:
            self.assertEqual(db.execute("SELECT media FROM library").fetchone(),
                             (str(g / "data" / "library.wav"),))
        self.assertIsNone(_recover(g))
        self.assert_data_unchanged(g, before)

    def test_restart_recovers_every_uncommitted_phase_and_keeps_commit(self):
        for phase in ("prepared", "binary_swapped", "release_swapped", "committed"):
            with self.subTest(phase=phase):
                g = self.fixture()
                before = (g / "data" / "audiofonyx.db").read_bytes()
                def checkpoint(value):
                    if value == phase:
                        raise SimulatedInterruption()
                with self.assertRaises(SimulatedInterruption):
                    _apply(*self.arguments(g), checkpoint=checkpoint)
                self.assertTrue((g / JOURNAL).exists())
                committed = phase == "committed"
                self.assertEqual(_recover(g), "committed" if committed else "restored")
                self.assertIsNone(_recover(g))
                self.assertEqual((g / "audiofonyx").read_bytes(),
                                 b"synthetic authenticated candidate" if committed else b"synthetic old bytes")
                self.assertEqual(json.loads((g / "release.json").read_text())["version"],
                                 "v1.0.0-beta.2" if committed else "v1.0.0-beta.1")
                self.assert_data_unchanged(g, before)

    def test_rejects_schema_change_or_unhealthy_candidate_without_swap(self):
        for different, healthy in ((True, True), (False, False)):
            with self.subTest(different=different):
                g = self.fixture()
                before = (g / "data" / "audiofonyx.db").read_bytes()
                with self.assertRaises(ValueError):
                    _apply(*self.arguments(g, different, healthy))
                self.assertEqual((g / "audiofonyx").read_bytes(), b"synthetic old bytes")
                self.assertFalse((g / JOURNAL).exists())
                self.assert_data_unchanged(g, before)

    def test_running_error_restores_binary_and_identity_but_not_db(self):
        g = self.fixture()
        before = (g / "data" / "audiofonyx.db").read_bytes()
        previous_release = (g / "release.json").read_bytes()
        def checkpoint(phase):
            if phase == "release_swapped":
                raise OSError("fixture swap failure")
        with self.assertRaises(OSError):
            _apply(*self.arguments(g), checkpoint=checkpoint)
        self.assertEqual((g / "audiofonyx").read_bytes(), b"synthetic old bytes")
        self.assertEqual((g / "release.json").read_bytes(), previous_release)
        self.assertIsNone(_recover(g))
        self.assert_data_unchanged(g, before)

    def test_retry_after_commit_is_a_verified_no_op(self):
        g = self.fixture()
        _apply(*self.arguments(g))
        self.assertIsNone(_apply(*self.arguments(g)))
        self.assertEqual(len([p for p in g.iterdir() if p.name.startswith("update-")]), 1)

    def test_moves_between_channels_only_to_a_newer_release(self):
        for installed, target, allowed in (
            ("v1.0.0-beta.2", "v1.0.0", True),
            ("v1.0.0", "v1.0.1", True),
            ("v1.0.0", "v1.1.0-beta.1", True),
            ("v1.0.0", "v1.0.0-beta.9", False),
            ("v1.10.0", "v1.9.0", False),
        ):
            with self.subTest(installed=installed, target=target):
                g = self.fixture()
                release = json.dumps({"sha256": "1" * 64, "version": installed})
                (g / "release.json").write_text(release)
                arguments = (g, target, lambda version: VerifiedCandidate(version, "2" * 64, b"synthetic candidate"),
                             lambda path: BuildIdentity(installed if path == g / "audiofonyx" else target, "3" * 64),
                             lambda *_: True)
                if allowed:
                    _apply(*arguments)
                    self.assertEqual(json.loads((g / "release.json").read_text())["version"], target)
                else:
                    with self.assertRaisesRegex(ValueError, "older release"):
                        _apply(*arguments)
                    self.assertEqual((g / "release.json").read_text(), release)
                    self.assertEqual((g / "audiofonyx").read_bytes(), b"synthetic old bytes")

    def test_old_launcher_marker_refused(self):
        g = self.fixture()
        (g.parent / ".audiofonyx-native-install").write_text('{"format":1}')
        with self.assertRaisesRegex(ValueError, "journal-aware"):
            _apply(*self.arguments(g))
