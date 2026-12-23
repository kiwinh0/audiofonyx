#!/bin/bash
# Audiofonyx installer: installs, updates, repairs or removes the Linux service.
#
#   curl -fsSL https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh | sudo bash

# Everything is in functions called from the last line, so a download that was
# cut short does nothing.
set -e

GREEN='\033[1;32m'
RED='\033[1;31m'
BLUE='\033[1;34m'
CYAN='\033[0;36m'
GRAY='\033[0;90m'
BOLD='\033[1m'
NC='\033[0m'

# The public keys a release may be signed with. Append, never replace: a release
# signed with an earlier key has to stay verifiable.
RELEASE_KEYS=(
    "lqgMw15gnzgIg7IddEMqEA65Qm5Tliq/0B7BWZAuRvc="
)

SCRIPT_URL="https://raw.githubusercontent.com/kiwinh0/audiofonyx/main/install.sh"
RELEASES_API="https://api.github.com/repos/kiwinh0/audiofonyx/releases"
RELEASES_URL="https://github.com/kiwinh0/audiofonyx/releases/download"
MANIFEST="audiofonyx-release.json"

SERVICE_USER="audiofonyx"
INSTALL_DIR="/opt/audiofonyx"
BINARY="$INSTALL_DIR/audiofonyx"
HOME_DIR="/var/lib/audiofonyx"
DATA_DIR="$HOME_DIR/data"
SERVICE_FILE="/etc/systemd/system/audiofonyx.service"

LISTEN_HOST=0.0.0.0
PORT=8080
TRUST_PROXY=false
TRUST_PROXY_HOPS=1
IS_UPDATE=false
IS_FORMER=false
INSTALLED_VERSION=""
EXTRA_ENVIRONMENT=""
UNINSTALL=no
PURGE=no
REINSTALL=no

status_msg() { echo -e "${BLUE}  • ${NC}$1"; }
success_msg() { echo -e "${GREEN}  ✓ ${NC}$1"; }
detail_msg() { echo -e "${GRAY}    $1${NC}"; }
fail() { echo -e "${RED}  $1${NC}" >&2; exit 1; }

# Opened, not just looked for: /dev/tty can exist where there is no terminal.
has_terminal() { (exec 3< /dev/tty) 2>/dev/null; }
ask() {
    printf '  %s' "$1" > /dev/tty
    IFS= read -r ANSWER < /dev/tty || ANSWER=""
}

# The binary and the data belong to the service account, which could leave a link
# or a program of its own there. Whatever runs or reads them does it as that
# account, in a session of its own, so root never does.
as_service() { runuser -u "$SERVICE_USER" -- setsid -w env HOME="$HOME_DIR" "$@" </dev/null; }

usage() {
    echo "Usage: curl -fsSL $SCRIPT_URL | sudo bash -s -- [--reinstall] [--uninstall [--purge]]"
    echo "  --reinstall   install again even when this version is already the latest, to repair it"
    echo "  --uninstall   stop and remove Audiofonyx, keeping $HOME_DIR"
    echo "  --purge       with --uninstall, delete the data and the service account too"
}

banner() {
    echo -e "${BLUE}"
    cat <<'ART'
       _             _ _        __
      / \  _   _  __| (_) ___  / _| ___  _ __  _   ___  __
     / _ \| | | |/ _` | |/ _ \| |_ / _ \| '_ \| | | \ \/ /
    / ___ \ |_| | (_| | | (_) |  _| (_) | | | | |_| |>  <
   /_/   \_\__,_|\__,_|_|\___/|_|  \___/|_| |_|\__, /_/\_\
                                               |___/
ART
    echo -e "${NC}"
    echo -e "  Welcome to Audiofonyx. Let's get you started.\n"
}

uninstall() {
    # Confirmed before anything is touched.
    if [ "$PURGE" = yes ]; then
        has_terminal || fail "--purge needs a terminal to confirm on. Nothing has been removed."
        ask "Type DELETE to erase $HOME_DIR, with its database and downloads: "
        [ "$ANSWER" = DELETE ] || fail "Not confirmed. Nothing has been removed."
    fi
    status_msg "Stopping the service..."
    systemctl disable --now audiofonyx >/dev/null 2>&1 || true
    rm -f "$SERVICE_FILE"
    systemctl daemon-reload >/dev/null 2>&1 || true
    status_msg "Removing the program..."
    rm -rf --one-file-system "$INSTALL_DIR"
    if [ "$PURGE" = yes ]; then
        rm -rf --one-file-system "$HOME_DIR"
        userdel "$SERVICE_USER" >/dev/null 2>&1 || true
        success_msg "Removed, data and all."
    else
        success_msg "Removed. Your data is still in $HOME_DIR."
    fi
}

# With or without quotes, and the last one counts: whoever edits the unit may do either.
unit_value() { sed -nE "s/^Environment=\"?$1=([^\"]*)\"?\$/\1/p" "$SERVICE_FILE" | tail -1; }
# The variables that somebody added to the unit, which write_service puts back.
extra_environment() {
    grep '^Environment=' "$SERVICE_FILE" |
        grep -vE '^Environment="?(HOME|AUDIOFONYX_(HTTP_ADDR|DATA_DIR|TRUST_PROXY|TRUST_PROXY_HOPS|UPDATE_MODE|UPDATE_SELF|UPDATE_PUBLIC_KEY))=' || true
}

# Up to beta 5 a launcher ran the program from a folder per installation. The
# data stays where it is; only the way it is started changes.
detect_former() {
    local prefix generation file
    prefix=$(sed -n 's/^ExecStart=.*--prefix \([^ ]*\).*/\1/p' "$SERVICE_FILE")
    PORT=$(sed -n 's/^ExecStart=.*--port \([0-9]*\).*/\1/p' "$SERVICE_FILE")
    generation=$(as_service cat "$prefix/active.json" 2>/dev/null | grep -oE 'generation-[0-9a-f]{16}' | head -1) || true
    [ -n "$PORT" ] && [ -n "$generation" ] || fail "The existing installation could not be read. Nothing has been changed."
    [ "$prefix" = "$INSTALL_DIR/native" ] || DATA_DIR="$prefix/$generation/data"
    as_service test -f "$DATA_DIR/audiofonyx.db" || fail "The existing database was not found in $DATA_DIR. Nothing has been changed."
    # An update that was cut short has to be finished by the program that began it.
    for file in .native-update-journal.json .native-schema-maintenance.json .native-web-schema-v2.json; do
        if as_service test -e "$prefix/$generation/$file"; then
            fail "An earlier update is unfinished ($file). Start the service to let it finish, then run this again."
        fi
    done
    INSTALLED_VERSION=$(as_service "$prefix/$generation/audiofonyx" --version 2>/dev/null | awk '{print $2}') || true
    if grep -q '"origin": *"https' "$INSTALL_DIR/service.json" 2>/dev/null; then TRUST_PROXY=true; fi
    IS_FORMER=true
}

detect() {
    [ -f "$SERVICE_FILE" ] || return 0
    IS_UPDATE=true
    if grep -q '^ExecStart=.*launcher\.pyz' "$SERVICE_FILE"; then
        detect_former
    else
        local address hops data
        address=$(unit_value AUDIOFONYX_HTTP_ADDR)
        [ -z "$address" ] || { LISTEN_HOST=${address%:*}; PORT=${address##*:}; }
        [ "$(unit_value AUDIOFONYX_TRUST_PROXY)" != true ] || TRUST_PROXY=true
        hops=$(unit_value AUDIOFONYX_TRUST_PROXY_HOPS)
        [[ ! "$hops" =~ ^[1-9]$ ]] || TRUST_PROXY_HOPS=$hops
        data=$(unit_value AUDIOFONYX_DATA_DIR)
        [ -z "$data" ] || DATA_DIR=$data
        EXTRA_ENVIRONMENT=$(extra_environment)
        INSTALLED_VERSION=$(as_service "$BINARY" --version 2>/dev/null | awk '{print $2}') || true
    fi
    status_msg "Existing installation found (${BOLD}${INSTALLED_VERSION:-unknown version}${NC}) on port ${BOLD}${PORT}${NC}."
}

# Versions one per line, oldest first. "~" sorts before the end of the line, so a
# beta comes before the stable it leads to.
by_version() { sed 's/-beta\./~beta./' | sort -V | sed 's/~beta\./-beta./'; }

find_releases() {
    local list
    list=$(curl -fsSL --proto '=https' -m 30 "$RELEASES_API?per_page=100") || fail "Could not reach GitHub to look for versions."
    list=$(grep -oE '"tag_name": *"v[0-9]+\.[0-9]+\.[0-9]+(-beta\.[0-9]+)?"' <<< "$list" | cut -d'"' -f4) || true
    LATEST_STABLE=$(grep -v beta <<< "$list" | by_version | tail -1) || true
    LATEST_ANY=$(by_version <<< "$list" | tail -1)
    [ -n "$LATEST_ANY" ] || fail "No published version was found."
}

questions() {
    CHANNEL=stable
    if [ -z "$LATEST_STABLE" ] || [[ "$INSTALLED_VERSION" == *-beta.* ]]; then CHANNEL=beta; fi
    has_terminal || return 0
    if [ "$IS_UPDATE" = false ]; then
        while true; do
            ask "Desired Port [$PORT]: "
            [ -n "$ANSWER" ] || break
            if [[ "$ANSWER" =~ ^[1-9][0-9]{3,4}$ ]] && [ "$ANSWER" -ge 1024 ] && [ "$ANSWER" -le 65535 ]; then PORT=$ANSWER; break; fi
            detail_msg "Not a port from 1024 to 65535."
        done
    fi
    [ -n "$LATEST_STABLE" ] || detail_msg "There is no stable version yet."
    ask "Release Channel (stable/beta) [$CHANNEL]: "
    case "$ANSWER" in stable|beta) CHANNEL=$ANSWER ;; esac

    # Proxies and tunnels both, by name: somebody behind a tunnel reads "reverse
    # proxy" and answers no.
    detail_msg "Opened through another server first? A reverse proxy (Nginx, Nginx Proxy Manager,"
    detail_msg "Caddy, Traefik) or a tunnel (Pangolin, Cloudflare Tunnel). Answer yes and each visitor"
    detail_msg "is seen at their own address; answer no and every visitor looks like that server."
    ask "Behind a reverse proxy or a tunnel? (yes/no) [$([ "$TRUST_PROXY" = true ] && echo yes || echo no)]: "
    case "$ANSWER" in
        yes|y|Yes|Y) TRUST_PROXY=true ;;
        no|n|No|N) TRUST_PROXY=false ;;
    esac
    if [ "$TRUST_PROXY" = true ]; then
        detail_msg "One unless two are chained, such as Cloudflare in front of Nginx Proxy Manager."
        ask "How many does a request pass through? [$TRUST_PROXY_HOPS]: "
        if [[ "$ANSWER" =~ ^[1-9]$ ]]; then
            TRUST_PROXY_HOPS=$ANSWER
        elif [ -n "$ANSWER" ]; then
            detail_msg "Not a number from 1 to 9; keeping $TRUST_PROXY_HOPS."
        fi
    fi
    echo ""
}

choose_release() {
    if [ "$CHANNEL" = beta ]; then RELEASE_TAG=$LATEST_ANY; else RELEASE_TAG=$LATEST_STABLE; fi
    [ -n "$RELEASE_TAG" ] || fail "There is no stable version yet. Run this again and choose beta."
    if [ "$INSTALLED_VERSION" = "$RELEASE_TAG" ] && [ "$REINSTALL" != yes ] && [ "$IS_FORMER" = false ]; then
        success_msg "You already have the latest $CHANNEL version (${RELEASE_TAG}). Nothing to do."
        echo ""
        echo -e "  ${GRAY}To install it again, to repair it or to apply other answers, run:${NC}"
        echo -e "    ${CYAN}curl -fsSL $SCRIPT_URL | sudo bash -s -- --reinstall${NC}"
        exit 0
    fi
    # An older program may not understand a database that a newer one has changed.
    if [[ "$INSTALLED_VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-beta\.[0-9]+)?$ ]] && [ "$INSTALLED_VERSION" != "$RELEASE_TAG" ] &&
        [ "$(printf '%s\n' "$INSTALLED_VERSION" "$RELEASE_TAG" | by_version | tail -1)" = "$INSTALLED_VERSION" ]; then
        fail "The installed version ($INSTALLED_VERSION) is newer than $RELEASE_TAG. Nothing has been changed."
    fi
    if [ -z "$INSTALLED_VERSION" ]; then
        status_msg "Installing $CHANNEL: $RELEASE_TAG"
    elif [ "$INSTALLED_VERSION" = "$RELEASE_TAG" ]; then
        status_msg "Reinstalling $RELEASE_TAG..."
    else
        status_msg "Updating $INSTALLED_VERSION → $RELEASE_TAG..."
    fi
}

check_system() {
    status_msg "Checking system compatibility..."
    case "$(uname -m)" in
        x86_64) ARCH=amd64 ;;
        aarch64|arm64) ARCH=arm64 ;;
        *) fail "Sorry, your architecture ($(uname -m)) is not supported yet." ;;
    esac
    systemctl show --property=Version >/dev/null 2>&1 || fail "systemd is required to run the service."
    local tool
    for tool in curl openssl tar sha256sum runuser useradd; do
        command -v "$tool" >/dev/null || fail "$tool is required. Install it and run this again."
    done
    # Older versions cannot verify this kind of signature, and say it is bad.
    [ "$(openssl version | sed -nE 's/^OpenSSL ([0-9]+).*/\1/p')" -ge 3 ] 2>/dev/null ||
        fail "openssl 3.0 or newer is required to verify the signature."
}

# Reported, not killed: whoever runs this knows what runs on their machine.
check_port() {
    [ "$IS_UPDATE" = false ] || return 0
    command -v ss >/dev/null || return 0
    if [ -n "$(ss -Hltn "sport = :$PORT" 2>/dev/null)" ]; then
        fail "Port $PORT is already in use. Free it or choose another one. Nothing has been changed."
    fi
}

install_ffmpeg() {
    if command -v ffmpeg >/dev/null && command -v ffprobe >/dev/null; then return 0; fi
    status_msg "Installing FFmpeg..."
    command -v apt-get >/dev/null || fail "Install FFmpeg with your package manager and run this again."
    { apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ffmpeg; } >/dev/null 2>&1 ||
        fail "FFmpeg could not be installed. Install it and run this again."
}

# What is downloaded is checked and then run, so it is kept where only root can
# write; and not in /tmp, where some servers forbid running anything.
download() {
    WORK_DIR=$(mktemp -d /opt/.audiofonyx-install-XXXXXX)
    trap 'rm -rf --one-file-system -- "$WORK_DIR"' EXIT
    local archive="audiofonyx-linux-$ARCH.tar.gz" file key expected verified=false
    status_msg "Downloading..."
    for file in "$MANIFEST" "$MANIFEST.sig" "$archive"; do
        curl -fsSL --proto '=https' -o "$WORK_DIR/$file" "$RELEASES_URL/$RELEASE_TAG/$file" || fail "Could not download $file."
    done

    status_msg "Verifying signature..."
    for key in "${RELEASE_KEYS[@]}"; do
        # A fixed prefix turns the 32 bytes of the key into the form openssl reads.
        printf '%s' "MCowBQYDK2VwAyEA$key" | base64 -d > "$WORK_DIR/key.der"
        if openssl pkeyutl -verify -pubin -keyform DER -inkey "$WORK_DIR/key.der" -rawin \
            -in "$WORK_DIR/$MANIFEST" -sigfile "$WORK_DIR/$MANIFEST.sig" >/dev/null 2>&1; then
            verified=true
            break
        fi
    done
    [ "$verified" = true ] || fail "The signature does not match any key this installer knows. Nothing has been changed."
    # Signed, and also the version asked for: an older one is signed too.
    tr -d ' \n' < "$WORK_DIR/$MANIFEST" > "$WORK_DIR/flat.json"
    grep -qF "\"version\":\"$RELEASE_TAG\"" "$WORK_DIR/flat.json" || fail "The signature is for another version. Nothing has been changed."
    success_msg "Signature verified."

    expected=$(grep -oE "\"$archive\":\{[^}]*\}" "$WORK_DIR/flat.json" | grep -oE '"sha256":"[0-9a-f]{64}"' | cut -d'"' -f4) || true
    [ -n "$expected" ] || fail "The release does not list $archive. Nothing has been changed."
    [ "$(sha256sum "$WORK_DIR/$archive" | cut -d' ' -f1)" = "$expected" ] || fail "Checksum mismatch. Nothing has been changed."
    success_msg "Checksum verified."
    tar -xzf "$WORK_DIR/$archive" -C "$WORK_DIR" --no-same-owner audiofonyx
    chmod 755 "$WORK_DIR" "$WORK_DIR/audiofonyx"
}

prepare_account() {
    if ! id "$SERVICE_USER" >/dev/null 2>&1; then
        useradd --system --user-group --home-dir "$HOME_DIR" --shell /usr/sbin/nologin "$SERVICE_USER"
    fi
    install -d -o "$SERVICE_USER" -g "$SERVICE_USER" -m 700 "$HOME_DIR"
    as_service mkdir -p -m 700 "$DATA_DIR"
    # The program replaces its own file when it is updated from the web page.
    install -d -o "$SERVICE_USER" -g "$SERVICE_USER" -m 755 "$INSTALL_DIR"
    # Run once here: better to find out before the service is stopped.
    [ "$(as_service "$WORK_DIR/audiofonyx" --version | awk '{print $2}')" = "$RELEASE_TAG" ] ||
        fail "The downloaded program does not run on this machine. Nothing has been changed."
}

# With the service stopped, because a file copied while it is written may not
# open. The newest three copies are kept.
copy_database() {
    local db="$DATA_DIR/audiofonyx.db" copy old
    as_service test -f "$db" || return 0
    copy="$db.backup-$(date +%Y%m%d-%H%M%S)"
    # What the last run did not write to the database is in the log beside it.
    if ! as_service cp "$db" "$copy" || { as_service test -f "$db-wal" && ! as_service cp "$db-wal" "$copy-wal"; }; then
        as_service rm -f "$copy" "$copy-wal"
        systemctl start audiofonyx >/dev/null 2>&1 || true
        fail "Could not copy the database. The installed version has not been changed."
    fi
    success_msg "Database copied to $(basename "$copy")"
    as_service find "$DATA_DIR" -maxdepth 1 -name 'audiofonyx.db.backup-[0-9]*' ! -name '*-wal' ! -name '*-shm' |
        sort -r | tail -n +4 | while IFS= read -r old; do as_service rm -f "$old" "$old-wal" "$old-shm" || true; done
}

write_service() {
    status_msg "Configuring system service..."
    cat > "$SERVICE_FILE" <<UNIT
[Unit]
Description=Audiofonyx music and podcast server
After=network-online.target
Wants=network-online.target

[Service]
Type=exec
User=$SERVICE_USER
Group=$SERVICE_USER
WorkingDirectory=$HOME_DIR
ExecStart=$BINARY
Restart=always
RestartSec=5
Environment="HOME=$HOME_DIR"
Environment="AUDIOFONYX_HTTP_ADDR=$LISTEN_HOST:$PORT"
Environment="AUDIOFONYX_DATA_DIR=$DATA_DIR"
Environment="AUDIOFONYX_TRUST_PROXY=$TRUST_PROXY"
Environment="AUDIOFONYX_TRUST_PROXY_HOPS=$TRUST_PROXY_HOPS"
Environment="AUDIOFONYX_UPDATE_MODE=native"
Environment="AUDIOFONYX_UPDATE_SELF=1"
Environment="AUDIOFONYX_UPDATE_PUBLIC_KEY=$(printf '%s' "${RELEASE_KEYS[-1]}" | base64 -d | od -An -v -tx1 | tr -d ' \n')"
$EXTRA_ENVIRONMENT

# Security Hardening
ProtectSystem=full
PrivateTmp=true
NoNewPrivileges=true
UMask=0077

[Install]
WantedBy=multi-user.target
UNIT
    systemctl daemon-reload
}

# Where the server answers: the given address when it listens on all of them.
address_or() { case "$LISTEN_HOST" in ""|0.0.0.0|"[::]") echo "$1" ;; *) echo "$LISTEN_HOST" ;; esac; }

start_service() {
    status_msg "Starting Audiofonyx..."
    systemctl enable audiofonyx >/dev/null 2>&1
    systemctl restart audiofonyx || true
    local attempt host
    host=$(address_or 127.0.0.1)
    for attempt in $(seq 60); do
        if curl -fsS -m 2 "http://$host:$PORT/api/v1/system/info" 2>/dev/null | grep -qF "\"version\":\"$RELEASE_TAG\""; then return 0; fi
        sleep 1
    done
    echo -e "${RED}  Service failed to start.${NC}"
    echo -e "${GRAY}  Last 50 log lines:${NC}"
    journalctl -u audiofonyx -n 50 --no-pager
    exit 1
}

main() {
    local arg
    for arg in "$@"; do
        case "$arg" in
            --uninstall) UNINSTALL=yes ;;
            --purge) PURGE=yes ;;
            --reinstall) REINSTALL=yes ;;
            --help|-h) usage; exit 0 ;;
            *) fail "Unknown option: $arg" ;;
        esac
    done
    [ "$(id -u)" -eq 0 ] || fail "This script needs admin privileges. Please run it with sudo."
    if [ "$UNINSTALL" = yes ]; then uninstall; exit 0; fi

    cd /
    banner
    check_system
    detect
    find_releases
    questions
    choose_release
    check_port
    install_ffmpeg
    download
    prepare_account

    if [ "$IS_UPDATE" = true ]; then
        status_msg "Stopping the service..."
        systemctl stop audiofonyx || fail "Could not stop the service. The installed version has not been changed."
    fi
    copy_database
    # Renamed over the old one, so a link left there is replaced, not followed.
    install -o "$SERVICE_USER" -g "$SERVICE_USER" -m 755 "$WORK_DIR/audiofonyx" "$WORK_DIR/ready"
    mv -T "$WORK_DIR/ready" "$BINARY"
    status_msg "Installing media tools..."
    if as_service "$BINARY" --prepare-tools --data-dir "$DATA_DIR" >/dev/null 2>&1; then
        success_msg "yt-dlp, QuickJS-ng and FFmpeg ready."
    else
        detail_msg "They could not be installed now. You can do it later from Tools in the web page."
    fi
    write_service
    start_service

    echo ""
    success_msg "Installation complete!"
    echo ""
    echo -e "  🎵 Open Audiofonyx at: ${BLUE}${BOLD}http://$(address_or "$(hostname -I | awk '{print $1}')"):$PORT${NC}"
    echo ""
}

main "$@"
