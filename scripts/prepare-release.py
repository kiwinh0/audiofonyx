#!/usr/bin/env python3
"""Review a proposed Audiofonyx release using local Git and human-reviewed notes."""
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
SECTIONS = {
    "feat": "Added", "fix": "Fixed", "change": "Changed", "perf": "Changed",
    "i18n": "Changed", "remove": "Removed",
}
SUBJECT = re.compile(r"([a-z]+)(?:\(([a-z0-9_ /-]+)\))?!?: (.+)", re.ASCII | re.IGNORECASE)
PRIVATE_SCOPE = re.compile(
    r"\b(?:release|build|ci|docs|test(?:s|ing)?|style|internal|deps|devtools|lint|format|fixture(?:s)?|infra)\b",
    re.ASCII | re.IGNORECASE,
)
UNSUITABLE = re.compile(
    r"\b(?:secrets?|tokens?|credentials?|passwords?|passphrases?|private[ -]keys?|"
    r"authorization|bearer|signing|release[ -]pipeline|release[ -]notes|workflows?|"
    r"internal[ -]only|fixtures?|unit[ -]tests?|snapshot[ -]tests?|"
    r"formatting|lint(?:ing)?|dev[ -]only|code[ -]generation|dependencies)\b"
    r"|https?://|[^\s]+@[^\s]+|[A-Za-z0-9_+/=-]{24,}|[<>{}\[\]@=\x60]",
    re.ASCII | re.IGNORECASE,
)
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
    if not entry:
        return None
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


def release_baselines(tag, sha):
    if git("rev-parse", "--is-shallow-repository").strip() != b"false":
        raise ReviewError("Use a full local clone to establish the release history.")
    reachable = git("for-each-ref", "--merged=" + sha, "--format=%(refname:strip=2)", "refs/tags")
    target, build = version(tag)
    stable = []
    betas = []
    for line in reachable.splitlines():
        # Noncanonical tags do not belong to Audiofonyx release history.
        candidate = line.decode("ascii", "replace")
        if TAG.fullmatch(candidate):
            number, candidate_build = version(candidate)
            if candidate_build is None:
                stable.append((number, candidate))
            elif build is not None and number == target:
                betas.append((candidate_build, candidate))
    previous_stable = max(stable)[1] if stable else None
    if previous_stable and target <= version(previous_stable)[0]:
        raise ReviewError("The proposed release must be newer than the previous reachable stable release.")
    if betas and max(betas)[0] >= build:
        raise ReviewError("The proposed beta must be newer than the previous reachable beta in this series.")
    return previous_stable, max(betas)[1] if betas else previous_stable


def draft_notes(previous, sha):
    revision = f"refs/tags/{previous}..{sha}" if previous else sha
    subjects = git("log", "--no-merges", "--format=%s", revision, "--")
    groups = {section: set() for section in SECTIONS.values()}
    for line in subjects.split(b"\n"):
        try:
            subject = line.decode("utf-8")
        except UnicodeError:
            continue
        match = SUBJECT.fullmatch(subject)
        if not match:
            continue
        kind, scope, title = match.groups()
        section = SECTIONS.get(kind.lower())
        title = " ".join(title.split())
        if (
            not section or (scope and PRIVATE_SCOPE.search(scope)) or not title
            or len(title) > 160 or not title[0].isalpha() or UNSUITABLE.search(title)
            or any(unicodedata.category(ch).startswith("C") for ch in subject)
        ):
            continue
        groups[section].add(title[0].upper() + title[1:])
    lines = []
    output_size = 0
    for section, titles in groups.items():
        heading = f"### {section}"
        for title in sorted(titles, key=lambda value: (value.casefold(), value)):
            bullet = f"- {title}"
            # Keep the draft comfortably within the limit for future curated notes.
            output_size += len((heading + bullet + "\n\n").encode())
            if output_size > MAX_NOTES * 3 // 4:
                return "\n".join(lines + ["", "Draft truncated; review the remaining commits manually."])
            if heading:
                lines += ([""] if lines else []) + [heading, ""]
                heading = ""
            lines.append(bullet)
    return "\n".join(lines) or "No eligible conventional commit subjects. Write the release notes manually."


def plan(tag, sha):
    _, build = version(tag)
    checkout(sha)
    refs = git("for-each-ref", "--format=%(refname)", "refs/tags")
    if ("refs/tags/" + tag).encode() in refs.splitlines():
        raise ReviewError("That tag already exists locally. No existing tag will be changed.")
    previous_stable, previous = release_baselines(tag, sha)
    notes = exact_notes(tag, sha)
    curated = notes is not None
    if not curated:
        notes = draft_notes(previous, sha)
    review_range = f"{previous}..{sha}" if previous else f"{sha} (initial release history)"
    content = [
        f"# Audiofonyx {tag}: local release review",
        "",
        f"- Channel: {'stable' if build is None else 'beta'}",
        f"- Source commit: `{sha}`",
        f"- Previous reachable stable tag: `{previous_stable}`" if previous_stable else "- Previous reachable stable tag: none",
        f"- Review range: `{review_range}`",
        "- Official main, remote tag availability, signing and publication have not been checked.",
        "",
        "## Curated release notes" if curated else "## REVIEW DRAFT — not approved for release",
        "",
        notes,
    ]
    if not curated:
        content += [
            "",
            f"Review and edit these suggestions, then commit RELEASE_NOTES_{tag}.md.",
            "Run this check against that new exact commit before tagging. The draft is not final release notes.",
        ]
    if build is None:
        if curated:
            content += ["", "## Stable changelog entry preview", "", f"### {tag}", "", notes]
        else:
            content += ["", "A stable changelog preview requires curated, committed notes."]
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
            if re.fullmatch(r"RELEASE_NOTES_.*\.md", args.output.name, re.IGNORECASE):
                raise ReviewError("Use a separate review filename, not a release-notes filename.")
            # Explicit opt-in; never overwrite a local file or create parent directories.
            fd = os.open(args.output, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
            with os.fdopen(fd, "w", encoding="utf-8") as file:
                file.write(text)
            print(f"Wrote the local review plan to {args.output}. No tag was created.")
    except (ReviewError, OSError, subprocess.TimeoutExpired) as err:
        parser.exit(1, f"prepare-release: {err}\n")


if __name__ == "__main__":
    main()
