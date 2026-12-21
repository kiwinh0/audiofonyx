"""Exercise the local release command from disposable Git repositories."""
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

SCRIPT = Path(__file__).with_name("prepare-release.py").resolve()


class PrepareReleaseTests(unittest.TestCase):
    def setUp(self):
        self.temp = self.enterContext(tempfile.TemporaryDirectory())
        self.repo = Path(self.temp) / "repo"
        self.repo.mkdir()
        self.git("init", "--quiet")
        self.git("config", "user.name", "Release Fixture")
        self.git("config", "user.email", "fixture@example.invalid")
        self.git("config", "commit.gpgsign", "false")
        self.write("README.md", "Project fixture.")
        self.commit("First fixture commit")

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.repo, text=True).strip()

    def write(self, name, text):
        (self.repo / name).write_text(text, encoding="utf-8")

    def commit(self, message):
        self.git("add", "-A")
        self.git("commit", "--quiet", "-m", message)
        return self.git("rev-parse", "HEAD")

    def notes(self, tag, body="### Added\n\n- Curated music changes.\n"):
        self.write(f"RELEASE_NOTES_{tag}.md", body)

    def cli(self, tag, sha=None, *options):
        return subprocess.run(
            [sys.executable, str(SCRIPT), "--tag", tag, "--expected-commit",
             self.git("rev-parse", "HEAD") if sha is None else sha, *options],
            cwd=self.repo, capture_output=True, text=True, check=False,
            env={**os.environ, "GIT_AUTHOR_NAME": "Unexpected write", "GIT_TERMINAL_PROMPT": "0"},
        )

    def assert_rejected(self, result, text):
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(text, result.stderr)
        self.assertFalse(result.stdout)

    def test_initial_release_uses_tracked_notes_and_dry_run_changes_nothing(self):
        tag = "v0.1.0"
        self.notes(tag)
        sha = self.commit("Curated notes")
        index = (self.repo / ".git/index").read_bytes()
        files = set(self.repo.iterdir())
        result = self.cli(tag, sha)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Channel: stable", result.stdout)
        self.assertIn("initial release history", result.stdout)
        self.assertIn("Stable changelog entry preview", result.stdout)
        self.assertIn("Curated music changes.", result.stdout)
        self.assertEqual(self.git("tag", "--list"), "")
        self.assertEqual(self.git("rev-parse", "HEAD"), sha)
        self.assertEqual((self.repo / ".git/index").read_bytes(), index)
        self.assertEqual(set(self.repo.iterdir()), files)

    def test_stable_baseline_ignores_betas_and_orders_stable_versions_numerically(self):
        self.git("tag", "-a", "-m", "stable fixture", "v0.9.9")
        self.write("README.md", "More fixture content.")
        self.commit("Later changes")
        self.git("tag", "v0.10.0")
        self.git("tag", "v0.10.1-beta.11")
        self.notes("v0.10.1")
        self.notes("v0.10.2-beta.1")
        sha = self.commit("Next notes")
        stable = self.cli("v0.10.1", sha)
        self.assertEqual(stable.returncode, 0, stable.stderr)
        self.assertIn(f"v0.10.0..{sha}", stable.stdout)
        beta = self.cli("v0.10.2-beta.1", sha)
        self.assertEqual(beta.returncode, 0, beta.stderr)
        self.assertIn("Channel: beta", beta.stdout)
        self.assertIn("stable changelog stays unchanged", beta.stdout)
        self.assertNotIn("Stable changelog entry preview", beta.stdout)

    def test_rejects_duplicate_wrong_commit_and_dirty_tracked_changes(self):
        tag = "v0.1.0-beta.1"
        initial = self.git("rev-parse", "HEAD")
        self.notes(tag)
        sha = self.commit("Beta notes")
        self.assert_rejected(self.cli(tag, sha[:7]), "full lowercase")
        self.assert_rejected(self.cli(tag, initial), "does not match")
        self.write("README.md", "Changes not in the proposed commit.")
        self.assert_rejected(self.cli(tag, sha), "tracked/staged")
        self.git("add", "README.md")
        self.assert_rejected(self.cli(tag, sha), "tracked/staged")
        self.git("reset", "--hard", "HEAD")
        self.git("tag", tag)
        self.assert_rejected(self.cli(tag, sha), "already exists locally")

    def test_rejects_noncanonical_tags_untracked_notes_and_committed_symlinks(self):
        for tag in ("v01.0.0", "v1.0.0-beta.0", "v1.0.0-beta.01", "v1.0.0-rc.1", "main"):
            self.assert_rejected(self.cli(tag), "canonical tag")
        tag = "v0.1.0"
        self.notes(tag)
        self.assert_rejected(self.cli(tag), "Commit RELEASE_NOTES")
        notes = self.repo / f"RELEASE_NOTES_{tag}.md"
        notes.unlink()
        notes.symlink_to("README.md")
        self.commit("Accidental symlink")
        self.assert_rejected(self.cli(tag), "regular file")

    def test_rejects_terminal_controls_and_refuses_to_overwrite_preview(self):
        tag = "v0.1.0"
        self.notes(tag, "bad control\x1b and lone CR\r.")
        self.commit("Invalid notes")
        self.assert_rejected(self.cli(tag), "without terminal controls")
        self.notes(tag)
        sha = self.commit("Corrected notes")
        target = Path(self.temp) / "preview.md"
        written = self.cli(tag, sha, "--output", str(target))
        self.assertEqual(written.returncode, 0, written.stderr)
        self.assertEqual(target.stat().st_mode & 0o777, 0o600)
        original = target.read_bytes()
        self.assert_rejected(self.cli(tag, sha, "--output", str(target)), "File exists")
        self.assertEqual(target.read_bytes(), original)
        self.assertEqual(self.git("tag", "--list"), "")


if __name__ == "__main__":
    unittest.main()
