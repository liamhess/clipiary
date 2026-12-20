# Clipiary v2 — Development

Go + Wails v3 (plain `go build` + Vite; no `wails3` CLI, no generated bindings) and React 19 + TypeScript +
Tailwind 4 + zustand in `frontend/`. The layout:

- `main.go`: the Wails app (accessory, single instance), the panel window, the status item handlers; `-headless`.
- `internal/app`: the object bound to the frontend (`App`; every exported method is callable by name) and the
  panel controller (`Panel`: when the panel shows and hides).
- `internal/macos`: AppKit glue in Objective-C (`macos_darwin.m`): status item, panel placement and focus loss,
  handing the focus back. Its functions are safe from any goroutine; its callbacks arrive on goroutines.
- `internal/settings`: preferences (`settings.json`, v1's UserDefaults names).
- `internal/update`: the updater (from kubewing), plus a check that a new bundle is signed like the running one.
- `internal/bridge`: dispatch by method name and the WebSocket hub of the headless backend.
- `frontend/src/transport`: Wails IPC in the app, WebSocket in the browser; `api.ts` types the calls.

## Commands

| | |
|---|---|
| `make build` / `make app` | the binary / `bin/Clipiary.app` (signed with `.env`'s `CLIPIARY_CODESIGN_IDENTITY`, else ad hoc) |
| `make run` | the bundle in this terminal (quit the installed Clipiary first) |
| `make try-update` | the update UI against `testdata/releases.json`, installs pretended |
| `make headless` + `make dev` | the backend over WebSocket and Vite: the panel in a browser |
| `make test` | gofmt, go vet, Go tests (race), tsc, vitest |
| `make e2e` | Playwright against the headless backend; outside the sandbox (Chromium needs Mach ports) |

Run the app with `-data <dir>` to keep it away from `~/Library/Application Support/Clipiary`.

## Toolchain caches

Everything lives in `.cache/` (see the Makefile's exports). Without network, the caches can come from kubewing's:

```sh
. .cache/env.sh                     # GOPROXY=file://…kubewing…/cache/download
/bin/cp -c -R ../kubewing/.cache/npm .cache/npm
/bin/cp -c -R ../kubewing/.cache/ms-playwright .cache/ms-playwright
(cd frontend && npm install --offline)
```

Unpacking Wails' module needs to run outside the sandbox once: it ships `.vscode/` folders, which the sandbox
doesn't let anything write.

## Signing

- Releases are signed with the self-signed "Clipiary Release Signing" certificate (v1's; the p12 is the
  `CLIPIARY_CODESIGN_P12_BASE64` secret) and hardened runtime (`CODESIGN_FLAGS=--options runtime`). v1 1.11.0's
  designated requirement is that certificate's leaf hash: Sparkle's handoff to 2.0.0, the TCC grants
  (Accessibility, Input Monitoring), and v2's own updater all depend on keeping it.
- Local builds use `.env`'s identity, so a dev build has a TCC entry of its own.
- The updater's ed25519 key: `go run ./internal/update/cmd/releasesign -keygen`; the public half goes in
  `build/release-key.pub`, the private one in the `CLIPIARY_SIGNING_KEY` secret.
