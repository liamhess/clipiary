package app

import (
	"log"
	"slices"
	"sync"
	"time"

	"github.com/liamhess/clipiary/internal/bridge"
	"github.com/liamhess/clipiary/internal/capture"
	"github.com/liamhess/clipiary/internal/favorites"
	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
	"github.com/liamhess/clipiary/internal/v1import"
)

// Options build an App.
type Options struct {
	// DataDir holds v2's files ("" = in memory).
	DataDir    string
	Window     Window
	Emit       bridge.Emitter
	Pasteboard capture.Pasteboard
	Frontmost  func() (bundleID, name string)
	System     System
}

// Build opens the stores in DataDir and wires them: history changes go to the frontend as HistoryEvent.
func Build(o Options) *App {
	st := settings.Open(o.DataDir)
	h := history.Open(o.DataDir)
	fav := favorites.Open(o.DataDir)
	a := &App{
		Settings: st, History: h, Favorites: fav, Emit: o.Emit,
		Panel:   NewPanel(o.Window, st, o.Emit),
		System:  o.System,
		Capture: &capture.Capture{Pasteboard: o.Pasteboard, Frontmost: o.Frontmost, History: h, Settings: st},
	}
	h.OnChange = func(gen uint64) { o.Emit.Emit(HistoryEvent, gen) }
	return a
}

// ImportV1 brings in v1's data (v1Dir: its data directory; defaults: its
// UserDefaults) unless v2 already has a history. Settings come along only
// if v2 has none of its own yet. (A function, not a method: App's methods
// are the frontend's API.)
func ImportV1(a *App, dataDir, v1Dir string, defaults func() map[string]any) {
	if !v1import.Needed(dataDir) {
		return
	}
	withSettings := !a.Settings.Existed
	var d map[string]any
	if withSettings {
		d = defaults()
	}
	r, err := v1import.Import(v1Dir, d, withSettings, dataDir, a.History, a.Favorites, a.Settings)
	if err != nil {
		log.Printf("importing v1's data from %s: %v", v1Dir, err)
		return
	}
	log.Printf("imported v1's data from %s: %s", v1Dir, r)
	a.Emit.Emit(SettingsEvent, a.Settings.Get())
}

// FakePasteboard is an in-memory pasteboard (headless backend, tests).
type FakePasteboard struct {
	mu   sync.Mutex
	n    int
	clip capture.Clip
}

// ChangeCount implements capture.Pasteboard.
func (f *FakePasteboard) ChangeCount() int { f.mu.Lock(); defer f.mu.Unlock(); return f.n }

// Read implements capture.Pasteboard.
func (f *FakePasteboard) Read(rich bool) capture.Clip {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.clip
	c.ChangeCount, c.Types = f.n, slices.Clone(c.Types)
	if !rich {
		c.RTF, c.HTML = nil, ""
	}
	return c
}

// Write implements capture.Pasteboard.
func (f *FakePasteboard) Write(text string, rtf []byte, html string, png []byte) int {
	f.Copy(capture.Clip{HasText: png == nil, Text: text, RTF: rtf, HTML: html, PNG: png})
	return f.ChangeCount()
}

// Copy is another app copying c.
func (f *FakePasteboard) Copy(c capture.Clip) {
	f.mu.Lock()
	f.n++
	f.clip = c
	f.mu.Unlock()
}

// Contents is what's on it.
func (f *FakePasteboard) Contents() capture.Clip { return f.Read(true) }

// Now is time.Now (a seam for tests).
var Now = time.Now

// FakeSystem is macOS for the headless backend and tests: trusted, records pastes, no icons.
type FakeSystem struct {
	mu     sync.Mutex
	Pastes int
	// Untrusted: Accessibility not granted.
	Untrusted bool
}

// AXTrusted implements System.
func (f *FakeSystem) AXTrusted() bool { f.mu.Lock(); defer f.mu.Unlock(); return !f.Untrusted }

// PostPaste implements System.
func (f *FakeSystem) PostPaste() { f.mu.Lock(); f.Pastes++; f.mu.Unlock() }

// PasteCount is how many ⌘V were posted.
func (f *FakeSystem) PasteCount() int { f.mu.Lock(); defer f.mu.Unlock(); return f.Pastes }

// AppIcon implements System.
func (f *FakeSystem) AppIcon(string) []byte { return nil }

// InputMonitoringTrusted implements System.
func (f *FakeSystem) InputMonitoringTrusted() bool { return true }

// RequestInputMonitoring implements System.
func (f *FakeSystem) RequestInputMonitoring() {}

// OpenURL implements System.
func (f *FakeSystem) OpenURL(string) {}

// Locale implements System: a German region in English, as the developer's.
func (f *FakeSystem) Locale() Locale {
	return Locale{ID: "en-DE", Grouping: ".", Decimal: ",", Hour24: true}
}
