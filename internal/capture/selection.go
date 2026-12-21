package capture

import (
	"context"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/liamhess/clipiary/internal/history"
)

// Copy-on-select (Spec.md §1.5–1.6): what's selected in the app in front
// becomes the clipboard and an item, read through Accessibility.

// Selection is what's selected in the app in front.
type Selection struct {
	HasText bool
	Text    string
	// Secure: a password field (never read).
	Secure bool
}

// App is the app in front.
type App struct {
	PID      int
	BundleID string
	Name     string
}

// Accessibility is macOS' side of copy-on-select (package macos).
type Accessibility interface {
	Trusted() bool
	Frontmost() App
	// Attach watches app pid's focus and selection (they call SelectionEvent).
	Attach(pid int)
	// ActivateThirdParty asks Chromium/Electron apps for their accessibility tree.
	ActivateThirdParty(pid int)
	Read(pid int) Selection
	// PostCopy types ⌘C (the Anki fallback).
	PostCopy()
}

// v1's timings.
const (
	selectionDelay = 100 * time.Millisecond // after an accessibility event
	appDelay       = 200 * time.Millisecond // after another app came to the front
	pollInterval   = 500 * time.Millisecond // the fallback when an app sends no events
	ankiWait       = 400 * time.Millisecond // for ⌘C to reach the clipboard
)

// CopyOnSelect reads selections and registers them (v1's CopyOnSelectEngine
// and CaptureCoordinator.registerCopyOnSelect).
type CopyOnSelect struct {
	Capture *Capture
	AX      Accessibility
	// Self is Clipiary's bundle ID: its own selections aren't captured.
	Self string

	mu       sync.Mutex
	timer    *time.Timer
	lastText string
	lastAt   time.Time
}

// Start attaches to the app in front.
func (c *CopyOnSelect) Start() { c.FrontmostChanged() }

// Run polls until ctx ends (apps that send no events).
func (c *CopyOnSelect) Run(ctx context.Context) {
	c.Start()
	t := time.NewTicker(pollInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c.schedule(0)
		}
	}
}

// FrontmostChanged: another app came to the front. Clipiary itself isn't
// watched: asking its own accessibility tree from its main thread waits for
// that thread to answer, until Accessibility gives up (seconds of beachball).
func (c *CopyOnSelect) FrontmostChanged() {
	app := c.AX.Frontmost()
	if c.Self != "" && app.BundleID == c.Self {
		c.AX.Attach(0)
		return
	}
	c.AX.Attach(app.PID)
	if c.AX.Trusted() {
		c.AX.ActivateThirdParty(app.PID)
	}
	c.schedule(appDelay)
}

// SelectionEvent: the app in front says its focus or selection changed.
func (c *CopyOnSelect) SelectionEvent() { c.schedule(selectionDelay) }

// schedule reads the selection after d (a later call replaces an earlier one).
func (c *CopyOnSelect) schedule(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.timer != nil {
		c.timer.Stop()
	}
	c.timer = time.AfterFunc(d, c.Refresh)
}

// Refresh reads the selection now and registers it.
func (c *CopyOnSelect) Refresh() {
	s := c.Capture.Settings.Get()
	if !s.CopyOnSelectEnabled || !c.AX.Trusted() {
		return
	}
	app := c.AX.Frontmost()
	if app.PID <= 0 || (c.Self != "" && app.BundleID == c.Self) {
		return
	}
	sel := c.AX.Read(app.PID)
	switch {
	case sel.HasText:
		c.register(sel.Text, app, true)
	case !sel.Secure && isAnki(app) && c.cooledDown():
		if text, ok := c.copyFromAnki(); ok {
			c.register(text, app, false)
		}
	}
}

func isAnki(a App) bool { return strings.HasPrefix(a.BundleID, "net.ankiweb.") || a.Name == "Anki" }

func (c *CopyOnSelect) cooledDown() bool {
	s := c.Capture.Settings.Get()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Capture.now().Sub(c.lastAt) >= time.Duration(s.CopyOnSelectCooldownMilliseconds)*time.Millisecond
}

// copyFromAnki: Anki's reviewer has no readable selection; ⌘C copies it (v1).
func (c *CopyOnSelect) copyFromAnki() (string, bool) {
	pb := c.Capture.Pasteboard
	before := pb.ChangeCount()
	c.AX.PostCopy()
	for deadline := time.Now().Add(ankiWait); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if pb.ChangeCount() != before {
			if text, ok := pb.ReadText(); ok {
				return text, true
			}
		}
	}
	return "", false
}

// register is v1's registerCopyOnSelect: long enough, after the cooldown,
// not the same as the last; it goes to the clipboard (but Anki's, which is
// there already), the clipboard before it is kept for smart paste; it
// merges into a growing selection, and unused ones beyond the limit go.
func (c *CopyOnSelect) register(text string, app App, write bool) {
	s := c.Capture.Settings.Get()
	if app.BundleID != "" && contains(s.IgnoredBundleIDs, app.BundleID) {
		return
	}
	if utf8.RuneCountInString(strings.TrimSpace(text)) < s.MinimumSelectionLength {
		return
	}
	now := c.Capture.now()
	c.mu.Lock()
	if now.Sub(c.lastAt) < time.Duration(s.CopyOnSelectCooldownMilliseconds)*time.Millisecond || c.lastText == text {
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	if write {
		if !c.Capture.ownSelection(text) {
			return
		}
	} else {
		c.Capture.dropOwnership()
		c.Capture.skipCurrent()
	}
	name := app.Name
	if name == "" {
		name = "Unknown"
	}
	it := &history.Item{ID: history.NewID(), Text: text, Source: history.FromCopyOnSelect, AppName: name, BundleID: app.BundleID,
		CreatedAt: now, Monospace: s.IsTerminal(app.BundleID)}
	h := c.Capture.History
	if !h.ReplaceCopyOnSelectChain(it) {
		h.Add(it, s.HistoryLimit)
	}
	h.EvictUnusedSelections(s.CopyOnSelectBufferLimit)
	c.mu.Lock()
	c.lastText, c.lastAt = text, now
	c.mu.Unlock()
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

// owned is the clipboard as copy-on-select left it: its text and change
// count, and what was there before (smart paste puts that back).
type owned struct {
	text     string
	count    int
	previous *Clip
}

// ownSelection puts a selection on the clipboard, keeping what was there.
func (c *Capture) ownSelection(text string) bool {
	prev := c.Pasteboard.Read(true)
	n := c.Pasteboard.Write(text, nil, "", nil)
	if n < 0 {
		return false
	}
	c.mu.Lock()
	c.own = n
	c.owned = &owned{text: text, count: n}
	if prev.HasText || len(prev.PNG) > 0 {
		c.owned.previous = &prev
	}
	c.mu.Unlock()
	return true
}

func (c *Capture) dropOwnership() {
	c.mu.Lock()
	c.owned = nil
	c.mu.Unlock()
}

// skipCurrent: the clipboard's current content is Clipiary's doing (Anki's ⌘C), not captured.
func (c *Capture) skipCurrent() {
	n := c.Pasteboard.ChangeCount()
	c.mu.Lock()
	c.own = n
	c.mu.Unlock()
}

// CommandV is ⌘V in another app (v1's handleCommandVPasteEvent). early: it
// hasn't pasted yet, so smart paste can still put the clipboard from before
// the selection back — when the clipboard is still the selection Clipiary
// put there, and that's what's selected now (pasting over it would paste it
// onto itself). Then the selection pasted counts as pasted.
//
// Called on AppKit's main thread while the key waits (the event tap): only
// smart paste, which must be done before the app pastes, happens then; the
// counting (which tells the frontend) goes on afterwards.
func (c *Capture) CommandV(early bool, selected func() Selection) {
	if early {
		c.smartPaste(selected)
	}
	// only the text: Read would turn an image on the clipboard into a PNG while the key waits
	if text, _ := c.Pasteboard.ReadText(); text != "" {
		go c.History.MarkSelectionPasted(text)
	}
}

func (c *Capture) smartPaste(selected func() Selection) {
	c.mu.Lock()
	o := c.owned
	c.mu.Unlock()
	if o == nil {
		return
	}
	n := c.Pasteboard.ChangeCount()
	if o.count != n {
		c.dropOwnership() // someone else copied since
		return
	}
	if !c.Settings.Get().CopyOnSelectSmartPasteEnabled || o.previous == nil {
		return
	}
	if sel := selected(); !sel.HasText || sel.Text != o.text {
		return
	}
	if text, ok := c.Pasteboard.ReadText(); !ok || text != o.text {
		return
	}
	p := o.previous
	w := c.Pasteboard.Write(p.Text, p.RTF, p.HTML, p.PNG)
	c.mu.Lock()
	if w >= 0 {
		c.own = w
	}
	c.owned = nil
	c.mu.Unlock()
}
