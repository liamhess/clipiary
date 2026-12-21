# Clipiary v2 — Plan

Rewrite from Swift to the kubewing stack: Go + Wails v3 (plain `go build` + Vite, no wails3 CLI), React 19 + TS +
Vite + Tailwind 4 + zustand, vitest, Playwright against a headless Go backend over WebSocket. Native macOS parts as
inline cgo/Objective-C in Go files (`*_darwin.go` + `*_other.go` stubs). The feature target is `docs/v2/Spec.md`.

Decisions: arm64 only · fix v1's obvious bugs (marked in the spec) · v2 uses its own files and imports v1 data once ·
the Theme Builder is removed; v1's themes stay as files ("Mine" the default; Spec.md §14).

## Phases

1. ✅ **Skeleton** (CI and the release pipeline moved to phase 8): Go module, Makefile (tag version, ldflags, `MACOS_MIN := 14.0`), `build/darwin/Info.plist`
   (`LSUIElement`, bundle ID `dev.liamhess.clipiary`), status item, borderless floating panel window, transport
   (Wails `Call.ByName` + WebSocket/headless), settings storage, updater (`internal/update` from kubewing, adapted), CI.
2. ✅ **Capture & history** (the list shows basic rows; phase 3 completes them): pasteboard poll + types (cgo), history store (dedup, limit, images, debounced atomic writes,
   flush on quit), first-launch import of v1 history/config/UserDefaults.
3. ✅ **Panel UI**: list, rows, search + highlighting, keyboard navigation, preview (a window of its own beside the
   panel, as v1's popover), footer, empty states, Mine skin; also in-panel paste-back (Return, double click, ⇧↩).
4. ✅ **Favorites**: tabs, picker, separators, drag reorder, seeded config entries, row and keyboard (⌘↩) context menus.
5. ✅ **Copy-on-select**: AX observer + selection reader, Electron activation, Anki fallback, event tap, smart paste,
   paste counting, permissions UI.
6. ✅ **Hotkeys & Markdown**: Carbon hotkeys (open, quick, global alt, per item), v1's HTML/RTF → Markdown serializer.
7. ✅ **Settings UI** (its own window, v1's cards and texts) and cheatsheet.
8. ✅ **Release pipeline and handoff** (prepared: release.yml, release.sh, the appcast tool, docs); the release itself
   and the steps below are left.

## v1 → v2 handoff

v1 updates through Sparkle from `appcast.xml` on `main` (raw.githubusercontent.com). So:

- 2.0.0 is published like a v2 release **and** added to `appcast.xml` once, with:
  - an EdDSA `edSignature` made with the existing `SPARKLE_PRIVATE_KEY` (Sparkle's `sign_update`),
  - `sparkle:hardwareRequirements="arm64"`, so Intel Macs stay on 1.11,
  - `sparkle:minimumSystemVersion` 14.0.
- The 2.0.0 bundle keeps bundle ID `dev.liamhess.clipiary`, a higher `CFBundleVersion`, and the same signing identity as
  v1 ("Clipiary Release Signing", p12 from the existing secrets). Sparkle checks it, and keeping it preserves the
  Accessibility and Input Monitoring grants.
- After that, `appcast.xml` is frozen at 2.0.0. Users still on v1 land on 2.0.0, which then self-updates via
  `releases.json`.
- Before publishing: test the real path locally (`scripts/handoff-test.sh`, docs/v2/Development.md "Trying the
  handoff"). Check the TCC grants survive and v1 data is imported.

## Left before 2.0.0

- ✅ `go run ./internal/update/cmd/releasesign -keygen`: the secret `CLIPIARY_SIGNING_KEY`, `build/release-key.pub`.
- ✅ The local handoff test.
- ✅ Remove v1's Swift code and tooling (Sources/, Tests/, Package.*, tools/, Resources/, the old DEVELOPMENT.md)
  and the Swift parts of CLAUDE.md; `appcast.xml` and THEMES.md stay.
- Merge v2 into main; a release candidate (`make release BUMP=major RC=1`), then `make release BUMP=major`.

## Open

- Visual reference: a screenshot of v1 with the "Mine" skin → `docs/v2/mine-reference.png`.
- Launch at login (not in v1): optional, `SMAppService`.
