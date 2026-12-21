# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Clipiary is a macOS clipboard manager with an opt-in global copy-on-select mode: a menu bar (accessory) app for
macOS 14+ on Apple silicon. Since 2.0 it is Go + Wails v3 (plain `go build` + Vite; no `wails3` CLI, no generated
bindings) with a React 19 + TypeScript + Tailwind 4 + zustand frontend in `frontend/`; the native macOS parts are
cgo/Objective-C in `internal/macos`.

- `docs/v2/Development.md`: the layout, commands, data directories, signing, releases and the v1 → v2 handoff.
- `docs/v2/Spec.md`: the behavior (kept from v1, the Swift app up to 1.11.x; its source is at the tag `v1.11.0`).
- `docs/v2/Plan.md`: what was done and what's left.
- `THEMES.md`: the theme format.

## Commands

| | |
|---|---|
| `make build` / `make app` | the binary / `bin/Clipiary.app` |
| `make run` | the bundle in this terminal |
| `make headless` + `make dev` | the backend over WebSocket and Vite: the panel in a browser |
| `make test` | gofmt, go vet, Go tests (race), tsc, vitest |
| `make e2e` | Playwright against the headless backend |
| `make release BUMP=patch\|minor\|major` | stamps CHANGELOG.md and tags (RC=1 a candidate, DRY=1 only shows) |

Running them:

- Run each of these as a command of its own: no `&&`, `;`, pipes (`| grep`, `| tail`) or `cd …` before it. The
  permission rules match the whole command, and a compound command needs every part allowed, so it prompts.
- `make e2e` (optionally `make e2e GREP='…'`, `make e2e FAILED=1`, `make e2e ARGS='…'`): runs outside the sandbox by
  itself (Chromium needs Mach ports). Don't set `dangerouslyDisableSandbox`.
- `scripts/smoke.sh [seconds] [-- app flags]`: starts the built `bin/Clipiary.app` against a temp data directory and
  prints its log. WebKit doesn't load inside the sandbox, so run it with `dangerouslyDisableSandbox: true` (the
  permission rules allow that for this command). Run `make app` before it, as a command of its own.
- `pgrep -fl Clipiary`: the sandbox hides processes it didn't start; this one is allowed outside it.
- Everything else (`make test`, `make app`, `go test`, `tsc`, `vitest`) runs inside the sandbox; Go needs
  `. .cache/env.sh` first when called directly.
- Commits are signed with a key that needs a passphrase: leave committing to the user.

## Changelog

When adding a new user-facing feature or fixing a user-facing bug, add an entry to `CHANGELOG.md` under
`## [Unreleased]`. Use `### Added` for new features, `### Fixed` for bug fixes, `### Changed` for behavior changes,
`### Removed` for removals. Internal changes (tests, refactoring, CI, tooling) do not need entries.
