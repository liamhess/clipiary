package app

import (
	"sync"

	"github.com/liamhess/clipiary/internal/bridge"
	"github.com/liamhess/clipiary/internal/settings"
)

// PanelEvent tells the frontend the panel opened or closed (it resets its
// state on opening: History tab, first item, empty search, focus in search).
const PanelEvent = "cl:panel"

// PanelState is PanelEvent's data.
type PanelState struct {
	Open bool `json:"open"`
	// Opened counts the openings: the frontend resets once per opening.
	Opened int `json:"opened"`
}

// Window is the native panel and menu bar item (package macos; a fake in tests and headless).
type Window interface {
	ShowPanel(width, height int)
	HidePanel()
	SetStatusItemState(highlighted, disabled bool)
	ShowStatusMenu(withUpdates bool)
}

// Panel decides when the panel shows and hides.
type Panel struct {
	win      Window
	settings *settings.Store
	emit     bridge.Emitter

	mu       sync.Mutex
	open     bool
	opened   int
	keepOpen map[string]bool
}

// NewPanel creates the controller (hidden).
func NewPanel(win Window, st *settings.Store, emit bridge.Emitter) *Panel {
	return &Panel{win: win, settings: st, emit: emit, keepOpen: map[string]bool{}}
}

// State is the panel's state.
func (p *Panel) State() PanelState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return PanelState{Open: p.open, Opened: p.opened}
}

// Toggle shows a hidden panel, hides a shown one (the hotkey, the menu bar item, a relaunch).
func (p *Panel) Toggle() {
	if p.State().Open {
		p.Hide()
	} else {
		p.Show()
	}
}

// Show opens the panel below the menu bar item, in its saved size.
func (p *Panel) Show() {
	s := p.settings.Get()
	p.mu.Lock()
	p.open = true
	p.opened++
	st := PanelState{Open: true, Opened: p.opened}
	p.mu.Unlock()
	p.win.ShowPanel(s.PanelWidth, s.PanelHeight)
	p.emit.Emit(PanelEvent, st)
}

// Hide closes the panel and returns the focus to the app the user came from.
func (p *Panel) Hide() {
	p.mu.Lock()
	was := p.open
	p.open = false
	st := PanelState{Open: false, Opened: p.opened}
	p.mu.Unlock()
	if !was {
		return
	}
	p.win.HidePanel()
	p.emit.Emit(PanelEvent, st)
}

// LostFocus: the user clicked elsewhere. The panel closes, unless something
// asked to keep it open (the update overlay, the settings window).
func (p *Panel) LostFocus() {
	p.mu.Lock()
	keep := len(p.keepOpen) > 0
	p.mu.Unlock()
	if !keep {
		p.Hide()
	}
}

// KeepOpen keeps the panel open on focus loss while reason is on.
func (p *Panel) KeepOpen(reason string, on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if on {
		p.keepOpen[reason] = true
	} else {
		delete(p.keepOpen, reason)
	}
}

// Resized saves the size the user gave the panel.
func (p *Panel) Resized(width, height int) {
	_, _ = p.settings.Update(func(s *settings.Settings) { s.PanelWidth, s.PanelHeight = width, height })
}

// CommandEvent asks the frontend to do something a native menu offers.
const CommandEvent = "cl:command"

// CommandCheckUpdates: the status item menu's "Check for Updates…".
const CommandCheckUpdates = "checkUpdates"
