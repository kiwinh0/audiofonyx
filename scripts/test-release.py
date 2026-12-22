#!/usr/bin/env python3
"""Run release.sh against throwaway repositories with a local bare remote."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

SCRIPTS = Path(__file__).resolve().parent
ENV = {
    "PATH": os.environ["PATH"], "HOME": "/nonexistent", "LC_ALL": "C.UTF-8",
    "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null",
    "GIT_AUTHOR_NAME": "Test", "GIT_AUTHOR_EMAIL": "test@example.invalid",
    "GIT_COMMITTER_NAME": "Test", "GIT_COMMITTER_EMAIL": "test@example.invalid",
}


class ReleaseTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory(prefix="audiofonyx-release-")
        self.addCleanup(temp.cleanup)
        self.remote = Path(temp.name, "remote.git")
        self.repo = Path(temp.name, "repo")
        subprocess.run(["git", "init", "-q", "--bare", "-b", "main", self.remote], check=True, env=ENV)
        subprocess.run(["git", "init", "-q", "-b", "main", self.repo], check=True, env=ENV)
        self.git("remote", "add", "origin", str(self.remote))
        (self.repo / "scripts").mkdir()
        shutil.copy2(SCRIPTS / "release.sh", self.repo / "scripts")
        self.commit("First version", "internal/database/migrations/0001.sql")
        self.git("push", "-q", "origin", "main")

    def git(self, *args):
        return subprocess.run(["git", *args], cwd=self.repo, env=ENV, check=True,
                              capture_output=True, text=True).stdout.strip()

    def commit(self, subject, name="file", text=None):
        path = self.repo / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text or subject)
        self.git("add", "-A")
        self.git("commit", "-qm", subject)

    def tag(self, *names):
        for name in names:
            self.commit(f"feat: work before {name}")
            self.git("tag", name)
        self.git("push", "-q", "origin", "main", *names)

    def release(self, *args, ok=True):
        done = subprocess.run(["scripts/release.sh", *args, "--skip-checks"], cwd=self.repo, env=ENV,
                              stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=60)
        output = done.stdout + done.stderr
        self.assertEqual(done.returncode == 0, ok, output)
        return output

    def remote_tags(self):
        return set(self.git("ls-remote", "--tags", "--refs", "origin").replace("refs/tags/", "").split()[1::2])

    def notes(self, tag):
        return self.git("show", f"{tag}:RELEASE_NOTES_{tag}.md")

    def test_beta_is_published_from_the_branch_that_holds_it(self):
        self.tag("v0.1.0-beta.9", "v0.1.0-beta.10")
        self.commit("feat(player): show the queue")
        self.commit("fix: keep the position")
        self.commit("Read the queue once")
        self.commit("remove: the old player")
        self.commit("docs: explain the queue")
        self.release("beta", "A better queue")
        self.assertIn("v0.1.0-beta.11", self.remote_tags())
        self.assertEqual(self.notes("v0.1.0-beta.11"),
                         "**A better queue**\n\n### Added\n\n- Show the queue\n\n### Fixed\n\n- Keep the position\n\n"
                         "### Changed\n\n- Read the queue once\n\n### Removed\n\n- The old player")
        self.assertEqual(self.git("rev-parse", "HEAD"), self.git("rev-parse", "origin/main"))
        subjects = self.git("log", "-2", "--format=%s").splitlines()
        self.assertEqual(subjects, ["chore(release): remove the notes of v0.1.0-beta.11 [skip ci]",
                                    "release: A better queue"])
        self.assertEqual(self.git("rev-parse", "v0.1.0-beta.11"), self.git("rev-parse", "HEAD~1"))
        self.assertFalse(list(self.repo.glob("RELEASE_NOTES_*")))
        self.assertFalse((self.repo / "CHANGELOG.md").exists())

    def test_versions(self):
        self.tag("v0.1.0-beta.2")
        for args, expected in ((["beta"], "v0.1.0-beta.3"), (["stable"], "v0.1.0"),
                               (["beta", "0.2.0"], "v0.2.0-beta.1"), (["stable", "v1.0.0"], "v1.0.0")):
            self.assertIn(f"-> {expected} (", self.release(*args, "--dry-run"))
        self.tag("v0.1.0")
        self.assertIn("-> v0.1.1-beta.1 (", self.release("beta", "--dry-run"))
        self.assertIn("v0.1.0 already exists", self.release("stable", "--dry-run", ok=False))
        self.assertIn("is older than v0.1.0", self.release("beta", "0.1.0", "--dry-run", ok=False))
        self.assertIn("is older than v0.1.0", self.release("stable", "0.0.9", "--dry-run", ok=False))

    def test_dry_run_changes_nothing(self):
        self.tag("v0.1.0-beta.1")
        before = self.git("rev-parse", "HEAD"), self.git("for-each-ref"), self.remote_tags()
        self.release("stable", "First", "--dry-run")
        self.assertEqual(before, (self.git("rev-parse", "HEAD"), self.git("for-each-ref"), self.remote_tags()))
        self.assertEqual(self.git("status", "--porcelain"), "")

    def test_changelog_lists_each_stable_with_everything_since_the_previous_one(self):
        self.tag("v0.1.0-beta.1", "v0.1.0-beta.2")
        self.release("stable", "First", "--yes")
        first = (self.repo / "CHANGELOG.md").read_text()
        self.assertTrue(first.startswith("# Changelog\n"))
        self.assertIn("## [0.1.0] - ", first)
        self.assertIn("- Work before v0.1.0-beta.1\n- Work before v0.1.0-beta.2\n", first)
        self.assertNotIn("**First**", first)
        self.commit("fix: the second one")
        self.release("beta")
        self.release("stable", "Second", "--yes")
        second = (self.repo / "CHANGELOG.md").read_text()
        self.assertLess(second.index("## [0.1.1]"), second.index("## [0.1.0]"))
        entry = second[second.index("## [0.1.1]"):second.index("## [0.1.0]")]
        self.assertIn("- The second one", entry)
        self.assertNotIn("Work before", entry)
        self.assertNotIn("Minor updates", entry)

    def test_notes_written_by_hand_win(self):
        self.tag("v0.1.0-beta.1")
        self.commit("docs: release notes", "RELEASE_NOTES_v0.1.0-beta.2.md", "**By hand**\n\nWritten.\n")
        self.assertIn("does not match", self.release("beta", "Other", ok=False))
        self.release("beta")
        self.assertEqual(self.notes("v0.1.0-beta.2"), "**By hand**\n\nWritten.")
        self.commit("docs: release notes", "RELEASE_NOTES_v0.1.0-beta.3.md", "## No title\n")
        self.assertIn("first line", self.release("beta", ok=False))

    def test_stops_before_writing(self):
        self.tag("v0.1.0-beta.1")
        head = self.git("rev-parse", "HEAD")
        self.assertIn("no terminal", self.release("stable", ok=False))
        self.assertIn("another product", self.release("beta", "Like Lastboard", ok=False))
        self.assertIn("beta number is computed", self.release("beta", "0.1.0-beta.7", ok=False))
        self.assertIn("one title only", self.release("beta", "Two", "words", ok=False))
        (self.repo / "loose").write_text("x")
        self.assertIn("Commit or stash", self.release("beta", ok=False))
        (self.repo / "loose").unlink()
        self.git("checkout", "-qb", "other")
        self.assertIn("On branch 'other'", self.release("beta", ok=False))
        self.assertEqual(self.git("rev-parse", "HEAD"), head)
        self.assertEqual(self.remote_tags(), {"v0.1.0-beta.1"})

    def test_branch_behind_origin_and_unreachable_origin(self):
        self.tag("v0.1.0-beta.1")
        self.git("reset", "-q", "--hard", "HEAD~1")
        self.assertIn("behind origin", self.release("beta", ok=False))
        self.git("reset", "-q", "--hard", "origin/main")
        self.git("remote", "set-url", "origin", "/nonexistent")
        self.assertIn("Could not reach origin", self.release("beta", ok=False))
        self.assertEqual(self.git("tag"), "v0.1.0-beta.1")

    def test_published_migrations_cannot_change(self):
        self.tag("v0.1.0-beta.1")
        self.commit("feat: a table", "internal/database/migrations/0002.sql")
        self.assertIn("changes the database", self.release("beta", "--dry-run"))
        self.commit("fix: a comment", "internal/database/migrations/0001.sql", "changed")
        self.assertIn("cannot change", self.release("beta", "--dry-run", ok=False))

    def test_a_refused_branch_leaves_nothing_published(self):
        self.tag("v0.1.0-beta.1")
        # Only the branch is refused: the tag would get through if it were pushed.
        hook = self.remote / "hooks/update"
        hook.parent.mkdir(exist_ok=True)
        hook.write_text("#!/bin/sh\n[ \"$1\" != refs/heads/main ]\n")
        hook.chmod(0o755)
        self.assertIn("The branch was not pushed", self.release("beta", ok=False))
        self.assertEqual(self.remote_tags(), {"v0.1.0-beta.1"})


class ImageTagTests(unittest.TestCase):
    TAGS = ("v0.1.0-beta.9", "v0.1.0-beta.10", "v0.1.0", "v0.2.0-beta.1", "v0.9.0", "v0.10.0", "v0.11.0-rc.1")

    def tags(self, version, published=TAGS):
        listing = "".join(f"{'0' * 40}\trefs/tags/{tag}\n" for tag in published)
        return subprocess.run([SCRIPTS / "release-image-tags.sh", version], input=listing,
                              capture_output=True, text=True, timeout=10)

    def test_moving_tags_go_to_the_newest_of_their_kind(self):
        for version, expected in (("v0.10.0", ["v0.10.0", "latest"]), ("v0.9.0", ["v0.9.0"]),
                                  ("v0.2.0-beta.1", ["v0.2.0-beta.1", "beta"]), ("v0.1.0-beta.10", ["v0.1.0-beta.10"])):
            self.assertEqual(self.tags(version).stdout.split(), expected)
        self.assertEqual(self.tags("v0.1.0-beta.10", self.TAGS[:2]).stdout.split(), ["v0.1.0-beta.10", "beta"])

    def test_unknown_version_is_an_error(self):
        self.assertNotEqual(self.tags("v3.0.0").returncode, 0)
        self.assertNotEqual(self.tags("v0.1.0", ()).returncode, 0)


if __name__ == "__main__":
    unittest.main()
