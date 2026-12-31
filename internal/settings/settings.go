// Package settings holds Clipiary's preferences: what v1 kept in
// UserDefaults, under the same names (see docs/v2/Spec.md §10), saved as
// settings.json in the data directory.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/liamhess/clipiary/internal/themes"
)

// File is the settings file in the data directory.
const File = "settings.json"

// Modifier bits, as AppKit's NSEvent.ModifierFlags (and v1's stored values).
const (
	Shift   = 1 << 17
	Control = 1 << 18
	Option  = 1 << 19
	Command = 1 << 20
	// AllModifiers are the bits a shortcut may carry.
	AllModifiers = Shift | Control | Option | Command
)

// Key codes (macOS virtual key codes) of the defaults.
const (
	KeyV      = 9
	KeyP      = 35
	KeyReturn = 36
)

// Shortcut is a key with modifiers.
type Shortcut struct {
	KeyCode   int `json:"keyCode"`
	Modifiers int `json:"modifiers"`
}

// Settings are all preferences.
type Settings struct {
	ClipboardMonitoringEnabled       bool     `json:"clipboardMonitoringEnabled"`
	CopyOnSelectEnabled              bool     `json:"copyOnSelectEnabled"`
	CopyOnSelectSmartPasteEnabled    bool     `json:"copyOnSelectSmartPasteEnabled"`
	MinimumSelectionLength           int      `json:"minimumSelectionLength"`
	CopyOnSelectCooldownMilliseconds int      `json:"copyOnSelectCooldownMilliseconds"`
	CopyOnSelectBufferLimit          int      `json:"copyOnSelectBufferLimit"`
	IgnoredBundleIDs                 []string `json:"ignoredBundleIDs"`
	HistoryLimit                     int      `json:"historyLimit"`
	// ShowInAppSwitcher: Clipiary is in ⌘Tab's switcher and the Dock (macOS has no one without the other).
	ShowInAppSwitcher bool `json:"showInAppSwitcher"`

	GlobalHotKey              Shortcut `json:"globalHotKey"`
	QuickPasteHotKey          Shortcut `json:"quickPasteHotKey"`
	GlobalAltPasteHotKey      Shortcut `json:"globalAltPasteHotKey"`
	LocalAltPasteHotKey       Shortcut `json:"localAltPasteHotKey"`
	LocalRawSourcePasteHotKey Shortcut `json:"localRawSourcePasteHotKey"`
	LocalMarkdownPasteHotKey  Shortcut `json:"localMarkdownPasteHotKey"`
	LocalContextMenuHotKey    Shortcut `json:"localContextMenuHotKey"`

	PanelWidth  int `json:"panelWidth"`
	PanelHeight int `json:"panelHeight"`

	MoveToTopOnPaste       bool `json:"moveToTopOnPaste"`
	MoveToTopSkipFavorites bool `json:"moveToTopSkipFavorites"`
	// MoveToTopSkipFavoriteTabs: nil = never chosen (enabling the exemption then selects all tabs).
	MoveToTopSkipFavoriteTabs []string `json:"moveToTopSkipFavoriteTabs"`

	ShowItemDetails       bool   `json:"showItemDetails"`
	ShowCharCountBadge    bool   `json:"showCharCountBadge"`
	SizeBarScheme         string `json:"sizeBarScheme"`
	SizeBarThresholds     string `json:"sizeBarThresholds"`
	AlwaysShowSearch      bool   `json:"alwaysShowSearch"`
	ShowAppIcons          bool   `json:"showAppIcons"`
	PasteCountBarScheme   string `json:"pasteCountBarScheme"`
	ItemLineLimit         int    `json:"itemLineLimit"`
	ShowFavoriteTabBadges bool   `json:"showFavoriteTabBadges"`

	AutoMonospaceFromTerminals bool   `json:"autoMonospaceFromTerminals"`
	TerminalBundleIDs          string `json:"terminalBundleIDs"`

	IsRichTextCaptureEnabled bool `json:"isRichTextCaptureEnabled"`
	RichTextPasteDefault     bool `json:"richTextPasteDefault"`

	// SelectedThemeID is the theme's id (internal/themes); an unknown one shows the default.
	SelectedThemeID string `json:"selectedThemeID"`
}

// DefaultThresholds is the text size bar's default.
const DefaultThresholds = "100, 500, 2000, 5000, 10000"

// Defaults are v1's defaults.
func Defaults() Settings {
	return Settings{
		ClipboardMonitoringEnabled:       true,
		MinimumSelectionLength:           2,
		CopyOnSelectCooldownMilliseconds: 350,
		CopyOnSelectBufferLimit:          3,
		IgnoredBundleIDs:                 []string{},
		HistoryLimit:                     1000,
		GlobalHotKey:                     Shortcut{KeyV, Command | Shift},
		QuickPasteHotKey:                 Shortcut{KeyP, Control | Option | Command},
		GlobalAltPasteHotKey:             Shortcut{KeyV, Control | Option | Command},
		LocalAltPasteHotKey:              Shortcut{KeyReturn, Shift},
		LocalRawSourcePasteHotKey:        Shortcut{KeyReturn, Option | Shift},
		LocalMarkdownPasteHotKey:         Shortcut{KeyReturn, Option},
		LocalContextMenuHotKey:           Shortcut{KeyReturn, Command},
		PanelWidth:                       376,
		PanelHeight:                      600,
		MoveToTopOnPaste:                 true,
		ShowItemDetails:                  true,
		SizeBarScheme:                    "sunset",
		SizeBarThresholds:                DefaultThresholds,
		AlwaysShowSearch:                 true,
		ShowAppIcons:                     true,
		PasteCountBarScheme:              "ocean",
		ItemLineLimit:                    2,
		ShowFavoriteTabBadges:            true,
		AutoMonospaceFromTerminals:       true,
		TerminalBundleIDs:                "com.apple.Terminal, com.googlecode.iterm2, com.mitchellh.ghostty, com.microsoft.VSCode, com.jetbrains.goland",
		IsRichTextCaptureEnabled:         true,
		RichTextPasteDefault:             true,
		SelectedThemeID:                  themes.Default,
	}
}

// Choices offered in Settings (v1's pickers).
var (
	HistoryLimits  = []int{50, 100, 250, 500, 1000, 2500, 5000, 10000}
	Cooldowns      = []int{100, 200, 350, 500, 750, 1000, 1500, 2000}
	BufferLimits   = []int{1, 2, 3, 5, 10}
	BarSchemes     = []string{"none", "neon", "ocean", "sunset", "forest", "ember", "aurora", "monochrome", "candy"}
	PanelMinWidth  = 300
	PanelMinHeight = 400
	PanelMaxWidth  = 800
)

// Normalize repairs values out of range (a hand-edited file, an import), so
// the rest of the app can rely on them.
func (s *Settings) Normalize() {
	d := Defaults()
	s.MinimumSelectionLength = clamp(s.MinimumSelectionLength, 1, 10, d.MinimumSelectionLength)
	s.ItemLineLimit = clamp(s.ItemLineLimit, 1, 4, d.ItemLineLimit)
	if s.HistoryLimit <= 0 {
		s.HistoryLimit = d.HistoryLimit
	}
	if s.CopyOnSelectCooldownMilliseconds <= 0 {
		s.CopyOnSelectCooldownMilliseconds = d.CopyOnSelectCooldownMilliseconds
	}
	if s.CopyOnSelectBufferLimit <= 0 {
		s.CopyOnSelectBufferLimit = d.CopyOnSelectBufferLimit
	}
	if s.SelectedThemeID == "" {
		s.SelectedThemeID = d.SelectedThemeID
	}
	if s.PanelWidth <= 0 {
		s.PanelWidth = d.PanelWidth
	}
	if s.PanelHeight <= 0 {
		s.PanelHeight = d.PanelHeight
	}
	s.PanelWidth = min(max(s.PanelWidth, PanelMinWidth), PanelMaxWidth)
	s.PanelHeight = max(s.PanelHeight, PanelMinHeight)
	if s.IgnoredBundleIDs == nil {
		s.IgnoredBundleIDs = []string{}
	}
	slices.Sort(s.IgnoredBundleIDs)
	s.IgnoredBundleIDs = slices.Compact(s.IgnoredBundleIDs)
	if !slices.Contains(BarSchemes, s.SizeBarScheme) {
		s.SizeBarScheme = d.SizeBarScheme
	}
	if !slices.Contains(BarSchemes, s.PasteCountBarScheme) {
		s.PasteCountBarScheme = d.PasteCountBarScheme
	}
	for _, sc := range []*Shortcut{&s.GlobalHotKey, &s.QuickPasteHotKey, &s.GlobalAltPasteHotKey, &s.LocalAltPasteHotKey,
		&s.LocalRawSourcePasteHotKey, &s.LocalMarkdownPasteHotKey, &s.LocalContextMenuHotKey} {
		sc.Modifiers &= AllModifiers
	}
}

func clamp(v, lo, hi, def int) int {
	if v == 0 {
		return def
	}
	return min(max(v, lo), hi)
}

// Thresholds parses SizeBarThresholds: sorted positive numbers, the default's when none.
func (s Settings) Thresholds() []int {
	parse := func(text string) []int {
		var out []int
		for f := range strings.SplitSeq(text, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(f)); err == nil && n > 0 {
				out = append(out, n)
			}
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	if t := parse(s.SizeBarThresholds); len(t) > 0 {
		return t
	}
	return parse(DefaultThresholds)
}

// TerminalApps is TerminalBundleIDs as a list.
func (s Settings) TerminalApps() []string {
	var out []string
	for f := range strings.SplitSeq(s.TerminalBundleIDs, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// IsTerminal: items copied from bundleID are shown monospaced.
func (s Settings) IsTerminal(bundleID string) bool {
	return s.AutoMonospaceFromTerminals && bundleID != "" && slices.Contains(s.TerminalApps(), bundleID)
}

// Store loads and saves the settings; safe for concurrent use.
type Store struct {
	mu   sync.Mutex
	path string // "" = in memory only
	s    Settings
	// Existed: the file was there at start (else a first launch: import v1's).
	Existed bool
}

// Open reads dir's settings file ("" = in memory, defaults). A missing file
// gives the defaults; a broken one too, after moving it aside.
func Open(dir string) *Store {
	st := &Store{s: Defaults()}
	if dir == "" {
		return st
	}
	st.path = filepath.Join(dir, File)
	b, err := os.ReadFile(st.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		log.Printf("settings: %v", err)
	default:
		st.Existed = true
		s := Defaults() // fields the file lacks (written by an older version) keep their defaults
		if err := json.Unmarshal(b, &s); err != nil {
			log.Printf("settings: %s is invalid (%v), starting from the defaults", st.path, err)
			_ = os.Rename(st.path, st.path+".broken")
		} else {
			st.s = s
		}
	}
	st.s.Normalize()
	return st
}

// Get returns a copy of the settings.
func (st *Store) Get() Settings {
	st.mu.Lock()
	defer st.mu.Unlock()
	s := st.s
	s.IgnoredBundleIDs = slices.Clone(s.IgnoredBundleIDs)
	s.MoveToTopSkipFavoriteTabs = slices.Clone(s.MoveToTopSkipFavoriteTabs)
	return s
}

// Set replaces the settings (normalized) and saves them.
func (st *Store) Set(s Settings) (Settings, error) {
	s.Normalize()
	st.mu.Lock()
	st.s = s
	err := st.saveLocked()
	st.mu.Unlock()
	return st.Get(), err
}

// Update changes the settings with f and saves them.
func (st *Store) Update(f func(*Settings)) (Settings, error) {
	s := st.Get()
	f(&s)
	return st.Set(s)
}

func (st *Store) saveLocked() error {
	if st.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(st.s, "", "  ")
	if err != nil {
		return err
	}
	if err := WriteAtomic(st.path, append(b, '\n')); err != nil {
		return fmt.Errorf("saving settings: %w", err)
	}
	return nil
}

// WriteAtomic writes file via a temp file in its directory and a rename.
func WriteAtomic(file string, b []byte) error {
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(file)+"-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), file)
}
