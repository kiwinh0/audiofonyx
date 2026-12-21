#!/usr/bin/env python3
"""Review a proposed Audiofonyx release using local Git and curated notes only."""
import argparse
import os
from pathlib import Path
import re
import subprocess
import sys
import unicodedata

PART = r"(0|[1-9][0-9]{0,8})"
TAG = re.compile(rf"v{PART}\.{PART}\.{PART}(?:-beta\.([1-9][0-9]{{0,8}}))?")
MAX_NOTES = 16 << 10
GIT_ENV = {
    **os.environ,
    "GIT_OPTIONAL_LOCKS": "0",
    "GIT_NO_LAZY_FETCH": "1",
    "GIT_TERMINAL_PROMPT": "0",
}


class ReviewError(Exception):
    pass


def git(*args):
    result = subprocess.run(
        ["git", "-c", "core.fsmonitor=false", *args],
        env=GIT_ENV, capture_output=True, check=False, timeout=30
    )
    if result.returncode:
        raise ReviewError(f"Local Git could not complete {args[0]}; check the checkout.")
    return result.stdout


def version(tag):
    match = TAG.fullmatch(tag)
    if not match:
        raise ReviewError("Use a canonical tag vX.Y.Z (stable) or vX.Y.Z-beta.N (beta).")
    major, minor, patch, beta = match.groups()
    return tuple(map(int, (major, minor, patch))), int(beta) if beta else None


def checkout(sha):
    algorithm = git("rev-parse", "--show-object-format").strip()
    size = {b"sha1": 40, b"sha256": 64}.get(algorithm)
    if not size or not re.fullmatch(rf"[0-9a-f]{{{size}}}", sha):
        raise ReviewError("Supply the full lowercase Git commit ID, not a branch or abbreviation.")
    if git("rev-parse", "--verify", "HEAD^{commit}").decode("ascii").strip() != sha:
        raise ReviewError("The checked-out commit does not match --expected-commit.")
    if git("status", "--porcelain=v1", "--untracked-files=no", "--ignore-submodules=none"):
        raise ReviewError("Commit or remove tracked/staged changes before preparing a release.")


def exact_notes(tag, sha):
    name = f"RELEASE_NOTES_{tag}.md"
    entry = git("ls-tree", "-z", "--full-tree", sha, "--", name)
    match = re.fullmatch(rb"100(?:644|755) blob ([a-f0-9]+)\t" + re.escape(name.encode()) + rb"\0", entry)
    if not match:
        raise ReviewError(f"Commit {name} as a regular file in the exact release commit.")
    oid = match[1].decode("ascii")
    size = int(git("cat-file", "-s", oid))
    if not 0 < size <= MAX_NOTES:
        raise ReviewError(f"{name} must not be empty or exceed {MAX_NOTES} bytes.")
    try:
        text = git("cat-file", "blob", oid).decode("utf-8")
    except UnicodeError as exc:
        raise ReviewError(f"{name} must contain UTF-8 Markdown.") from exc
    text = text.replace("\r\n", "\n")
    if not text.strip() or any(
        unicodedata.category(ch) == "Cc" and ch not in "\n\t" for ch in text
    ):
        raise ReviewError(f"{name} must contain reviewable text without terminal controls.")
    return text.strip()


def stable_baseline(sha):
    if git("rev-parse", "--is-shallow-repository").strip() != b"false":
        raise ReviewError("Use a full local clone to establish the previous stable release.")
    reachable = git("for-each-ref", "--merged=" + sha, "--format=%(refname:strip=2)", "refs/tags")
    stable = []
    for line in reachable.splitlines():
        # Noncanonical tags do not belong to Audiofonyx release history.
        tag = line.decode("ascii", "replace")
        if TAG.fullmatch(tag):
            number, build = version(tag)
            if build is None:
                stable.append((number, tag))
    return max(stable)[1] if stable else None


def plan(tag, sha):
    number, build = version(tag)
    checkout(sha)
    refs = git("for-each-ref", "--format=%(refname)", "refs/tags")
    if ("refs/tags/" + tag).encode() in refs.splitlines():
        raise ReviewError("That tag already exists locally. No existing tag will be changed.")
    previous = stable_baseline(sha)
    if previous and number <= version(previous)[0]:
        raise ReviewError("The proposed release must be newer than the previous reachable stable release.")
    notes = exact_notes(tag, sha)
    review_range = f"{previous}..{sha}" if previous else f"{sha} (initial release history)"
    content = [
        f"# Audiofonyx {tag}: local release review",
        "",
        f"- Channel: {'stable' if build is None else 'beta'}",
        f"- Source commit: `{sha}`",
        f"- Previous reachable stable tag: `{previous}`" if previous else "- Previous reachable stable tag: none",
        f"- Review range: `{review_range}`",
        "- Official main, remote tag availability, signing and publication have not been checked.",
        "",
        "## Curated release notes",
        "",
        notes,
    ]
    if build is None:
        content += ["", "## Stable changelog entry preview", "", f"### {tag}", "", notes]
    else:
        content += ["", "The stable changelog stays unchanged for beta releases."]
    checkout(sha)
    return "\n".join(content) + "\n"


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag", required=True, help="Proposed canonical stable or beta tag")
    parser.add_argument("--expected-commit", required=True, help="Full commit ID to verify")
    parser.add_argument("--output", type=Path, help="Optional new, private local review file")
    args = parser.parse_args(argv)
    try:
        text = plan(args.tag, args.expected_commit)
        if args.output is None:
            sys.stdout.write(text)
        else:
            # Explicit opt-in; never overwrite a local file or create parent directories.
            fd = os.open(args.output, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
            with os.fdopen(fd, "w", encoding="utf-8") as file:
                file.write(text)
            print(f"Wrote the local review plan to {args.output}. No tag was created.")
    except (ReviewError, OSError, subprocess.TimeoutExpired) as err:
        parser.exit(1, f"prepare-release: {err}\n")


if __name__ == "__main__":
    main()
