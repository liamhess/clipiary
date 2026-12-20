package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/liamhess/clipiary/internal/favorites"
	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
)

// Favorites: tabs, membership, the picker's edits, separators, order (Spec.md §3).

// changed tells the frontend to fetch its view again (tab changes that leave the items as they are).
func (a *App) changed() { a.Emit.Emit(HistoryEvent, a.History.Generation()) }

// AddTab adds a favorite tab, returning its (trimmed) name.
func (a *App) AddTab(name string) (string, error) {
	n, err := a.Favorites.Add(name)
	if err == nil {
		a.changed()
	}
	return n, err
}

// RenameTab renames a tab on the items and in "not for favorites" too.
func (a *App) RenameTab(old, name string) (string, error) {
	n, err := a.Favorites.Rename(old, name)
	if err != nil || n == old {
		return n, err
	}
	a.History.RenameTab(old, n)
	a.updateSkipTabs(func(tabs []string) []string {
		if i := slices.Index(tabs, old); i >= 0 {
			tabs[i] = n
		}
		return tabs
	})
	a.changed()
	return n, nil
}

// MoveTab moves a tab left (-1) or right (+1).
func (a *App) MoveTab(name string, delta int) error {
	err := a.Favorites.Move(name, delta)
	if err == nil {
		a.changed()
	}
	return err
}

// DeleteTab removes a tab: its items stay, without it.
func (a *App) DeleteTab(name string) error {
	if err := a.Favorites.Delete(name); err != nil {
		return err
	}
	a.History.RemoveTab(name)
	a.updateSkipTabs(func(tabs []string) []string { return slices.DeleteFunc(tabs, func(t string) bool { return t == name }) })
	a.changed()
	return nil
}

func (a *App) updateSkipTabs(f func([]string) []string) {
	s := a.Settings.Get()
	if s.MoveToTopSkipFavoriteTabs == nil {
		return
	}
	s.MoveToTopSkipFavoriteTabs = f(s.MoveToTopSkipFavoriteTabs)
	_, _ = a.SetSettings(s)
}

var errSeeded = errors.New("This entry comes from the tab's configuration and stays in it.")

// ToggleFavorite puts an item into tab or takes it out (not out of the tab its config entry seeds).
func (a *App) ToggleFavorite(id, tab string) error {
	it, ok := a.History.Get(id)
	if !ok {
		return errNoItem
	}
	if !slices.Contains(a.Favorites.Names(), tab) {
		return favorites.ErrNoTab
	}
	if it.InTab(tab) && a.Favorites.Seeded(it.Text, tab) {
		return errSeeded
	}
	a.History.ToggleTab(id, tab)
	return nil
}

// ItemDetails is what the favorites picker edits.
type ItemDetails struct {
	ID           string             `json:"id"`
	Text         string             `json:"text"`
	Tabs         []string           `json:"tabs"`
	LockedTabs   []string           `json:"lockedTabs"`
	Monospace    bool               `json:"monospace"`
	Description  string             `json:"description"`
	ReferenceURL string             `json:"referenceURL"`
	Shortcut     *settings.Shortcut `json:"shortcut,omitempty"`
	Image        bool               `json:"image,omitempty"`
}

// ItemDetails returns an item for the picker.
func (a *App) ItemDetails(id string) (ItemDetails, error) {
	it, ok := a.History.Get(id)
	if !ok {
		return ItemDetails{}, errNoItem
	}
	d := ItemDetails{ID: it.ID, Text: it.Text, Tabs: it.FavoriteTabs, LockedTabs: []string{}, Monospace: it.Monospace,
		Description: it.SnippetDescription, ReferenceURL: it.ReferenceURL, Image: it.IsImage()}
	for _, t := range it.FavoriteTabs {
		if a.Favorites.Seeded(it.Text, t) {
			d.LockedTabs = append(d.LockedTabs, t)
		}
	}
	if it.ShortcutKeyCode != nil && it.ShortcutModifiers != nil {
		d.Shortcut = &settings.Shortcut{KeyCode: *it.ShortcutKeyCode, Modifiers: *it.ShortcutModifiers}
	}
	return d, nil
}

var errEmptyText = errors.New("The text can't be empty.")

// SetItemText replaces an item's text (trimmed; not empty).
func (a *App) SetItemText(id, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return errEmptyText
	}
	a.History.Edit(id, func(it *history.Item) bool {
		if it.IsImage() || it.Text == text {
			return false
		}
		it.Text = text
		return true
	})
	return nil
}

// SetItemDescription sets the description ("" = none).
func (a *App) SetItemDescription(id, text string) {
	text = strings.TrimSpace(text)
	a.History.Edit(id, func(it *history.Item) bool {
		if it.SnippetDescription == text {
			return false
		}
		it.SnippetDescription = text
		return true
	})
}

// SetItemReferenceURL sets the reference URL ("" = none).
func (a *App) SetItemReferenceURL(id, url string) {
	url = strings.TrimSpace(url)
	a.History.Edit(id, func(it *history.Item) bool {
		if it.ReferenceURL == url {
			return false
		}
		it.ReferenceURL = url
		return true
	})
}

// ToggleItemMonospace switches the console font for an item.
func (a *App) ToggleItemMonospace(id string) {
	a.History.Edit(id, func(it *history.Item) bool { it.Monospace = !it.Monospace; return true })
}

// ShortcutsEvent: the item shortcuts changed (the global hotkeys are registered again).
const ShortcutsEvent = "cl:shortcuts"

// SetItemShortcut gives an item a global shortcut (nil removes it). It
// needs a modifier and a key that isn't one, and mustn't be taken.
func (a *App) SetItemShortcut(id string, sc *settings.Shortcut) error {
	if sc != nil {
		if err := a.ShortcutConflict(*sc, id); err != nil {
			return err
		}
	}
	a.History.Edit(id, func(it *history.Item) bool {
		if sc == nil {
			if it.ShortcutKeyCode == nil {
				return false
			}
			it.ShortcutKeyCode, it.ShortcutModifiers = nil, nil
			return true
		}
		k, m := sc.KeyCode, sc.Modifiers&settings.AllModifiers
		it.ShortcutKeyCode, it.ShortcutModifiers = &k, &m
		return true
	})
	if a.OnShortcuts != nil {
		a.OnShortcuts()
	}
	return nil
}

// modifierKeys are the key codes of ⌘⇧⌥⌃, Caps Lock and Fn (not a shortcut's key).
var modifierKeys = []int{54, 55, 56, 57, 58, 59, 60, 61, 62, 63}

// ShortcutConflict says why sc can't be item except's global shortcut (nil: it can).
func (a *App) ShortcutConflict(sc settings.Shortcut, except string) error {
	m := sc.Modifiers & settings.AllModifiers
	if m == 0 || slices.Contains(modifierKeys, sc.KeyCode) {
		return errors.New("A shortcut needs ⌘, ⌥, ⌃ or ⇧ and another key.")
	}
	sc.Modifiers = m
	s := a.Settings.Get()
	switch sc {
	case s.GlobalHotKey:
		return errors.New("Already used to open Clipiary")
	case s.QuickPasteHotKey:
		return errors.New("Already used for quick paste")
	case s.GlobalAltPasteHotKey:
		return errors.New("Already used for the alternate paste")
	}
	var taken error
	a.History.Read(func(items []*history.Item, _ uint64) {
		for _, it := range items {
			if it.ID != except && it.ShortcutKeyCode != nil && it.ShortcutModifiers != nil &&
				*it.ShortcutKeyCode == sc.KeyCode && *it.ShortcutModifiers&settings.AllModifiers == m {
				taken = fmt.Errorf("Already assigned to %q", runePrefix(it.Display(), 20))
				return
			}
		}
	})
	return taken
}

// InsertSeparator adds a separator to tab below item after, returning its id.
func (a *App) InsertSeparator(after, tab string) string {
	return a.History.InsertSeparator(after, tab).ID
}

// RenameSeparator names a separator ("" = a plain line).
func (a *App) RenameSeparator(id, name string) {
	name = strings.TrimSpace(name)
	a.History.Edit(id, func(it *history.Item) bool {
		if !it.IsSeparator || it.Text == name {
			return false
		}
		it.Text = name
		return true
	})
}

// MoveItem moves an item to position to in tab's order (drag and drop).
func (a *App) MoveItem(id, tab string, to int) { a.History.MoveItem(id, tab, to) }

// Seed puts the config's entries into their tabs and adds tabs items name
// but the config lacks (v1, at every start).
func Seed(a *App) {
	var used []string
	a.History.Read(func(items []*history.Item, _ uint64) {
		for _, it := range items {
			used = append(used, it.FavoriteTabs...)
		}
	})
	slices.Sort(used)
	_ = a.Favorites.EnsureTabs(slices.Compact(used))
	for _, t := range a.Favorites.Tabs() {
		var seeds []history.Seed
		for _, e := range t.Entries {
			seeds = append(seeds, history.Seed{Text: e.Text, Monospace: e.Monospace})
		}
		if len(seeds) > 0 {
			a.History.SeedEntries(t.Name, seeds)
		}
	}
}
