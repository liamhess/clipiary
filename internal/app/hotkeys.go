package app

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
)

// Global hotkeys (Spec.md §6.1): open, quick paste, the global alternate
// paste, and every item's shortcut.

// HotKeys registers global hotkeys (package macos; nil headless).
type HotKeys interface {
	Register(id, keyCode, modifiers int) bool
	UnregisterAll()
}

// The hotkeys' ids (v1's); items' from itemHotKeys on.
const (
	hotKeyOpen      = 1
	hotKeyQuick     = 2
	hotKeyAltPaste  = 3
	itemHotKeysBase = 10
)

// globalPasteDelay: ⌘V after a global hotkey's paste (v1: 50ms; the app in front stays in front).
const globalPasteDelay = 50 * time.Millisecond

// keyUpTimeout: how long a global paste waits for the hotkey's keys to be released.
const keyUpTimeout = time.Second

type hotKeys struct {
	mu        sync.Mutex
	reg       HotKeys
	items     map[int]string // hotkey id → item id
	recording map[string]bool
	// signature of the item shortcuts registered: a history change re-registers only when it differs
	signature string
}

// itemShortcuts is a signature of every item's shortcut.
func (a *App) itemShortcuts() string {
	var b []byte
	a.History.Read(func(items []*history.Item, _ uint64) {
		for _, it := range items {
			if it.ShortcutKeyCode != nil && it.ShortcutModifiers != nil && !it.IsSeparator {
				b = fmt.Appendf(b, "%s:%d:%d;", it.ID, *it.ShortcutKeyCode, *it.ShortcutModifiers)
			}
		}
	})
	return string(b)
}

// syncHotKeys re-registers after a history change that touched item shortcuts (deleted, trimmed, cleared).
func (a *App) syncHotKeys() {
	sig := a.itemShortcuts()
	a.hotKeys.mu.Lock()
	same := sig == a.hotKeys.signature
	a.hotKeys.mu.Unlock()
	if !same {
		a.RegisterHotKeys()
	}
}

// RegisterHotKeys (re)registers every global hotkey, unless a shortcut is being recorded
// (then none: the keys typed are the new shortcut's).
func (a *App) RegisterHotKeys() {
	h := &a.hotKeys
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.reg == nil {
		return
	}
	h.reg.UnregisterAll()
	h.items = map[int]string{}
	h.signature = a.itemShortcuts()
	if len(h.recording) > 0 {
		return
	}
	// a Clipiary started before this one answers them: both panels would open and close each other.
	// The newer one gives way (two that each gave way would leave none).
	if a.System != nil {
		if _, older := a.System.OtherInstances(); older > 0 {
			log.Printf("another Clipiary started before this one: global hotkeys are off until it quits")
			return
		}
	}
	s := a.Settings.Get()
	reg := func(id int, sc settings.Shortcut, what string) {
		if sc.Modifiers&settings.AllModifiers == 0 {
			return
		}
		if !h.reg.Register(id, sc.KeyCode, sc.Modifiers) {
			log.Printf("hotkey %s is taken by another app", what)
		}
	}
	reg(hotKeyOpen, s.GlobalHotKey, "to open Clipiary")
	reg(hotKeyQuick, s.QuickPasteHotKey, "for quick paste")
	reg(hotKeyAltPaste, s.GlobalAltPasteHotKey, "for the alternate paste")
	id := itemHotKeysBase
	a.History.Read(func(items []*history.Item, _ uint64) {
		for _, it := range items {
			if it.ShortcutKeyCode == nil || it.ShortcutModifiers == nil || it.IsSeparator {
				continue
			}
			h.items[id] = it.ID
			reg(id, settings.Shortcut{KeyCode: *it.ShortcutKeyCode, Modifiers: *it.ShortcutModifiers}, "of an item")
			id++
		}
	})
}

// SetRecording: the frontend records a shortcut (reason) or stopped; the
// global hotkeys are off meanwhile, so the keys pressed reach it.
func (a *App) SetRecording(reason string, on bool) {
	h := &a.hotKeys
	h.mu.Lock()
	if h.recording == nil {
		h.recording = map[string]bool{}
	}
	was := len(h.recording) > 0
	if on {
		h.recording[reason] = true
	} else {
		delete(h.recording, reason)
	}
	changed := was != (len(h.recording) > 0)
	h.mu.Unlock()
	if changed {
		a.RegisterHotKeys()
	}
}

// HotKey runs a pressed global hotkey.
func (a *App) HotKey(id int) {
	s := a.Settings.Get()
	switch id {
	case hotKeyOpen:
		a.Panel.Toggle()
	case hotKeyQuick:
		a.QuickPaste(s.QuickPasteHotKey.KeyCode)
	case hotKeyAltPaste:
		a.GlobalAltPaste(s.GlobalAltPasteHotKey.KeyCode)
	default:
		a.hotKeys.mu.Lock()
		item := a.hotKeys.items[id]
		a.hotKeys.mu.Unlock()
		if it, ok := a.History.Get(item); ok && it.ShortcutKeyCode != nil {
			a.globalPaste(item, "default", *it.ShortcutKeyCode)
		}
	}
}

// QuickPaste pastes the item before the newest (v1's quick paste previous;
// v2 skips separators); key: the hotkey's key.
func (a *App) QuickPaste(key int) {
	id := ""
	n := 0
	a.History.Read(func(items []*history.Item, _ uint64) {
		for _, it := range items {
			if it.IsSeparator {
				continue
			}
			if n++; n == 2 {
				id = it.ID
				return
			}
		}
	})
	if id != "" {
		a.globalPaste(id, "default", key)
	}
}

// GlobalAltPaste pastes the newest text item in the other format than the default (v1).
func (a *App) GlobalAltPaste(key int) {
	id := ""
	a.History.Read(func(items []*history.Item, _ uint64) {
		for _, it := range items {
			if !it.IsSeparator && !it.IsImage() {
				id = it.ID
				return
			}
		}
	})
	if id != "" {
		a.globalPaste(id, "alt", key)
	}
}

// globalPaste pastes into the app in front, the panel staying as it is (v1:
// ⌘V after 50ms, with Accessibility). ⌘V waits for the hotkey's key to be
// released first: macOS drops a key-down of a key still held, so with V
// in the hotkey (⌃⌥⌘V) the paste never arrived (v1's bug too).
func (a *App) globalPaste(id, format string, key int) {
	if err := a.restoreForPaste(id, format); err != nil {
		return
	}
	if a.System == nil || !a.System.AXTrusted() {
		return
	}
	go func() {
		time.Sleep(globalPasteDelay)
		a.System.WaitKeyUp(key, keyUpTimeout)
		a.System.PostPaste()
	}()
}
