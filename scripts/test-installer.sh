#!/bin/bash
# Runs install.sh for real: a new server, the same version again, a server left by
# the previous installer, a tampered release and the removal.
#
#   sudo scripts/test-installer.sh <directory>
#
# The directory holds two builds named after their versions, v0.1.0-beta.5 and
# v0.1.0-beta.6. This installs and removes a system service, so it only runs on a
# machine that says it can be thrown away.
set -euo pipefail

[ "${CI:-}" = true ] || [ "${DISPOSABLE_MACHINE:-}" = yes ] || { echo "Only on a disposable machine." >&2; exit 1; }
[ "$(id -u)" -eq 0 ] || { echo "Run as root." >&2; exit 1; }
[ ! -e /opt/audiofonyx ] && [ ! -e /var/lib/audiofonyx ] || { echo "Audiofonyx is already here." >&2; exit 1; }

REPO=$(cd "$(dirname "$0")/.." && pwd)
BUILDS=$(cd "$1" && pwd)
WORK=$(mktemp -d)
chmod 755 "$WORK"
ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
UNIT=/etc/systemd/system/audiofonyx.service
OLD=v0.1.0-beta.5
NEW=v0.1.0-beta.6
ACCOUNT='{"username":"tester","password":"synthetic-password-1"}'

die() { echo "FAIL: $1" >&2; tail -30 "$WORK/out" >&2; exit 1; }
pass() { echo "ok: $1"; }

# Releases signed with a key made here, and a curl that serves them.
openssl genpkey -algorithm Ed25519 -out "$WORK/key.pem" 2>/dev/null
PUBLIC=$(openssl pkey -in "$WORK/key.pem" -pubout -outform DER | tail -c 32 | base64)
sed "/^RELEASE_KEYS=(/,/^)/s#^    .*#    \"$PUBLIC\"#" "$REPO/install.sh" > "$WORK/install.sh"
for tag in $OLD $NEW; do
    mkdir -p "$WORK/www/$tag" "$WORK/files"
    install -m 755 "$BUILDS/$tag" "$WORK/files/audiofonyx"
    archive="audiofonyx-linux-$ARCH.tar.gz"
    tar -C "$WORK/files" -czf "$WORK/www/$tag/$archive" audiofonyx
    printf '{\n  "schema": 1,\n  "version": "%s",\n  "channel": "beta",\n  "assets": {\n    "%s": {\n      "sha256": "%s",\n      "size": %s\n    }\n  }\n}\n' \
        "$tag" "$archive" "$(sha256sum "$WORK/www/$tag/$archive" | cut -d' ' -f1)" "$(stat -c %s "$WORK/www/$tag/$archive")" > "$WORK/www/$tag/audiofonyx-release.json"
    openssl pkeyutl -sign -rawin -inkey "$WORK/key.pem" -in "$WORK/www/$tag/audiofonyx-release.json" -out "$WORK/www/$tag/audiofonyx-release.json.sig"
done
mkdir "$WORK/bin"
cat > "$WORK/bin/curl" <<CURL
#!/bin/bash
source=""
for argument; do case \$argument in
    https://api.github.com/repos/kiwinh0/*) exec cat "$WORK/list" ;;
    https://github.com/kiwinh0/audiofonyx/releases/download/*) source="$WORK/www/\${argument#*download/}" ;;
esac; done
[ -n "\$source" ] || exec $(command -v curl) "\$@"
while [ \$# -gt 0 ]; do [ "\$1" != -o ] || exec cp "\$source" "\$2"; shift; done
CURL
chmod 755 "$WORK/bin/curl"

publish() { printf '[{"tag_name": "%s"}]\n' "$1" > "$WORK/list"; }
# In a session of its own there is no terminal, so every answer is the default.
run() { PATH="$WORK/bin:$PATH" setsid -w bash "$WORK/install.sh" "$@" > "$WORK/out" 2>&1 < /dev/null; }
request() { curl -s -o /dev/null -w '%{http_code}' -H 'Content-Type: application/json' -d "$ACCOUNT" "$@"; }
serves() { curl -fsS "http://127.0.0.1:$1/api/v1/system/info" | grep -qF "\"version\":\"$2\""; }

publish $OLD
run || die "new installation"
serves 8080 $OLD || die "the new server does not answer"
grep -qE 'http://[0-9.]+:8080.{0,8}$' "$WORK/out" || die "the address is not a plain one"
[ "$(request http://127.0.0.1:8080/api/v1/auth/setup)" = 201 ] || die "the first administrator needs something else"
[ "$(request -H 'Host: audio.example.net' -H 'Origin: https://audio.example.net' -H 'Sec-Fetch-Site: same-origin' \
    -H 'X-Forwarded-Proto: https' http://127.0.0.1:8080/api/v1/auth/login)" = 200 ] || die "login through a tunnel"
pass "new installation"

run || die "same version"
grep -q 'Nothing to do' "$WORK/out" || die "the same version was installed again"
pass "same version"

# What somebody changed in the unit by hand.
sed -i 's/^Environment="AUDIOFONYX_HTTP_ADDR=.*/Environment=AUDIOFONYX_HTTP_ADDR=127.0.0.1:8085/' "$UNIT"
sed -i '/^ExecStart=/a Environment="AUDIOFONYX_LOG_LEVEL=debug"\nEnvironment=EXAMPLE_PRICE=$5' "$UNIT"
run --reinstall || die "changed unit"
serves 8085 $OLD || die "the port of a changed unit was not kept"
grep -qF 'AUDIOFONYX_HTTP_ADDR=127.0.0.1:8085' "$UNIT" || die "the listen address was not kept"
grep -q 'http://127.0.0.1:8085' "$WORK/out" || die "the address shown is not the one in use"
[ "$(grep -cxF -e 'Environment="AUDIOFONYX_LOG_LEVEL=debug"' -e 'Environment=EXAMPLE_PRICE=$5' "$UNIT")" = 2 ] || die "an added variable was lost"
before=$(cat "$UNIT")
run --reinstall || die "changed unit, again"
[ "$(cat "$UNIT")" = "$before" ] || die "installing again changed the unit"
pass "changed unit"

# The layout of the previous installer, on another port and behind a proxy.
systemctl stop audiofonyx
former=/opt/audiofonyx/native/generation-0123456789abcdef
install -d -o audiofonyx -g audiofonyx -m 700 /opt/audiofonyx/native "$former"
mv /opt/audiofonyx/audiofonyx "$former/audiofonyx"
echo '{"schema": 1, "active": "generation-0123456789abcdef"}' > /opt/audiofonyx/native/active.json
echo '{"port": 8090, "origin": "https://audio.example.net", "peer": "192.0.2.7"}' > /opt/audiofonyx/service.json
chown audiofonyx:audiofonyx /opt/audiofonyx/native/active.json
printf '[Service]\nUser=audiofonyx\nExecStart=/usr/bin/python3 -I /opt/audiofonyx/launcher.pyz --prefix /opt/audiofonyx/native serve --port 8090 --listen-lan\n' > "$UNIT"
systemctl daemon-reload
publish $NEW
install -o audiofonyx -g audiofonyx /dev/null "$former/.native-update-journal.json"
if run; then die "an unfinished update was replaced"; fi
grep -q launcher.pyz "$UNIT" || die "an unfinished update changed the service"
rm "$former/.native-update-journal.json"
run || die "previous layout"
serves 8090 $NEW || die "the previous port was not kept"
grep -q 'AUDIOFONYX_TRUST_PROXY=true' "$UNIT" || die "the previous proxy was not kept"
[ "$(request http://127.0.0.1:8090/api/v1/auth/login)" = 200 ] || die "the previous account was not kept"
ls /var/lib/audiofonyx/data/audiofonyx.db.backup-* >/dev/null || die "the database was not copied"
pass "previous layout"

publish $OLD
if run; then die "an older version was installed"; fi
publish $NEW
cp "$WORK/www/$NEW/audiofonyx-release.json" "$WORK/good.json"
echo >> "$WORK/www/$NEW/audiofonyx-release.json"
if run --reinstall; then die "a changed manifest was accepted"; fi
grep -q 'signature does not match' "$WORK/out" || die "a changed manifest failed for another reason"
cp "$WORK/good.json" "$WORK/www/$NEW/audiofonyx-release.json"
echo >> "$WORK/www/$NEW/audiofonyx-linux-$ARCH.tar.gz"
if run --reinstall; then die "a changed archive was accepted"; fi
grep -q 'Checksum mismatch' "$WORK/out" || die "a changed archive failed for another reason"
serves 8090 $NEW || die "a refused release touched the service"
pass "refused releases"

if run --uninstall --purge; then die "the data was erased without a confirmation"; fi
run --uninstall || die "removal"
[ ! -e /opt/audiofonyx ] && [ ! -e "$UNIT" ] && [ -f /var/lib/audiofonyx/data/audiofonyx.db ] || die "removal left the wrong things"
pass "removal"
