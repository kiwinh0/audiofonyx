#!/usr/bin/env bash
#
# Cut a release: beta or stable.
#
# Usage: ./scripts/release.sh beta|stable [X.Y.Z] ["release title"]
#                             [--dry-run] [--yes] [--skip-checks]
#
# The version comes from the tags; no file in the tree carries it.
#   beta    v0.1.0-beta.5 -> v0.1.0-beta.6, and v0.1.0 -> v0.1.1-beta.1
#   stable  v0.1.0-beta.6 -> v0.1.0
# X.Y.Z chooses another number. With `beta` it is the version the beta leads to
# (`beta 0.2.0` gives v0.2.0-beta.1), so it can never publish a stable.
#
# The title is the one-line summary that heads the notes. Notes written by hand in
# RELEASE_NOTES_<tag>.md always win over the ones generated from commit subjects;
# their first line is **the title**.
#
# --dry-run runs the checks and prints the version, the notes and the git commands
# without writing anything. Pushing the tag is what publishes: see docs/releasing.md.

set -euo pipefail

cd "$(dirname "$0")/.."

RELEASE_BRANCH="main"
STATICCHECK_VERSION="v0.8.2"
GOVULNCHECK_VERSION="v1.9.0"
MIGRATIONS="internal/database/migrations"
VERSION_RE='^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(-beta\.[1-9][0-9]{0,8})?$'
# Names that do not belong in what a release publishes.
OTHER_PRODUCTS='CodigoSH|Lastboard|LastHelp|LastGYM|LastDAV'

die() {
	echo "❌ $1" >&2
	exit 1
}

# --- Arguments -------------------------------------------------------------

TYPE="" TITLE="" BASE=""
DRY_RUN=0 SKIP_CHECKS=0 ASSUME_YES=0

for arg in "$@"; do
	case "$arg" in
		beta | stable)
			[ -z "$TYPE" ] || die "Choose beta or stable once."
			TYPE="$arg"
			;;
		--dry-run) DRY_RUN=1 ;;
		--skip-checks) SKIP_CHECKS=1 ;;
		--yes | -y) ASSUME_YES=1 ;;
		-*) die "Unknown option: $arg" ;;
		*)
			if [[ "$arg" =~ ^v?([0-9]+\.[0-9]+\.[0-9]+)$ ]]; then
				[ -z "$BASE" ] || die "Give one version only."
				BASE="${BASH_REMATCH[1]}"
			elif [[ "$arg" =~ ^v?[0-9]+\.[0-9]+\.[0-9]+- ]]; then
				die "Give the version as X.Y.Z; the beta number is computed."
			else
				[ -z "$TITLE" ] || die "Give one title only, in quotes."
				TITLE="$arg"
			fi
			;;
	esac
done

[ -n "$TYPE" ] || die "Usage: ./scripts/release.sh beta|stable [X.Y.Z] [\"release title\"] [--dry-run] [--yes] [--skip-checks]"

if [ "$TYPE" = stable ] && [ "$DRY_RUN$ASSUME_YES" = 00 ] && [ ! -t 0 ]; then
	die "A stable asks for confirmation and there is no terminal. Run it again with --yes."
fi

WORK=$(mktemp -d)
trap 'rm -rf -- "$WORK"' EXIT

[ "$DRY_RUN" = 0 ] || echo "🧪 DRY RUN: nothing will be written, committed or pushed."

# --- Repository ------------------------------------------------------------

echo "🔍 Checking the repository..."
branch=$(git rev-parse --abbrev-ref HEAD)
[ "$branch" = "$RELEASE_BRANCH" ] || die "On branch '$branch'. Releases are cut from '$RELEASE_BRANCH'."

if [ -n "$(git status --porcelain)" ]; then
	git status --short
	[ "$DRY_RUN" = 1 ] || die "Commit or stash these changes first."
	echo "   ⚠️  A real run would stop here."
fi

# The version is computed from the tags, so an unreachable origin is not a detail.
if ! git fetch --quiet --tags origin "$RELEASE_BRANCH"; then
	[ "$DRY_RUN" = 1 ] || die "Could not reach origin to read the published versions."
	echo "   ⚠️  Could not reach origin; using the tags already here."
fi
behind=$(git rev-list --count "HEAD..origin/$RELEASE_BRANCH")
[ "$behind" = 0 ] || die "$RELEASE_BRANCH is $behind commit(s) behind origin. Pull first."
ahead=$(git rev-list --count "origin/$RELEASE_BRANCH..HEAD")
[ "$ahead" = 0 ] || echo "   ℹ️  $ahead local commit(s) will be pushed with the release."

# --- Version ---------------------------------------------------------------

# Newest first, with a stable after its own betas.
versions=$(git -c versionsort.suffix=-beta. tag --merged HEAD --sort=-v:refname -l 'v*' |
	grep -E "$VERSION_RE" || true)
current=$(head -n 1 <<<"$versions")
last_stable=$(grep -v -- '-beta\.' <<<"$versions" | head -n 1 || true)
[ -n "$current" ] || [ -n "$BASE" ] || die "No version tag yet. Give the first version as X.Y.Z."

if [ -z "$BASE" ]; then
	BASE=${current#v}
	BASE=${BASE%-beta.*}
	if [ "$TYPE" = beta ] && [[ "$current" != *-beta.* ]]; then
		BASE="${BASE%.*}.$((${BASE##*.} + 1))"
	fi
fi

if [ "$TYPE" = beta ]; then
	last=$(grep -E "^v${BASE//./\\.}-beta\." <<<"$versions" | head -n 1 || true)
	TAG="v$BASE-beta.$((${last##*.} + 1))"
	SINCE="$current"
else
	TAG="v$BASE"
	SINCE="$last_stable"
fi

[[ "$TAG" =~ $VERSION_RE ]] || die "$TAG is not a valid version."
! git rev-parse --verify --quiet "refs/tags/$TAG" >/dev/null || die "$TAG already exists. Give the next version as X.Y.Z."
if [ -n "$current" ]; then
	# sort -V puts `~` before the end of the line, so a beta sorts below its stable.
	newest=$(printf '%s\n%s\n' "${current/-beta/\~beta}" "${TAG/-beta/\~beta}" | sort -V | tail -n 1)
	[ "$newest" = "${TAG/-beta/\~beta}" ] || die "$TAG is older than $current, which is already published."
fi
echo "🚀 ${current:-no version yet} -> $TAG ($TYPE)"

# --- Database --------------------------------------------------------------

# A published migration never changes: installations have already run it.
if [ -n "$current" ]; then
	changed=$(git diff --name-status --no-renames "$current" HEAD -- "$MIGRATIONS")
	if grep -qv '^A' <<<"${changed:-A}"; then
		die "These migrations were published in $current and cannot change:"$'\n'"$(grep -v '^A' <<<"$changed")"
	fi
	if [ -n "$changed" ]; then
		echo "   ⚠️  This version changes the database, so existing installations cannot"
		echo "      update from the web page. Say so in the notes, with the manual steps."
	fi
fi

# --- Notes -----------------------------------------------------------------

NOTES_FILE="RELEASE_NOTES_$TAG.md"

if [ -f "$NOTES_FILE" ]; then
	IFS= read -r first <"$NOTES_FILE" || true
	[[ "$first" =~ ^\*\*(.+)\*\*$ ]] || die "The first line of $NOTES_FILE must be **the release title**."
	[ -z "$TITLE" ] || [ "$TITLE" = "${BASH_REMATCH[1]}" ] || die "The title does not match the one in $NOTES_FILE: ${BASH_REMATCH[1]}"
	TITLE="${BASH_REMATCH[1]}"
	cp "$NOTES_FILE" "$WORK/notes.md"
else
	if [ -z "$TITLE" ] && [ -t 0 ] && [ "$DRY_RUN" = 0 ]; then
		read -r -p "Title for this release (one line): " TITLE || TITLE=""
	fi
	TITLE="${TITLE:-Minor updates}"
	[[ "$TITLE" != *$'\n'* ]] || die "The title is a single line."

	# Left out: what changes nothing for whoever runs the server.
	housekeeping='^(release|test|ci|style|docs|build|chore)(\([^)]*\))?!?:|^[a-z]+\((docs|ci|release)\)!?:|^Merge '
	git log "${SINCE:+$SINCE..}HEAD" --format=%s | grep -vE "$housekeeping" >"$WORK/subjects" || true

	# section "Heading" include|exclude 'types'
	section() {
		local flags=-iE lines
		[ "$2" = include ] || flags=-viE
		lines=$(grep "$flags" "^($3)(\([^)]*\))?!?:" "$WORK/subjects" |
			sed -E 's/^(feat|fix|change|refactor|perf|i18n|revert|remove)(\([^)]*\))?!?: *//I' |
			awk 'NF { print "- " toupper(substr($0, 1, 1)) substr($0, 2) }' | sort -u || true)
		[ -z "$lines" ] || printf '### %s\n\n%s\n\n' "$1" "$lines"
	}
	{
		printf '**%s**\n\n' "$TITLE"
		section Added include feat
		section Fixed include fix
		section Changed exclude 'feat|fix|remove'
		section Removed include remove
	} >"$WORK/notes.md"
fi

if named=$(printf '%s\n' "$TITLE" | cat - "$WORK/notes.md" | grep -iwE "$OTHER_PRODUCTS"); then
	die "The notes name another product. Write $NOTES_FILE by hand without it:"$'\n'"$named"
fi

# The changelog lists stable versions only.
if [ "$TYPE" = stable ]; then
	{
		printf '## [%s] - %s\n\n' "${TAG#v}" "$(date +%Y-%m-%d)"
		sed '1d' "$WORK/notes.md" | sed '/./,$!d'
		printf '\n'
	} | cat -s >"$WORK/entry.md"
	if [ -f CHANGELOG.md ]; then
		cp CHANGELOG.md "$WORK/old.md"
	else
		printf '# Changelog\n\nStable versions of Audiofonyx.\n\n' >"$WORK/old.md"
	fi
	# Before the newest version, or at the end when there is none yet.
	awk 'NR == FNR { entry = entry $0 "\n"; next }
		/^## \[/ && !done { printf "%s", entry; done = 1 }
		{ print }
		END { if (!done) printf "%s", entry }' "$WORK/entry.md" "$WORK/old.md" >"$WORK/changelog.md"
fi

# --- Checks ----------------------------------------------------------------

check() {
	local label=$1
	shift
	if ! "$@" >"$WORK/check.log" 2>&1; then
		tail -n 40 "$WORK/check.log" >&2
		die "$label failed: $*"
	fi
	echo "   ✅ $label"
}

if [ "$SKIP_CHECKS" = 1 ]; then
	echo "⏭️  Checks skipped (--skip-checks)."
else
	echo "🧪 Checking the code..."
	command -v gcc >/dev/null || die "The race detector needs gcc on this machine."
	command -v openssl >/dev/null || die "The installer tests need the openssl command on this machine."
	check "formatting and vet" make lint
	check "go.mod" go mod tidy -diff
	check "staticcheck" go run "honnef.co/go/tools/cmd/staticcheck@$STATICCHECK_VERSION" ./cmd/... ./internal/...
	check "server tests" env CGO_ENABLED=1 go test -count=1 -race -timeout 20m ./cmd/... ./internal/...
	check "web tests" make test-web
	check "release and installer tests" make test-release
	check "build" make build
	check "govulncheck" go run "golang.org/x/vuln/cmd/govulncheck@$GOVULNCHECK_VERSION" ./cmd/... ./internal/...
	if [ -n "$(git status --porcelain)" ] && [ "$DRY_RUN" = 0 ]; then
		git status --short
		die "The checks changed files in the tree."
	fi
fi

# --- Publish ---------------------------------------------------------------

echo
echo "📄 Notes for $TAG:"
sed 's/^/   /' "$WORK/notes.md"

if [ "$DRY_RUN" = 1 ]; then
	if [ "$TYPE" = stable ]; then
		echo "📄 Entry for CHANGELOG.md:"
		sed 's/^/   /' "$WORK/entry.md"
	fi
	echo "📦 A real run would then:"
	echo "   git commit -m 'release: $TITLE'"
	echo "   git tag $TAG"
	echo "   git push origin $RELEASE_BRANCH && git push origin $TAG"
	echo "   remove $NOTES_FILE from the branch and push"
	echo "🧪 Dry run complete: nothing was changed."
	exit 0
fi

if [ "$TYPE" = stable ]; then
	echo "   $TAG becomes the latest version for every new installation."
	if [ "$ASSUME_YES" = 0 ]; then
		read -r -p "   Continue? (y/N) " answer || answer=""
		[[ "$answer" =~ ^[yY]([eE][sS])?$ ]] || die "Cancelled. Nothing was changed."
	fi
	cp "$WORK/changelog.md" CHANGELOG.md
	git add CHANGELOG.md
fi
cp "$WORK/notes.md" "$NOTES_FILE"
git add "$NOTES_FILE"
# Notes written by hand may already be committed.
git diff --cached --quiet || git commit --quiet -m "release: $TITLE"
git tag "$TAG"

echo "📤 Pushing..."
# The tag goes last: it is what gets published, so the branch has to hold it first.
git push origin "$RELEASE_BRANCH" ||
	die "The branch was not pushed and nothing is published. Delete the local tag with 'git tag -d $TAG' before trying again."
git push origin "refs/tags/$TAG" ||
	die "The tag was not pushed and nothing is published. Try again with 'git push origin $TAG'."

# The tag keeps the notes; the branch does not collect one file per release.
git rm --quiet "$NOTES_FILE"
git commit --quiet -m "chore(release): remove the notes of $TAG [skip ci]"
git push origin "$RELEASE_BRANCH" ||
	die "$TAG is being published, but the last commit was not pushed. Run 'git push origin $RELEASE_BRANCH'."

echo "✅ $TAG pushed. GitHub builds, signs and publishes it now."
