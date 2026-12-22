#!/usr/bin/env bash
# Print the container image tags a version may take, one per line.
#
# Usage: git ls-remote --tags --refs origin 'v*' | scripts/release-image-tags.sh vX.Y.Z[-beta.N]
#
# `latest` and `beta` only go to the newest version of their kind, so running an
# old release again cannot take them back.

set -euo pipefail

version=$1
published=$(sed -n 's#.*refs/tags/##p')
grep -qxF -- "$version" <<<"$published" || {
	echo "$version is not a published tag" >&2
	exit 1
}

number='(0|[1-9][0-9]*)'
stable="^v$number\.$number\.$number"
case "$version" in
	*-beta.*) pattern="$stable-beta\.$number\$" moving=beta ;;
	*) pattern="$stable\$" moving=latest ;;
esac

echo "$version"
newest=$(grep -E "$pattern" <<<"$published" | sort -V | tail -n 1)
[ "$newest" != "$version" ] || echo "$moving"
