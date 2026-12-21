#!/bin/sh
# Offline native installer for an independently verified local release.
set -eu
test "$(uname -s)" = Linux || { echo "Audiofonyx native installer requires Linux." >&2; exit 1; }
basedir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
case "${1-}" in
  serve|status) action=$1; shift ;;
  *) action=install ;;
esac
test -x /usr/bin/python3 || { echo "Install your distribution's Python 3 package first." >&2; exit 1; }
if [ -n "${AUDIOFONYX_INSTALL_PREFIX-}" ]; then
  exec /usr/bin/python3 "$basedir/scripts/native-install.py" --prefix "$AUDIOFONYX_INSTALL_PREFIX" "$action" "$@"
fi
exec /usr/bin/python3 "$basedir/scripts/native-install.py" "$action" "$@"
