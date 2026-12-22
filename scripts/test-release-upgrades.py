"""Deprecated-update routes, immutable history and release evidence tests."""

import copy
import hashlib
import importlib
import unittest
from unittest.mock import patch

gate = importlib.import_module("check-release-upgrades")
OLD = ((1, "0001_base.sql", b"SELECT 1;"),)
NEW = (*OLD, (2, "0002_next.sql", b"SELECT 2;"))
COMMIT = "a" * 40
WORKLOAD = "e" * 64
BASE = "v0.1.0-beta.2"
TARGET = "v0.1.0-beta.3"
REPORT = f"{BASE} offline-maintenance default-refusal amd64 {COMMIT} {'a' * 64} {'c' * 64}\n".encode()


class ReleaseUpgradeTests(unittest.TestCase):
    def setUp(self):
        old = {"commit": "b" * 40, "amd64_sha256": "c" * 64,
               "routes": ("default-refusal", "offline-maintenance")}
        self.matrix = {BASE: old}
        self.valid = {
            "target": TARGET, "tested_commit": COMMIT, "schema": 2, "migration_digest": gate.digest(NEW),
            "workload_digest": WORKLOAD, "trials": [{
                "from": BASE, "from_commit": old["commit"], "arch": "amd64",
                "base_archive_sha256": old["amd64_sha256"], "route": route,
                "observations": list(gate.OBSERVATIONS[route]), "fixture": "debian13-systemd",
                "candidate_archive_sha256": "a" * 64, "report": "docs/release-upgrade-evidence/test.md",
                "report_sha256": hashlib.sha256(REPORT).hexdigest(),
            } for route in old["routes"]],
        }
        self.enterContext(patch.object(gate, "ancestry"))
        self.workload = self.enterContext(patch.object(gate, "workload_digest", return_value=WORKLOAD))
        self.report = self.enterContext(patch.object(gate, "blob", return_value=REPORT))

    def test_digest_matches_exact_length_prefixed_bytes(self):
        self.assertEqual(gate.digest(OLD), hashlib.sha256(b"1:13:0001_base.sql:9:SELECT 1;").hexdigest())

    def test_legacy_default_and_opt_in_routes_are_distinct(self):
        self.assertEqual(gate.routes(OLD, OLD, "same-schema-v1"), ("same-schema",))
        self.assertEqual(gate.routes(OLD, NEW, "same-schema-v1"), ("default-refusal", "offline-maintenance"))
        self.assertEqual(gate.routes(OLD, NEW, "schema-v2-opt-in"),
                         ("default-refusal", "offline-maintenance", "schema-supervisor-opt-in"))

    def test_rewritten_downgraded_or_inserted_migrations_refused(self):
        for changed in ((), ((1, OLD[0][1], b"changed"),), ((2, "0002_next.sql", b"next"), *OLD)):
            with self.assertRaisesRegex(ValueError, "applied SQL"):
                gate.routes(OLD, changed, "same-schema-v1")

    def test_exact_complete_receipt_passes(self):
        gate.check_receipt(self.valid, COMMIT, TARGET, NEW, self.matrix)

    def test_stale_receipt_or_workload_fails(self):
        for key, value in (("schema", 1), ("target", BASE), ("migration_digest", "1" * 64), ("workload_digest", "d" * 64)):
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, "candidate schema"):
                gate.check_receipt({**self.valid, key: value}, COMMIT, TARGET, NEW, self.matrix)
        self.workload.side_effect = [WORKLOAD, "9" * 64]
        with self.assertRaisesRegex(ValueError, "runtime sources"):
            gate.check_receipt(self.valid, COMMIT, TARGET, NEW, self.matrix)

    def test_unsupported_legacy_fallback_cannot_be_excused(self):
        payload = copy.deepcopy(self.valid)
        payload["trials"].pop()
        with self.assertRaisesRegex(ValueError, "Missing direct upgrade rehearsals"):
            gate.check_receipt(payload, COMMIT, TARGET, NEW, self.matrix)
        payload["trials"].append({**payload["trials"][0], "route": "unsupported"})
        with self.assertRaisesRegex(ValueError, "Unexpected or duplicate"):
            gate.check_receipt(payload, COMMIT, TARGET, NEW, self.matrix)

    def test_modified_historical_package_or_report_fails(self):
        payload = copy.deepcopy(self.valid)
        payload["trials"][0]["base_archive_sha256"] = "0" * 64
        with self.assertRaisesRegex(ValueError, "published source package"):
            gate.check_receipt(payload, COMMIT, TARGET, NEW, self.matrix)
        self.report.return_value += b"replacement"
        with self.assertRaisesRegex(ValueError, "report is missing, altered"):
            gate.check_receipt(self.valid, COMMIT, TARGET, NEW, self.matrix)

    def test_synthetic_sql_smoke_cannot_be_substituted_for_historical_runtime(self):
        payload = copy.deepcopy(self.valid)
        payload["trials"][0]["fixture"] = "sql-only"
        with self.assertRaisesRegex(ValueError, "Debian systemd fixture"):
            gate.check_receipt(payload, COMMIT, TARGET, NEW, self.matrix)

    def test_duplicate_json_and_noncanonical_versions_fail(self):
        with self.assertRaisesRegex(ValueError, "Duplicate"):
            gate.fields([("x", 1), ("x", 2)])
        for label in ("v0.1.0-beta.01", "v0.1.0", "v0.1.0-beta.0"):
            with self.assertRaisesRegex(ValueError, "canonical beta"):
                gate.version(label)


if __name__ == "__main__":
    unittest.main()
