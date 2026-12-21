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

This checks the exact source commit and local tag name. If the exact commit
contains curated notes, they always take precedence. An invalid committed file
is an error, not a reason to fall back. If no notes are committed, the command
prints a clearly marked **REVIEW DRAFT**: a starting point, not ready to tag.
Edit it for users, verify it against the changes, commit the curated notes file
and rerun the check against the new exact commit. The release workflow still
requires the curated file at the tagged commit.

The draft groups conventional subjects as Added (`feat`), Fixed (`fix`),
Changed (`change`, `perf`, `i18n`) and Removed (`remove`), including scoped
subjects. The preview skips merges, common internal or release-only scopes,
and subjects with obvious signs of private material. It cannot certify that
every included line is public or that every user-facing change is represented.
Do not publish the raw draft; human review is required.

A stable tag uses the highest-numbered reachable stable tag as its baseline,
including changes from intervening betas. A beta uses the highest-numbered
reachable prior beta of the same version series, or the prior stable release.
If neither applies, the command reviews the full initial history. Only a
stable plan with curated notes includes a changelog entry preview; beta
releases leave the stable changelog unchanged.

The command prints the review plan by default. To save it privately, pass
`--output /path/to/new-plan.md`; it will not overwrite a file or write directly
to a release-notes filename. Neither mode creates a tag, modifies the
changelog, contacts GitHub, signs anything or triggers a release workflow.

Before taking any later release action, independently verify that the
approved commit is the intended commit on official `main` and that the tag
does not already exist remotely. Draft signing and publishing are separate,
explicit operations.
