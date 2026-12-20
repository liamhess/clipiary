package history

import (
	"slices"
	"strings"
)

// ToggleTab puts the item into favorite tab, or takes it out.
func (s *Store) ToggleTab(id, tab string) {
	s.change(func() bool {
		it := s.find(id)
		if it == nil {
			return false
		}
		if i := slices.Index(it.FavoriteTabs, tab); i >= 0 {
			it.FavoriteTabs = slices.Delete(it.FavoriteTabs, i, i+1)
		} else {
			it.FavoriteTabs = append(it.FavoriteTabs, tab)
			slices.Sort(it.FavoriteTabs)
		}
		return true
	})
}

// Edit changes the item with f (text, description, URL, monospace,
// shortcut); false from f means nothing changed.
func (s *Store) Edit(id string, f func(*Item) bool) bool {
	done := false
	s.change(func() bool {
		it := s.find(id)
		if it == nil || !f(it) {
			return false
		}
		it.rebuild()
		done = true
		return true
	})
	return done
}

// RenameTab renames a favorite tab on every item.
func (s *Store) RenameTab(old, name string) {
	s.change(func() bool {
		changed := false
		for _, it := range s.items {
			if i := slices.Index(it.FavoriteTabs, old); i >= 0 {
				it.FavoriteTabs[i] = name
				slices.Sort(it.FavoriteTabs)
				it.FavoriteTabs = slices.Compact(it.FavoriteTabs)
				changed = true
			}
		}
		return changed
	})
}

// RemoveTab takes a deleted tab off every item (they stay in the history);
// its separators go, as they belonged to the tab only.
func (s *Store) RemoveTab(tab string) {
	s.change(func() bool {
		changed := false
		s.items = slices.DeleteFunc(s.items, func(it *Item) bool {
			i := slices.Index(it.FavoriteTabs, tab)
			if i < 0 {
				return false
			}
			changed = true
			it.FavoriteTabs = slices.Delete(it.FavoriteTabs, i, i+1)
			return it.IsSeparator && len(it.FavoriteTabs) == 0
		})
		return changed
	})
}

// tabItems is a tab's items in its custom order (under the lock).
func (s *Store) tabItems(tab string) []*Item {
	var in []*Item
	for _, it := range s.items {
		if it.InTab(tab) {
			in = append(in, it)
		}
	}
	return CustomOrder(in)
}

// freezeOrder gives every item of the tab an explicit sort index in its current order.
func freezeOrder(ordered []*Item) {
	for pos, it := range ordered {
		v := float64(pos) * 100
		it.SortIndex = &v
	}
}

// InsertSeparator adds a separator to tab right after item after (v1:
// midway between it and the next), returning it.
func (s *Store) InsertSeparator(after, tab string) *Item {
	sep := &Item{ID: NewID(), Source: FromConfig, CreatedAt: s.now(), FavoriteTabs: []string{tab}, IsSeparator: true}
	sep.normalize()
	s.change(func() bool {
		ordered := s.tabItems(tab)
		freezeOrder(ordered)
		at := slices.IndexFunc(ordered, func(it *Item) bool { return it.ID == after })
		if at < 0 {
			at = len(ordered) - 1
		}
		var anchor, next float64
		if at >= 0 {
			anchor = *ordered[at].SortIndex
		}
		next = anchor + 100
		if at+1 < len(ordered) {
			next = *ordered[at+1].SortIndex
		}
		v := (anchor + next) / 2
		sep.SortIndex = &v
		s.items = slices.Insert(s.items, 0, sep)
		return true
	})
	return sep.clone()
}

// MoveItem moves an item to position to in tab's order (v1's reorder:
// every item gets an explicit sort index, the moved one a fractional one between its new neighbors).
func (s *Store) MoveItem(id, tab string, to int) {
	s.change(func() bool {
		ordered := s.tabItems(tab)
		from := slices.IndexFunc(ordered, func(it *Item) bool { return it.ID == id })
		if from < 0 || from == to {
			return false
		}
		freezeOrder(ordered)
		moved := ordered[from]
		rest := slices.Delete(slices.Clone(ordered), from, from+1)
		at := to
		if from < to {
			at--
		}
		at = min(max(at, 0), len(rest))
		var v float64
		switch {
		case len(rest) == 0:
			v = 0
		case at == 0:
			v = *rest[0].SortIndex - 100
		case at >= len(rest):
			v = *rest[len(rest)-1].SortIndex + 100
		default:
			v = (*rest[at-1].SortIndex + *rest[at].SortIndex) / 2
		}
		moved.SortIndex = &v
		return true
	})
}

// Seed is a config entry: text always in a tab.
type Seed struct {
	Text      string
	Monospace bool
}

// SeedEntries puts each entry into tab (v1's seedEntries, at every start):
// an item with that text joins the tab, else a new one ("Config") is made.
func (s *Store) SeedEntries(tab string, entries []Seed) {
	s.change(func() bool {
		changed := false
		for _, e := range entries {
			text := strings.TrimSpace(e.Text)
			if text == "" {
				continue
			}
			i := slices.IndexFunc(s.items, func(it *Item) bool { return it.Text == text })
			if i >= 0 {
				it := s.items[i]
				if !it.InTab(tab) {
					it.FavoriteTabs = append(it.FavoriteTabs, tab)
					slices.Sort(it.FavoriteTabs)
					changed = true
				}
				if e.Monospace && !it.Monospace {
					it.Monospace = true
					changed = true
				}
				continue
			}
			it := &Item{ID: NewID(), Text: text, Source: FromConfig, AppName: "Config", CreatedAt: s.now(), FavoriteTabs: []string{tab}, Monospace: e.Monospace}
			it.normalize()
			s.items = slices.Insert(s.items, 0, it)
			changed = true
		}
		if changed {
			sortByRecency(s.items)
		}
		return changed
	})
}

// ReplaceCopyOnSelectChain merges a new selection into the latest unpasted,
// unfavorited one from the same app when either text is a prefix of the
// other (selecting a word, then more): the item keeps its id and moves to the
// top with the new text (v1; v2 keeps its reference URL too). False: no such item.
func (s *Store) ReplaceCopyOnSelectChain(item *Item) bool {
	item.normalize()
	done := false
	s.change(func() bool {
		i := slices.IndexFunc(s.items, func(e *Item) bool {
			if e.Source != FromCopyOnSelect || e.WasPasted || e.IsFavorite() {
				return false
			}
			if item.BundleID != "" {
				return e.BundleID == item.BundleID
			}
			return e.BundleID == "" && e.AppName == item.AppName
		})
		if i < 0 {
			return false
		}
		e := s.items[i]
		if !strings.HasPrefix(e.Text, item.Text) && !strings.HasPrefix(item.Text, e.Text) {
			return false
		}
		s.items = slices.Delete(s.items, i, i+1)
		e.Text, e.AppName, e.BundleID, e.CreatedAt, e.Monospace = item.Text, item.AppName, item.BundleID, item.CreatedAt, item.Monospace
		e.rebuild()
		s.items = slices.Insert(s.items, 0, e)
		done = true
		return true
	})
	return done
}

// EvictUnusedSelections keeps only the newest limit copy-on-select items
// that were never pasted nor favorited (v1's "keep unused items").
func (s *Store) EvictUnusedSelections(limit int) {
	s.change(func() bool {
		n := 0
		before := len(s.items)
		s.items = slices.DeleteFunc(s.items, func(e *Item) bool { // newest first
			if e.Source != FromCopyOnSelect || e.WasPasted || e.IsFavorite() {
				return false
			}
			n++
			if n <= limit {
				return false
			}
			s.removeImage(e.ImageFileName)
			return true
		})
		return len(s.items) != before
	})
}

// MarkSelectionPasted counts a paste of the newest unpasted copy-on-select item with text (⌘V elsewhere).
func (s *Store) MarkSelectionPasted(text string) {
	s.change(func() bool {
		for _, e := range s.items {
			if e.Source == FromCopyOnSelect && !e.WasPasted && e.Text == text {
				e.WasPasted = true
				e.PasteCount++
				return true
			}
		}
		return false
	})
}
