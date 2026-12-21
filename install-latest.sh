#!/usr/bin/env bash
# Compatibility entry point for the earlier beta-only installer in a checkout.
set -euo pipefail
dir=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
exec bash "$dir/install.sh" --channel beta "$@"
