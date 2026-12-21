#!/usr/bin/env bash
# Run the Go API and the Vite dev server together. Vite proxies /api to Go.
set -euo pipefail

cd "$(dirname "$0")/.."

cleanup() {
	if [[ -n "${server_pid:-}" ]]; then
		kill "$server_pid" 2>/dev/null || true
		wait "$server_pid" 2>/dev/null || true
	fi
}
trap cleanup EXIT INT TERM

go run ./cmd/audiofonyx &
server_pid=$!

cd web
npm run dev
