package app

import (
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/liamhess/clipiary/internal/capture"
	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
)

// System is what the app asks macOS (package macos; a fake headless).
type System interface {
	// AXTrusted: Accessibility is granted (pasting into another app needs it).
	AXTrusted() bool
	// PostPaste types ⌘V into the app in front.
	PostPaste()
	// WaitKeyUp waits until keyCode and ⌃⌥⇧ are released (at most timeout).
	WaitKeyUp(keyCode int, timeout time.Duration)
	// AppIcon is an app's icon as a PNG (nil: unknown app).
	AppIcon(bundleID string) []byte
	Locale() Locale
	// InputMonitoringTrusted: Input Monitoring is granted (smart paste's event tap needs it).
	InputMonitoringTrusted() bool
	// RequestInputMonitoring shows macOS' prompt for it.
	RequestInputMonitoring()
	// OpenURL opens a URL with its app (System Settings' panes).
	OpenURL(url string)
	// OtherInstances is how many other Clipiarys run (v1, another v2 build), and how many started before
	// this one: they'd answer the same hotkeys.
	OtherInstances() (all, older int)
	// LoginItem is whether macOS starts Clipiary at login: on, or added but turned off in System Settings (denied).
	LoginItem() (on, denied bool)
	// SetLoginItem adds Clipiary to the login items or removes it.
	SetLoginItem(on bool) error
	// OpenLoginItems opens System Settings' Login Items.
	OpenLoginItems()
}

// Locale is how the user's region writes numbers and times.
type Locale struct {
	ID       string `json:"id"`
	Grouping string `json:"grouping"`
	Decimal  string `json:"decimal"`
	Hour24   bool   `json:"hour24"`
}

// PermissionsEvent carries Permissions on every change (checked every 2s, as v1 did).
const PermissionsEvent = "cl:permissions"

// Permissions are the macOS permissions Clipiary works with.
type Permissions struct {
	Accessibility   bool `json:"accessibility"`
	InputMonitoring bool `json:"inputMonitoring"`
	// OtherInstance: another Clipiary runs (both would open on ⌃V, each closing when the other takes the focus).
	OtherInstance bool `json:"otherInstance,omitempty"`
	// HotKeysYielded: one of them started first, so this one's global hotkeys are off.
	HotKeysYielded bool `json:"hotKeysYielded,omitempty"`
}

// pasteDelay: the app the user came from is active again before ⌘V arrives (v1: 0.2s).
const pasteDelay = 200 * time.Millisecond

var errSeparator = errors.New("a separator can't be pasted")

// Paste puts an item on the clipboard and pastes it into the app the user
// came from (v1's in-panel paste): counted, moved to the top (unless its tab
// is exempt), the panel closes, then ⌘V, which needs Accessibility; without
// it the item is only on the clipboard. format: "default" (rich if "paste
// rich text by default"), "alt" (the other one), "plain", "rich", "raw" or "markdown".
func (a *App) Paste(id, format string) error {
	if err := a.restoreForPaste(id, format); err != nil {
		return err
	}
	a.Panel.Hide()
	a.pasteLater(pasteDelay)
	return nil
}

func (a *App) restoreForPaste(id, format string) error {
	it, ok := a.History.Get(id)
	if !ok {
		return errNoItem
	}
	if it.IsSeparator {
		return errSeparator
	}
	s := a.Settings.Get()
	if err := a.Capture.Restore(it, pasteFormat(format, s), a.readImage); err != nil {
		return err
	}
	a.History.MarkPasted(id)
	if moveToTop(it, s) {
		a.History.MoveToTop(id)
	}
	return nil
}

func (a *App) pasteLater(d time.Duration) {
	if a.System == nil || !a.System.AXTrusted() {
		return
	}
	time.AfterFunc(d, a.System.PostPaste)
}

func pasteFormat(format string, s settings.Settings) capture.Format {
	rich := s.RichTextPasteDefault
	switch format {
	case "alt":
		rich = !rich
	case "plain":
		rich = false
	case "rich":
		rich = true
	case "raw":
		return capture.RawSource
	case "markdown":
		return capture.Markdown
	}
	if rich {
		return capture.Rich
	}
	return capture.Plain
}

// moveToTop: v1's "move to top on paste", except for items in a tab "not for favorites" names.
func moveToTop(it *history.Item, s settings.Settings) bool {
	if !s.MoveToTopOnPaste {
		return false
	}
	if s.MoveToTopSkipFavorites && slices.ContainsFunc(it.FavoriteTabs, func(t string) bool { return slices.Contains(s.MoveToTopSkipFavoriteTabs, t) }) {
		return false
	}
	return true
}

// Permissions reports the permissions now (Input Monitoring only matters for smart paste).
func (a *App) Permissions() Permissions {
	if a.System == nil {
		return Permissions{}
	}
	all, older := a.System.OtherInstances()
	return Permissions{Accessibility: a.System.AXTrusted(), InputMonitoring: a.System.InputMonitoringTrusted(), OtherInstance: all > 0, HotKeysYielded: older > 0}
}

// AccessibilitySettings is System Settings' Accessibility pane (v1's "Grant Accessibility Access").
const AccessibilitySettings = "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"

// OpenAccessibilitySettings opens System Settings where Clipiary gets Accessibility.
func (a *App) OpenAccessibilitySettings() {
	if a.System != nil {
		a.System.OpenURL(AccessibilitySettings)
	}
}

// RequestInputMonitoring asks macOS for Input Monitoring (smart paste).
func (a *App) RequestInputMonitoring() {
	if a.System != nil {
		a.System.RequestInputMonitoring()
		a.Emit.Emit(PermissionsEvent, a.Permissions())
	}
}

// WatchPermissions emits PermissionsEvent when one changes (granting happens in System Settings).
func (a *App) WatchPermissions(stop <-chan struct{}) {
	last := a.Permissions()
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if p := a.Permissions(); p != last {
				if p.HotKeysYielded != last.HotKeysYielded {
					a.RegisterHotKeys() // off while an older one runs, on once it quit
				}
				last = p
				a.Emit.Emit(PermissionsEvent, p)
			}
		}
	}
}

// AssetPrefixes: the webview loads icons and images over HTTP, from these paths.
const (
	IconPath  = "/cl-icon/"
	ImagePath = "/cl-image/"
)

// Assets serves app icons (IconPath + bundle ID) and copied images (ImagePath + file name), else next.
func (a *App) Assets(next http.Handler) http.Handler {
	var mu sync.Mutex
	icons := map[string][]byte{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, IconPath):
			bundle := strings.TrimPrefix(r.URL.Path, IconPath)
			mu.Lock()
			png, ok := icons[bundle]
			mu.Unlock()
			if !ok && a.System != nil && bundle != "" && !strings.ContainsAny(bundle, "/\\") {
				png = a.System.AppIcon(bundle)
				mu.Lock()
				icons[bundle] = png
				mu.Unlock()
			}
			if png == nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "max-age=86400")
			_, _ = w.Write(png)
		case strings.HasPrefix(r.URL.Path, ImagePath):
			p := a.History.ImagePath(strings.TrimPrefix(r.URL.Path, ImagePath))
			if p == "" {
				http.NotFound(w, r)
				return
			}
			if _, err := os.Stat(p); err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			http.ServeFile(w, r, p)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// PreviewLimit: the preview shows this many characters at most (v1: 10k).
const PreviewLimit = 10_000

// Preview is the preview's content of an item.
type Preview struct {
	Row
	// FullText: the text, cut at PreviewLimit characters.
	FullText  string `json:"fullText"`
	Truncated bool   `json:"truncated,omitempty"`
	// ImageFile: the image's file name (ImagePath + it).
	ImageFile string `json:"imageFile,omitempty"`
}

// ItemPreview returns what the preview shows of an item.
func (a *App) ItemPreview(id string) (Preview, error) {
	it, ok := a.History.Get(id)
	if !ok {
		return Preview{}, errNoItem
	}
	p := Preview{Row: row(it), FullText: it.Text, ImageFile: it.ImageFileName}
	if it.Chars() > PreviewLimit {
		p.FullText, p.Truncated = runePrefix(it.Text, PreviewLimit), true
	}
	return p, nil
}

// runePrefix is s's first n characters.
func runePrefix(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}
