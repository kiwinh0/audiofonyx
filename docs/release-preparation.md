# Prepare a release locally

Prepare a short, user-facing Markdown file named
`RELEASE_NOTES_<tag>.md` in the repository root and include it in the reviewed
release commit. Mention the changes users can see, relevant limits and manual
steps; do not dump commit subjects or include private notes or credentials.
For example: `RELEASE_NOTES_v0.1.0-beta.1.md`.

Run this offline in a full Git checkout with no staged or tracked changes:

```sh
python3 scripts/prepare-release.py \
  --tag v0.1.0-beta.1 \
  --expected-commit "$(git rev-parse HEAD)"
```

This checks the exact source commit, the local tag name and the committed notes
file. It prints a review plan by default. To save that plan, pass
`--output /path/to/new-plan.md`; it will not overwrite an existing file.
Neither mode creates a tag, modifies the changelog, contacts GitHub, signs
anything or triggers a release workflow.

A stable tag uses the highest-numbered stable tag reachable from the
release commit as the review baseline, or the full initial release history if
there is none. Its plan includes a curated stable changelog entry to review.
A beta has release notes but does not add a stable changelog entry.

Before taking any later release action, independently verify that the
approved commit is the intended commit on official `main` and that the tag
does not already exist remotely. Draft signing and publishing are separate,
explicit operations.
