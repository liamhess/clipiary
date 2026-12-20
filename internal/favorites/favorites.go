// Package favorites is the list of favorite tabs: their names, order and the
// entries seeded into them (v1's config.json, see Spec.md §12), saved as
// favorites.json in the data directory.
package favorites

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/liamhess/clipiary/internal/settings"
)

// File is the tab list in the data directory.
const File = "favorites.json"

// DefaultTab is the one tab there is without a configuration.
const DefaultTab = "Favorites"

// Entry is a seeded item: text always in its tab.
type Entry struct {
	Text      string `json:"text"`
	Monospace bool   `json:"monospace,omitempty"`
}

// UnmarshalJSON takes v1's forms too: "text", or {"text": "...", "monospace": true}.
func (e *Entry) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*e = Entry{Text: s}
		return nil
	}
	type plain Entry
	return json.Unmarshal(b, (*plain)(e))
}

// Tab is a favorite tab.
type Tab struct {
	Name    string  `json:"name"`
	Entries []Entry `json:"entries,omitempty"`
}

// Config is the file: v1's config.json has the same form ({"favorites": [...]}).
type Config struct {
	Favorites []Tab `json:"favorites"`
}

// Parse reads a config (v2's favorites.json, or v1's config.json).
func Parse(b []byte) (Config, error) {
	var c Config
	err := json.Unmarshal(b, &c)
	return c, err
}

// Store holds the tabs; safe for concurrent use.
type Store struct {
	mu   sync.Mutex
	path string
	tabs []Tab
}

// Open reads dir's tabs ("" = in memory). Without a file, or with an
// empty or invalid one, there is the one tab "Favorites" (not saved until changed).
func Open(dir string) *Store {
	s := &Store{}
	if dir != "" {
		s.path = filepath.Join(dir, File)
		b, err := os.ReadFile(s.path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			log.Printf("favorites: %v", err)
		default:
			if c, err := Parse(b); err != nil {
				log.Printf("favorites: %s is invalid: %v", s.path, err)
			} else {
				s.tabs = Clean(c.Favorites)
			}
		}
	}
	if len(s.tabs) == 0 {
		s.tabs = []Tab{{Name: DefaultTab}}
	}
	return s
}

// Clean drops nameless and duplicate tabs (names trimmed).
func Clean(tabs []Tab) []Tab {
	var out []Tab
	for _, t := range tabs {
		t.Name = strings.TrimSpace(t.Name)
		if t.Name == "" || slices.ContainsFunc(out, func(o Tab) bool { return o.Name == t.Name }) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// Tabs returns the tabs, in order.
func (s *Store) Tabs() []Tab {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.tabs)
}

// Names returns the tab names, in order.
func (s *Store) Names() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, t := range s.tabs {
		out = append(out, t.Name)
	}
	return out
}

// Set replaces the tabs and saves them.
func (s *Store) Set(tabs []Tab) error {
	tabs = Clean(tabs)
	if len(tabs) == 0 {
		tabs = []Tab{{Name: DefaultTab}}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tabs = tabs
	if s.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(Config{Favorites: s.tabs}, "", "  ")
	if err != nil {
		return err
	}
	return settings.WriteAtomic(s.path, append(b, '\n'))
}

// EnsureTabs adds tabs named by items but missing here (v1's restoreMissingTabs).
func (s *Store) EnsureTabs(names []string) error {
	tabs := s.Tabs()
	added := false
	for _, n := range names {
		if !slices.ContainsFunc(tabs, func(t Tab) bool { return t.Name == n }) {
			tabs = append(tabs, Tab{Name: n})
			added = true
		}
	}
	if !added {
		return nil
	}
	return s.Set(tabs)
}
