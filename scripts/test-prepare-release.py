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

    def test_rejects_noncanonical_tags_ignores_untracked_notes_and_rejects_committed_symlinks(self):
        for tag in ("v01.0.0", "v1.0.0-beta.0", "v1.0.0-beta.01", "v1.0.0-rc.1", "main"):
            self.assert_rejected(self.cli(tag), "canonical tag")
        tag = "v0.1.0"
        self.notes(tag)
        draft = self.cli(tag)
        self.assertEqual(draft.returncode, 0, draft.stderr)
        self.assertIn("REVIEW DRAFT", draft.stdout)
        self.assertNotIn("Curated music changes", draft.stdout)
        notes = self.repo / f"RELEASE_NOTES_{tag}.md"
        notes.unlink()
        notes.symlink_to("README.md")
        self.commit("Accidental symlink")
        self.assert_rejected(self.cli(tag), "regular file")

    def append_commit(self, subject):
        self.write("README.md", self.git("rev-parse", "HEAD"))
        return self.commit(subject)

    def test_initial_draft_is_deterministic_grouped_and_filtered(self):
        tag = "v0.1.0-beta.1"
        for subject in (
            "feat(player): add playback controls",
            "feat: add playback controls",
            "fix(library)!: handle missing artwork",
            "perf(player): load longer queues faster",
            "remove: remove an obsolete menu",
            "fix(docs): ignore broken screenshots",
            "fix(release): ignore source archive script",
            "chore: ignore release housekeeping",
            "fix: ignore private token hunter123",
            "feat: ignore endpoint https://example.invalid/private",
            "fix: ignore A1234567890123456789012345",
            "fix: ignore the unit tests",
            "Free-form subject does not become public notes",
        ):
            self.append_commit(subject)
        sha = self.git("rev-parse", "HEAD")
        index = (self.repo / ".git/index").read_bytes()
        first = self.cli(tag)
        self.assertEqual(first.returncode, 0, first.stderr)
        self.assertEqual(self.cli(tag).stdout, first.stdout)
        self.assertIn("initial release history", first.stdout)
        self.assertIn("REVIEW DRAFT", first.stdout)
        self.assertIn("new exact commit before tagging", first.stdout)
        for expected in (
            "### Added\n\n- Add playback controls",
            "### Fixed\n\n- Handle missing artwork",
            "### Changed\n\n- Load longer queues faster",
            "### Removed\n\n- Remove an obsolete menu",
        ):
            self.assertIn(expected, first.stdout)
        self.assertEqual(first.stdout.count("Add playback controls"), 1)
        self.assertNotIn("ignore", first.stdout)
        self.assertNotIn("Free-form subject", first.stdout)
        self.assertEqual(self.git("tag", "--list"), "")
        self.assertEqual(self.git("rev-parse", "HEAD"), sha)
        self.assertEqual((self.repo / ".git/index").read_bytes(), index)
        self.assertFalse((self.repo / f"RELEASE_NOTES_{tag}.md").exists())
        self.assert_rejected(
            self.cli(tag, sha, "--output", str(Path(self.temp) / f"RELEASE_NOTES_{tag}.md")),
            "separate review filename",
        )

    def test_beta_uses_previous_beta_in_series_while_stable_uses_prior_stable(self):
        self.git("tag", "v0.1.0")
        self.append_commit("feat: launched synchronized playback")
        self.git("tag", "v0.2.0-beta.2")
        self.append_commit("feat: added keyboard shortcuts")
        self.git("tag", "-a", "-m", "beta fixture", "v0.2.0-beta.10")
        self.append_commit("fix: restored missing artwork")
        self.git("tag", "v0.3.0-beta.1")
        sha = self.append_commit("remove: removed deprecated settings")
        beta = self.cli("v0.2.0-beta.11")
        self.assertEqual(beta.returncode, 0, beta.stderr)
        self.assertIn(f"v0.2.0-beta.10..{sha}", beta.stdout)
        self.assertIn("Restored missing artwork", beta.stdout)
        self.assertNotIn("Added keyboard shortcuts", beta.stdout)
        self.assert_rejected(self.cli("v0.2.0-beta.9"), "newer than the previous reachable beta")
        stable = self.cli("v0.2.0")
        self.assertEqual(stable.returncode, 0, stable.stderr)
        self.assertIn(f"v0.1.0..{sha}", stable.stdout)
        self.assertIn("Launched synchronized playback", stable.stdout)
        self.assertIn("requires curated, committed notes", stable.stdout)
        new_series = self.cli("v0.4.0-beta.1")
        self.assertEqual(new_series.returncode, 0, new_series.stderr)
        self.assertIn(f"v0.1.0..{sha}", new_series.stdout)

    def test_curated_wins_even_with_eligible_subjects(self):
        tag = "v0.1.0"
        self.append_commit("feat: add a different description")
        self.notes(tag)
        self.commit("chore: commit reviewed notes")
        result = self.cli(tag)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotIn("REVIEW DRAFT", result.stdout)
        self.assertNotIn("different description", result.stdout)
        self.assertEqual(result.stdout.count("Curated music changes."), 2)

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
