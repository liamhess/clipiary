#!/bin/bash
# The v1 → v2 handoff on this Mac, before publishing it (docs/v2/Development.md, "Trying the handoff"):
# builds 2.0.0 as v1's Sparkle will get it (this .env's signing identity, v1's SUPublicEDKey in it),
# signs it with Sparkle's sign_update (a v1 build leaves it in .build/, else SIGN_UPDATE; the key: Sparkle's
# in the login keychain, or SPARKLE_PRIVATE_KEY), writes an appcast pointing at a local server and serves it.
# Then a v1 (commit 42aa1c6) built with CLIPIARY_APPCAST_URL=http://127.0.0.1:8765/appcast.xml and the same
# signing identity can update itself to it ("Check for Updates…").
set -euo pipefail
cd "$(dirname "$0")/.."
port=${PORT:-8765}
version=${VERSION:-2.0.0}
sign_update=${SIGN_UPDATE:-.build/artifacts/sparkle/Sparkle/bin/sign_update}
[[ -x $sign_update ]] || { echo "handoff-test: $sign_update is missing (swift build in a v1 checkout leaves it in its .build/: SIGN_UPDATE=…)" >&2; exit 1; }
pub=$(. ./.env 2>/dev/null; echo "${CLIPIARY_SPARKLE_PUBLIC_KEY:-}")
[[ -n $pub ]] || { echo "handoff-test: CLIPIARY_SPARKLE_PUBLIC_KEY isn't in .env" >&2; exit 1; }

make dist VERSION="$version" SPARKLE_PUBLIC_KEY="$pub"
zip=bin/Clipiary-$version-macos-arm64.zip
dir=$(mktemp -d "${TMPDIR:-/tmp}/clipiary-handoff.XXXXXX")
cp "$zip" "$dir/"
if [[ -n ${SPARKLE_PRIVATE_KEY:-} ]]; then
  out=$(printf '%s' "$SPARKLE_PRIVATE_KEY" | "$sign_update" "$zip" --ed-key-file -)
else
  out=$("$sign_update" "$zip")
fi
sig=$(sed -E 's/.*sparkle:edSignature="([^"]+)".*/\1/' <<<"$out")
printf '### Changed\n- Clipiary 2 (a local handoff test)\n' > "$dir/notes.md"
go run ./internal/update/cmd/appcast -zip "$zip" -version "$version" -signature "$sig" -public-key "$pub" \
  -notes "$dir/notes.md" -url "http://127.0.0.1:$port/$(basename "$zip")" -out "$dir/appcast.xml"
echo "handoff-test: serving $dir on http://127.0.0.1:$port/ (Ctrl-C ends it)"
cd "$dir" && exec python3 -m http.server "$port" --bind 127.0.0.1
