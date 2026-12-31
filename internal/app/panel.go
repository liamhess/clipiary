package app

import (
	"fmt"
	"sync"

	"github.com/liamhess/clipiary/internal/bridge"
	"github.com/liamhess/clipiary/internal/settings"
)

// Debug, when set, logs the panel's decisions (CLIPIARY_DEBUG).
var Debug func(string)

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
	// ShowPreview shows the preview window (width×height) beside the panel, at row (in the panel's coordinates).
	ShowPreview(row Rect, width, height int)
	HidePreview()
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
	preview  PreviewState
	row      Rect
}

// Rect is a rectangle in the panel's page (CSS pixels from its top left: points).
type Rect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// PreviewEvent tells the preview window what to show (PreviewState).
const PreviewEvent = "cl:preview"

// PreviewState is the item the preview shows ("" = none); Seq counts the requests,
// so a size reported for an older one is ignored.
type PreviewState struct {
	ID  string `json:"id"`
	Seq int    `json:"seq"`
}

// Preview asks for the preview of item id beside row: the preview window
// renders it and reports its size (PreviewSized), then it shows.
func (p *Panel) Preview(id string, row Rect) {
	p.mu.Lock()
	p.preview = PreviewState{ID: id, Seq: p.preview.Seq + 1}
	p.row = row
	st := p.preview
	p.mu.Unlock()
	p.emit.Emit(PreviewEvent, st)
}

// PreviewSized shows the preview window rendered for request seq at width×height.
func (p *Panel) PreviewSized(seq, width, height int) {
	p.mu.Lock()
	ok := p.open && p.preview.ID != "" && p.preview.Seq == seq
	row := p.row
	p.mu.Unlock()
	if ok {
		p.win.ShowPreview(row, width, height)
	}
}

// ClosePreview hides the preview.
func (p *Panel) ClosePreview() {
	p.mu.Lock()
	was := p.preview.ID != ""
	p.preview = PreviewState{Seq: p.preview.Seq + 1}
	st := p.preview
	p.mu.Unlock()
	if was {
		p.win.HidePreview()
		p.emit.Emit(PreviewEvent, st)
	}
}

// PreviewState is what the preview shows.
func (p *Panel) PreviewState() PreviewState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.preview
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
func (p *Panel) Show() { p.show(false) }

// Activated: the user brought Clipiary itself to the front (⌘Tab, its Dock icon, opening it again in the
// Finder). The panel opens unless it is open already: one click in the Dock can report this twice.
func (p *Panel) Activated() { p.show(true) }

func (p *Panel) show(onlyIfClosed bool) {
	s := p.settings.Get()
	p.mu.Lock()
	if onlyIfClosed && p.open {
		p.mu.Unlock()
		return
	}
	p.open = true
	p.opened++
	st := PanelState{Open: true, Opened: p.opened}
	p.mu.Unlock()
	if Debug != nil {
		Debug("panel shows")
	}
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
	if Debug != nil {
		Debug("panel hides")
	}
	p.ClosePreview()
	p.win.HidePanel()
	p.emit.Emit(PanelEvent, st)
}

// LostFocus: the user clicked elsewhere. The panel closes, unless something
// asked to keep it open (the update overlay, the settings window).
func (p *Panel) LostFocus() {
	p.mu.Lock()
	keep := len(p.keepOpen) > 0
	if Debug != nil {
		Debug(fmt.Sprintf("lost focus, kept open by %v", p.keepOpen))
	}
	p.mu.Unlock()
	if !keep {
		p.Hide()
	}
}

// OtherAppActivated: another app came to the front (⌘Tab, a click in its
// window, the Dock). The panel closes then, as when it loses the focus. This
// doesn't rely on Clipiary having been the active app: macOS may decline an
// app's own activation, and then no "resigned active" comes.
func (p *Panel) OtherAppActivated() { p.LostFocus() }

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

// Resized saves the size the user gave the panel, and tells every window: the
// settings window saves its whole copy of the settings on its next change,
// which would otherwise put the old size back.
func (p *Panel) Resized(width, height int) {
	saved, _ := p.settings.Update(func(s *settings.Settings) { s.PanelWidth, s.PanelHeight = width, height })
	p.emit.Emit(SettingsEvent, saved)
}

// CommandEvent asks the frontend to do something a native menu offers.
const CommandEvent = "cl:command"

// CommandCheckUpdates: the status item menu's "Check for Updates…".
const CommandCheckUpdates = "checkUpdates"
