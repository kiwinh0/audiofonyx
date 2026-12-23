# Releasing

One command cuts a release, and pushing its tag publishes it:

```sh
./scripts/release.sh beta "What this version is about" --dry-run
./scripts/release.sh beta "What this version is about"
```

`stable` does the same for a stable version. Always look at the dry run first: it
runs every check and prints the version, the notes and the git commands, and
changes nothing.

## The command

- **Version.** It comes from the tags. A beta takes the next number
  (`v0.1.0-beta.5` to `v0.1.0-beta.6`), the first one after a stable raises the
  patch, and a stable drops the suffix. Give `X.Y.Z` to choose another number:
  `beta 0.2.0` starts `v0.2.0-beta.1`. The tag format is fixed, because installed
  servers read it.
- **Checks.** Formatting, vet, `go.mod`, staticcheck, the Go tests with the race
  detector, the web tests, the release and installer tests, the build and
  govulncheck. They need `gcc` and `openssl` on the machine.
- **Database.** It stops if a migration that was already published has changed.
  A new migration is allowed, with a warning: servers that still use the
  launcher of beta 5 or earlier cannot take that version from the web page, so the
  notes have to ask them to [run the installer once](../.doc/updates.md#run-the-installer-once). Rehearse that update on a copy
  of a real installation first; see the
  [upgrade policy](native-upgrade-release-policy.md).
- **First stable.** Servers installed with beta 5 or earlier have to run the installer
  once to take it, so its notes, and those of the beta before it, have to say so. See
  [Run the installer once](../.doc/updates.md#run-the-installer-once).
- **Publishing.** It commits the notes, tags, pushes `main` and then the tag, and
  removes the notes from the branch. The tag keeps them. Each step only runs if
  the one before it worked.

## Notes

Without a notes file, the notes are built from the commit subjects: `feat:` goes to
Added, `fix:` to Fixed, `remove:` to Removed and everything else to Changed.
`docs:`, `test:`, `ci:`, `build:`, `style:` and `chore:` are left out.

A file written by hand always wins, and is better for anything people will notice.
Commit it before the release as `RELEASE_NOTES_<tag>.md`, with the title in bold on
the first line. A stable also adds its notes to `CHANGELOG.md`, with everything
since the previous stable.

## What GitHub does

`release.yml` runs once for each version tag:

1. **Build**: checks that the tag is on `main`, builds both architectures and starts
   the server that is about to be published.
2. **Sign**: signs the manifest with the key in the `release-signing` environment,
   after checking that it is the key `install.sh` trusts.
3. **Image**: at the same time as the signature, makes the container image of each
   architecture from the same binaries, on a machine of that architecture. They are
   pushed without a tag, so nobody gets them yet.
4. **Publish**: joins both images under the tags of the version, and then publishes
   the release, which stays hidden until its four files are uploaded.

A beta is a prerelease and takes the image tag `beta`. A stable becomes the latest
release and takes `latest`. Running an old release again cannot move either.

If a run fails, nothing has been announced: fix the cause and use *Re-run failed
jobs*. If the fix needs a commit, release the next number. A published version is
never replaced and a tag is never moved.

## Staying within the limits of GitHub

The [terms](https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features#actions)
allow Actions for building, testing and publishing the project in the repository,
and let GitHub restrict accounts for excessive use. So:

- Workflows run on a push to `main` or on a version tag. There are no schedules, and
  no workflow starts another.
- Only standard runners, which are free for public repositories. Every job has a time
  limit, and a newer push to `main` cancels the check of the older one.
- Files passed between jobs are deleted after one day.
- Commits are pushed together, not one by one, and a beta is published when there is
  something to try, not to test the pipeline.
- Releases are kept. GitHub sets no limit on their total size, and deleting them would
  break installations that point at them.
- Every action is pinned to a commit, and each job has only the permissions it uses.

## Settings on GitHub

- Environment `release-signing`, with the secret `RELEASE_ED25519_PRIVATE_KEY`. Under
  *Deployment branches and tags* it allows the tag rule `v*`. With a required
  reviewer, every release waits for that approval before it is signed.
- The package `audiofonyx` has to be public. GitHub creates it as private the first
  time, and it is changed once in the package settings.
