# Clipiary v2: Go + Wails v3 + React (see docs/v2/Plan.md).
# All toolchain caches live in .cache/ inside the repo (see .cache/env.sh).
# Go modules: `make deps` unpacks them; that needs to run outside the sandbox once (Wails' module ships
# .vscode/ folders, which the sandbox doesn't let anything write).
SHELL := /bin/bash
ROOT  := $(CURDIR)
export GOPATH     := $(ROOT)/.cache/gopath
export GOMODCACHE := $(ROOT)/.cache/gopath/pkg/mod
export GOCACHE    := $(ROOT)/.cache/gobuild
export GOBIN      := $(ROOT)/.cache/bin
export GOFLAGS    := -modcacherw
export npm_config_cache := $(ROOT)/.cache/npm
export PLAYWRIGHT_BROWSERS_PATH := $(ROOT)/.cache/ms-playwright
# The oldest macOS Clipiary runs on (v1's). Keep it in step with LSMinimumSystemVersion in build/darwin/Info.plist.
# Wails and our Objective-C both link libobjc, which ld would warn about.
MACOS_MIN := 14.0
export CGO_CFLAGS  := -O2 -g -mmacosx-version-min=$(MACOS_MIN)
export CGO_LDFLAGS := -O2 -g -mmacosx-version-min=$(MACOS_MIN) -Wl,-no_warn_duplicate_libraries
NPM_BIN := frontend/node_modules/.bin

# The release tag is the only place the version lives: v2.0.0 → 2.0.0, commits after it 2.0.0-3-gabc1234,
# uncommitted changes -dirty. CI passes VERSION= from the tag. v1's tags are on the same history.
VERSION ?= $(shell git describe --tags --match 'v[0-9]*' --dirty 2>/dev/null | sed 's/^v//')
ifeq ($(VERSION),)
VERSION := 0.0.0-dev
endif
# Info.plist's versions take numbers only: 2.0.0-rc.1 → 2.0.0 (Sparkle compares CFBundleVersion with v1's)
SHORT_VERSION := $(shell echo '$(VERSION)' | sed -E 's/^([0-9]+\.[0-9]+\.[0-9]+).*/\1/')
# The release signing key's public half (build/release-key.pub, see docs/v2/Development.md): without it a
# build checks for updates but can't install them.
RELEASE_KEY := $(shell cat build/release-key.pub 2>/dev/null)
LDFLAGS := -X github.com/liamhess/clipiary/internal/app.Version=$(VERSION) -X github.com/liamhess/clipiary/internal/update.PublicKey=$(RELEASE_KEY)
DIST := bin/Clipiary-$(VERSION)-macos-arm64.zip

# Code signing identity: the stable one ("Clipiary Release Signing", from .env's CLIPIARY_CODESIGN_IDENTITY), so
# macOS keeps the Accessibility and Input Monitoring grants across builds; "-" (ad-hoc) without one.
SIGN_IDENTITY ?= $(shell . ./.env 2>/dev/null; echo "$${CLIPIARY_CODESIGN_IDENTITY:--}")
ENTITLEMENTS := build/darwin/Clipiary.entitlements
# v1's Sparkle public key (.env's or CI's CLIPIARY_SPARKLE_PUBLIC_KEY): the 2.0.0 bundle that v1 installs through
# Sparkle carries it, as Sparkle checks the new bundle against it. v2 itself doesn't use it.
SPARKLE_PUBLIC_KEY ?= $(shell . ./.env 2>/dev/null; echo "$${CLIPIARY_SPARKLE_PUBLIC_KEY}")

.PHONY: deps frontend build app dist sign release run try-update headless dev test test-go test-fe e2e lint

deps:
	GOPROXY=$${GOPROXY:-https://proxy.golang.org,direct} go mod download
	cd frontend && npm install
	cd frontend && ./node_modules/.bin/playwright install chromium

frontend:
	cd frontend && ./node_modules/.bin/tsc -b && ./node_modules/.bin/vite build --mode production

build: frontend
	go build -trimpath -ldflags '$(LDFLAGS)' -o bin/Clipiary .

# The binary goes in as a fresh file, not an overwrite: the kernel caches a binary's signature per vnode,
# and a changed binary under the old one is killed at launch (SIGKILL, Code Signature Invalid).
APP := bin/Clipiary.app
app: build
	mkdir -p $(APP)/Contents/MacOS $(APP)/Contents/Resources
	cp build/darwin/Info.plist $(APP)/Contents/
	plutil -replace CFBundleShortVersionString -string '$(SHORT_VERSION)' $(APP)/Contents/Info.plist
	plutil -replace CFBundleVersion -string '$(SHORT_VERSION)' $(APP)/Contents/Info.plist
	$(if $(SPARKLE_PUBLIC_KEY),plutil -insert SUPublicEDKey -string '$(SPARKLE_PUBLIC_KEY)' $(APP)/Contents/Info.plist)
	cp build/darwin/AppIcon.icns $(APP)/Contents/Resources/
	rm -f $(APP)/Contents/MacOS/Clipiary
	cp bin/Clipiary $(APP)/Contents/MacOS/
	codesign --force --sign '$(SIGN_IDENTITY)' --entitlements $(ENTITLEMENTS) $(CODESIGN_FLAGS) $(APP)
	codesign --verify --strict $(APP)

# The release zip (ditto, not zip: keeps the bundle's metadata).
dist: app
	rm -f $(DIST) $(DIST).sha256
	ditto -c -k --keepParent $(APP) $(DIST)
	cd bin && shasum -a 256 $(notdir $(DIST)) > $(notdir $(DIST)).sha256
	@echo "built $(DIST)"

# Signs the release zip for the updater ($(DIST).sig); the key is the CLIPIARY_SIGNING_KEY secret.
sign:
	go run ./internal/update/cmd/releasesign $(DIST)

# Tags the next release locally (notes from CHANGELOG.md's [Unreleased]; a final commits its stamped
# changelog first); pushing is yours, and the tag's push makes the GitHub release (.github/workflows/release.yml).
# BUMP=patch|minor|major, RC=1 for a release candidate, DRY=1 to only show, SKIP_TESTS=1.
release:
	BUMP='$(BUMP)' RC='$(RC)' DRY='$(DRY)' SKIP_TESTS='$(SKIP_TESTS)' scripts/release.sh

# Runs the bundle in this terminal (its log here). Quit the installed Clipiary first: one runs at a time.
run: app
	./$(APP)/Contents/MacOS/Clipiary

# The update UI without publishing releases: a fake release list, posing as version CURRENT, installs pretended.
RELEASES ?= testdata/releases.json
CURRENT  ?= 2.0.0
try-update: app
	./$(APP)/Contents/MacOS/Clipiary -releases $(RELEASES) -releases-current $(CURRENT)

# Headless backend for browser development: `make headless` here, `make dev` beside it, open the Vite URL.
headless:
	go run . -headless 127.0.0.1:7788 -releases $(RELEASES) -releases-current $(CURRENT)

dev:
	cd frontend && VITE_CL_TRANSPORT=ws ./node_modules/.bin/vite

test: lint test-go test-fe

test-go:
	go vet ./...
	go test -race ./internal/...

test-fe:
	cd frontend && ./node_modules/.bin/tsc -b && ./node_modules/.bin/vitest run

# Chromium needs Mach ports, so this cannot run inside the macOS sandbox.
# A targeted rerun: GREP= (a regex on test titles), FAILED=1 (only the last run's failures),
# ARGS= (anything else for `playwright test`, e.g. ARGS=e2e/panel.spec.ts:12 or ARGS=--headed).
export E2E_GREP := $(GREP)
export E2E_WORKERS := $(WORKERS)
e2e:
	cd frontend && ./node_modules/.bin/playwright test $(if $(GREP),--grep "$$E2E_GREP") $(if $(FAILED),--last-failed --pass-with-no-tests) $(ARGS)

lint:
	@test -z "$$(gofmt -l main.go internal)" || (gofmt -l main.go internal; exit 1)
