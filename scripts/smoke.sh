#!/bin/bash
# Starts the built bin/Clipiary.app for a few seconds against a throwaway data directory, then
# stops it and prints its log (without the asset server's lines). For checking that it starts,
# imports, and doesn't crash; needs to run outside the sandbox (WebKit).
#
#   scripts/smoke.sh [seconds] [--toggle | --hotkey] [-- app flags…]     e.g. scripts/smoke.sh 5 -- -v1 testdata/v1
#
# --hotkey: halfway, the open hotkey's handler runs as if it was pressed, with the same log.
# --toggle: halfway, launches Clipiary a second time, which toggles the running one's panel (no keys
# pressed), with CLIPIARY_DEBUG's log of why the panel shows and hides.
#
# Data goes to a fresh temp directory (printed); -v1 defaults to an empty one unless given,
# so the real v1 data is only read when asked for with -v1.
set -eu
cd "$(dirname "$0")/.."
secs=${1:-5}
shift || true
toggle=
if [[ ${1:-} == --toggle ]]; then
  toggle=1
  export CLIPIARY_DEBUG=1
  shift
elif [[ ${1:-} == --hotkey ]]; then
  # the open hotkey's handler runs halfway (as if pressed), with the debug log
  export CLIPIARY_DEBUG=1 CLIPIARY_DEBUG_HOTKEY=$((secs / 2))
  shift
fi
[[ ${1:-} == -- ]] && shift
app=bin/Clipiary.app/Contents/MacOS/Clipiary
[[ -x $app ]] || { echo "smoke: $app missing (make app)" >&2; exit 1; }
dir=$(mktemp -d "${TMPDIR:-/tmp}/clipiary-smoke.XXXXXX")
args=(-data "$dir/v2")
[[ " $* " == *" -v1 "* ]] || args+=(-v1 "$dir/no-v1")
"$app" "${args[@]}" "$@" >"$dir/log" 2>&1 &
pid=$!
if [[ -n $toggle ]]; then
  sleep "$((secs / 2))"
  echo "smoke: launching again (toggles the panel)"
  "$app" "${args[@]}" "$@" >>"$dir/log" 2>&1 || true
  sleep "$((secs - secs / 2))"
else
  sleep "$secs"
fi
if kill -0 "$pid" 2>/dev/null; then
  echo "smoke: running after ${secs}s"
  kill "$pid"
  wait "$pid" 2>/dev/null || true
else
  wait "$pid" && code=0 || code=$?
  echo "smoke: exited early (status $code)"
fi
grep -v 'AssetFileServerFS' "$dir/log" || true
echo "smoke: data in $dir"
