#!/bin/bash
# Playwright's backends: one per worker ($1, default 1), each with a data directory of its own,
# on port 7788+i, checking for updates against testdata/releases.json as version 2.0.0.
set -eu
cd "$(dirname "$0")/../.."

workers=${1:-1}
umask 077
tmp=$(mktemp -d "${TMPDIR:-/tmp}/clipiary-e2e.XXXXXX")
pids=
cleanup() {
  for pid in $pids; do kill "$pid" 2>/dev/null || true; done
  for pid in $pids; do wait "$pid" 2>/dev/null || true; done
  rm -rf "$tmp"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# Make supplies the repo-local Go caches. Build first so the tracked process
# is the backend itself, not go run (which can leave its executable behind).
export GOPROXY=off
go build -o "$tmp/backend" .

for ((i = 0; i < workers; i++)); do
  dir="$tmp/$i"
  port=$((7788 + i))
  mkdir "$dir"
  "$tmp/backend" -headless "127.0.0.1:$port" -data "$dir" -v1 testdata/v1 -v1-defaults testdata/v1/defaults.json \
    -releases testdata/releases.json -releases-current 2.0.0 &
  pid=$!
  pids="$pids $pid"
  # Playwright polls only the last backend: wait for each earlier one here
  if ((i < workers - 1)); then
    until curl -sf "http://127.0.0.1:$port/healthz" >/dev/null; do
      kill -0 "$pid" 2>/dev/null || exit 1
      sleep 0.1
    done
  fi
done
wait
