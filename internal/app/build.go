package app

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/liamhess/clipiary/internal/bridge"
	"github.com/liamhess/clipiary/internal/capture"
	"github.com/liamhess/clipiary/internal/favorites"
	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
	"github.com/liamhess/clipiary/internal/themes"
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
	// HotKeys registers the global hotkeys (nil: none, headless).
	HotKeys HotKeys
}

// Build opens the stores in DataDir and wires them: history changes go to the frontend as HistoryEvent.
func Build(o Options) *App {
	st := settings.Open(o.DataDir)
	h := history.Open(o.DataDir)
	fav := favorites.Open(o.DataDir)
	a := &App{
		Settings: st, History: h, Favorites: fav, Emit: o.Emit, ThemesDir: themes.Dir(o.DataDir),
		Panel:   NewPanel(o.Window, st, o.Emit),
		System:  o.System,
		Capture: &capture.Capture{Pasteboard: o.Pasteboard, Frontmost: o.Frontmost, History: h, Settings: st},
	}
	h.OnChange = func(gen uint64) {
		o.Emit.Emit(HistoryEvent, gen)
		if o.HotKeys != nil {
			go a.syncHotKeys()
		}
	}
	a.hotKeys.reg = o.HotKeys
	return a
}

// ImportV1 brings in v1's data (v1Dir: its data directory; defaults: its
// UserDefaults) unless v2 already has a history. Settings come along only
// if v2 has none of its own yet. (A function, not a method: App's methods
// are the frontend's API.)
func ImportV1(a *App, dataDir, v1Dir string, defaults func() map[string]any) {
	importThemes(a, v1Dir, defaults)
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

// importThemes copies v1's own themes, once (when v2 has no themes folder yet, also
// after v2's first import, which came without them): and v1's choice, unless v2's
// settings chose one.
func importThemes(a *App, v1Dir string, defaults func() map[string]any) {
	if a.ThemesDir == "" || v1Dir == "" {
		return
	}
	if _, err := os.Stat(a.ThemesDir); err == nil {
		return
	}
	n, err := themes.Import(filepath.Join(v1Dir, themes.Folder), a.ThemesDir)
	if err != nil {
		log.Printf("importing v1's themes: %v", err)
	}
	id, _ := defaults()["selectedThemeID"].(string)
	if a.Settings.Existed && id != "" && a.Settings.Get().SelectedThemeID == themes.Default {
		_, _ = a.Settings.Update(func(s *settings.Settings) { s.SelectedThemeID = id })
	}
	log.Printf("imported v1's themes from %s: %d of the user's own", v1Dir, n)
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

// ReadText implements capture.Pasteboard.
func (f *FakePasteboard) ReadText() (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.clip.Text, f.clip.HasText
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
	// Waited: the keys WaitKeyUp waited for.
	Waited []int
	// Others: other Clipiarys running; Older: of them, started before this one.
	Others, Older int
	// Login: Clipiary is a login item; LoginDenied: turned off in System Settings; LoginErr: changing it fails.
	Login, LoginDenied bool
	LoginErr           error
	// LoginItemsOpened: how often System Settings' Login Items were opened.
	LoginItemsOpened int
}

// AXTrusted implements System.
func (f *FakeSystem) AXTrusted() bool { f.mu.Lock(); defer f.mu.Unlock(); return !f.Untrusted }

// PostPaste implements System.
func (f *FakeSystem) PostPaste() { f.mu.Lock(); f.Pastes++; f.mu.Unlock() }

// PasteCount is how many ⌘V were posted.
func (f *FakeSystem) PasteCount() int { f.mu.Lock(); defer f.mu.Unlock(); return f.Pastes }

// AppIcon implements System.
func (f *FakeSystem) AppIcon(string) []byte { return nil }

// WaitKeyUp implements System: records the key.
func (f *FakeSystem) WaitKeyUp(keyCode int, _ time.Duration) {
	f.mu.Lock()
	f.Waited = append(f.Waited, keyCode)
	f.mu.Unlock()
}

// InputMonitoringTrusted implements System.
func (f *FakeSystem) InputMonitoringTrusted() bool { return true }

// RequestInputMonitoring implements System.
func (f *FakeSystem) RequestInputMonitoring() {}

// OpenURL implements System.
func (f *FakeSystem) OpenURL(string) {}

// OtherInstances implements System.
func (f *FakeSystem) OtherInstances() (all, older int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Others, f.Older
}

// LoginItem implements System.
func (f *FakeSystem) LoginItem() (on, denied bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Login && !f.LoginDenied, f.LoginDenied
}

// SetLoginItem implements System: as macOS, adding fails while it's denied.
func (f *FakeSystem) SetLoginItem(on bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case f.LoginErr != nil:
		return f.LoginErr
	case on && f.LoginDenied:
		return errors.New("Operation not permitted")
	}
	f.Login, f.LoginDenied = on, false
	return nil
}

// OpenLoginItems implements System.
func (f *FakeSystem) OpenLoginItems() { f.mu.Lock(); f.LoginItemsOpened++; f.mu.Unlock() }

// Locale implements System: a German region in English, as the developer's.
func (f *FakeSystem) Locale() Locale {
	return Locale{ID: "en-DE", Grouping: ".", Decimal: ",", Hour24: true}
}

// FakeHotKeys records registrations (tests).
type FakeHotKeys struct {
	mu  sync.Mutex
	Reg map[int]settings.Shortcut
}

// Register implements HotKeys.
func (f *FakeHotKeys) Register(id, keyCode, modifiers int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Reg == nil {
		f.Reg = map[int]settings.Shortcut{}
	}
	f.Reg[id] = settings.Shortcut{KeyCode: keyCode, Modifiers: modifiers}
	return true
}

// UnregisterAll implements HotKeys.
func (f *FakeHotKeys) UnregisterAll() { f.mu.Lock(); f.Reg = nil; f.mu.Unlock() }

// Registered returns a copy of the registrations.
func (f *FakeHotKeys) Registered() map[int]settings.Shortcut {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[int]settings.Shortcut{}
	for k, v := range f.Reg {
		out[k] = v
	}
	return out
}
