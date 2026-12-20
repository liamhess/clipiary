package history

import (
	"cmp"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/liamhess/clipiary/internal/settings"
)

// File is the history in the data directory; ImagesDir holds the copied images.
const (
	File      = "history.json"
	ImagesDir = "images"
)

// writeDelay debounces writes (v1: 0.5s).
const writeDelay = 500 * time.Millisecond

// Store holds the items, newest first; safe for concurrent use. Every change
// is written after writeDelay, and at once by Flush (quitting).
type Store struct {
	mu    sync.Mutex
	dir   string // "" = in memory only
	items []*Item
	gen   uint64
	timer *time.Timer
	dirty bool
	// OnChange runs after every change (outside the lock), with the new generation.
	OnChange func(gen uint64)
	now      func() time.Time
}

// Open reads dir's history ("" = in memory). A file that can't be read is
// moved aside (history.json.broken) rather than overwritten: v1 lost the
// history then.
func Open(dir string) *Store {
	s := &Store{dir: dir, now: time.Now}
	if dir == "" {
		return s
	}
	b, err := os.ReadFile(filepath.Join(dir, File))
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		log.Printf("history: %v", err)
	default:
		items, err := Decode(b)
		if err != nil {
			log.Printf("history: %s is invalid (%v), starting empty; the file is kept as %s.broken", File, err, File)
			_ = os.Rename(filepath.Join(dir, File), filepath.Join(dir, File+".broken"))
		}
		s.items = items
	}
	sortByRecency(s.items)
	return s
}

// FileSize is the history file's size in bytes (0 without one).
func (s *Store) FileSize() int64 {
	if s.dir == "" {
		return 0
	}
	fi, err := os.Stat(filepath.Join(s.dir, File))
	if err != nil {
		return 0
	}
	return fi.Size()
}

// Exists reports whether dir has a history file (else: a first launch).
func Exists(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, File))
	return err == nil
}

// Decode reads a history file (v2's, or v1's: the same form).
func Decode(b []byte) ([]*Item, error) {
	var items []*Item
	if err := json.Unmarshal(b, &items); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(items, func(it *Item) bool { return it == nil || it.ID == "" }), nil
}

func sortByRecency(items []*Item) {
	slices.SortStableFunc(items, func(a, b *Item) int { return b.CreatedAt.Compare(a.CreatedAt) })
}

// NewID makes an item id (a UUID, as v1's).
func NewID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%X-%X-%X-%X-%X", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Generation counts the changes: a view is stale when it differs.
func (s *Store) Generation() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gen
}

// Len is the number of items.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.items)
}

// Snapshot returns copies of all items, newest first.
func (s *Store) Snapshot() []*Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Item, len(s.items))
	for i, it := range s.items {
		out[i] = it.clone()
	}
	return out
}

// Read runs f with the items (newest first) and their generation under the
// lock: f must not keep or change them, nor call the store.
func (s *Store) Read(f func(items []*Item, gen uint64)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(s.items, s.gen)
}

// Get returns a copy of the item with id.
func (s *Store) Get(id string) (*Item, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if it := s.find(id); it != nil {
		return it.clone(), true
	}
	return nil, false
}

func (s *Store) find(id string) *Item {
	for _, it := range s.items {
		if it.ID == id {
			return it
		}
	}
	return nil
}

// change runs f under the lock and, if it changed anything, schedules the write and tells OnChange.
func (s *Store) change(f func() bool) {
	s.mu.Lock()
	if !f() {
		s.mu.Unlock()
		return
	}
	s.gen++
	gen := s.gen
	s.dirty = true
	if s.dir != "" {
		if s.timer == nil {
			s.timer = time.AfterFunc(writeDelay, func() { _ = s.Flush() })
		} else {
			s.timer.Reset(writeDelay)
		}
	}
	on := s.OnChange
	s.mu.Unlock()
	if on != nil {
		on(gen)
	}
}

// Flush writes pending changes now.
func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
	}
	if !s.dirty || s.dir == "" {
		return nil
	}
	b, err := json.MarshalIndent(s.items, "", " ")
	if err != nil {
		return err
	}
	if err := settings.WriteAtomic(filepath.Join(s.dir, File), b); err != nil {
		log.Printf("history: saving: %v", err)
		return err
	}
	s.dirty = false
	return nil
}

// Replace sets all items (the import), newest first.
func (s *Store) Replace(items []*Item) {
	s.change(func() bool {
		s.items = slices.Clone(items)
		sortByRecency(s.items)
		return true
	})
}

// Add puts item at the top (v1's HistoryStore.add): a duplicate (the same
// text, or image, from the same app) moves up instead, keeping its id,
// favorites, paste count, shortcut and description. Then the history is
// trimmed to limit.
func (s *Store) Add(item *Item, limit int) {
	item.normalize()
	s.change(func() bool {
		i := slices.IndexFunc(s.items, func(e *Item) bool {
			if item.IsImage() {
				return e.ImageHash != "" && e.ImageHash == item.ImageHash && e.BundleID == item.BundleID
			}
			return !e.IsImage() && e.Text == item.Text && e.BundleID == item.BundleID
		})
		if i < 0 {
			s.items = slices.Insert(s.items, 0, item)
		} else {
			e := s.items[i]
			s.items = slices.Delete(s.items, i, i+1)
			e.CreatedAt, e.Source, e.AppName, e.BundleID = item.CreatedAt, item.Source, item.AppName, item.BundleID
			e.rebuild()
			// an image copied again: the file it already has stays, the new one goes
			if item.IsImage() && item.ImageFileName != e.ImageFileName {
				s.removeImage(item.ImageFileName)
			}
			s.items = slices.Insert(s.items, 0, e)
		}
		s.trimLocked(limit)
		return true
	})
}

// Trim enforces limit (the setting changed).
func (s *Store) Trim(limit int) {
	s.change(func() bool { return s.trimLocked(limit) })
}

// trimLocked: favorites always stay; the newest non-favorites fill the rest of
// limit, where separators don't count (v1).
func (s *Store) trimLocked(limit int) bool {
	favorites := 0
	for _, it := range s.items {
		if it.IsFavorite() && !it.IsSeparator {
			favorites++
		}
	}
	room := max(0, limit-favorites)
	kept := s.items[:0:0]
	removed := false
	for _, it := range s.items { // newest first
		if it.IsFavorite() || room > 0 {
			if !it.IsFavorite() {
				room--
			}
			kept = append(kept, it)
			continue
		}
		s.removeImage(it.ImageFileName)
		removed = true
	}
	s.items = kept
	return removed
}

// Delete removes an item (and its image).
func (s *Store) Delete(id string) {
	s.change(func() bool {
		i := slices.IndexFunc(s.items, func(e *Item) bool { return e.ID == id })
		if i < 0 {
			return false
		}
		s.removeImage(s.items[i].ImageFileName)
		s.items = slices.Delete(s.items, i, i+1)
		return true
	})
}

// ClearNonFavorites removes everything not in a favorite tab.
func (s *Store) ClearNonFavorites() {
	s.change(func() bool {
		n := len(s.items)
		s.items = slices.DeleteFunc(s.items, func(e *Item) bool {
			if e.IsFavorite() {
				return false
			}
			s.removeImage(e.ImageFileName)
			return true
		})
		return len(s.items) != n
	})
}

// MarkPasted counts a paste of the item.
func (s *Store) MarkPasted(id string) {
	s.change(func() bool {
		it := s.find(id)
		if it == nil {
			return false
		}
		it.WasPasted = true
		it.PasteCount++
		return true
	})
}

// MoveToTop makes the item the newest. Its favorite tabs keep their custom
// order: every item sharing one of them gets an explicit sort index first.
func (s *Store) MoveToTop(id string) {
	s.change(func() bool {
		it := s.find(id)
		if it == nil {
			return false
		}
		if it.IsFavorite() {
			var shared []*Item
			for _, e := range s.items {
				if slices.ContainsFunc(e.FavoriteTabs, it.InTab) {
					shared = append(shared, e)
				}
			}
			for pos, e := range CustomOrder(shared) {
				v := float64(pos) * 100
				e.SortIndex = &v
			}
		}
		it.CreatedAt = s.now()
		sortByRecency(s.items)
		return true
	})
}

// CustomOrder is a favorite tab's order: items without a sort index first
// (newest first), then by sort index.
func CustomOrder(items []*Item) []*Item {
	out := slices.Clone(items)
	slices.SortStableFunc(out, func(a, b *Item) int {
		switch {
		case a.SortIndex == nil && b.SortIndex == nil:
			return b.CreatedAt.Compare(a.CreatedAt)
		case a.SortIndex == nil:
			return -1
		case b.SortIndex == nil:
			return 1
		}
		return cmp.Compare(*a.SortIndex, *b.SortIndex)
	})
	return out
}

// ImagePath is where an item's image file is.
func (s *Store) ImagePath(name string) string {
	if s.dir == "" || name == "" || filepath.Base(name) != name {
		return ""
	}
	return filepath.Join(s.dir, ImagesDir, name)
}

// SaveImage stores a copied image's PNG, returning its file name.
func (s *Store) SaveImage(png []byte) (string, error) {
	name := NewID() + ".png"
	if s.dir == "" {
		return name, nil
	}
	if err := settings.WriteAtomic(s.ImagePath(name), png); err != nil {
		return "", err
	}
	return name, nil
}

func (s *Store) removeImage(name string) {
	if p := s.ImagePath(name); p != "" {
		_ = os.Remove(p)
	}
}
