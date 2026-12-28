package app

import (
	"slices"
	"time"

	"github.com/liamhess/clipiary/internal/capture"
	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
)

// HistoryEvent says the history changed (its generation): the frontend asks for its view again.
const HistoryEvent = "cl:history"

// HistoryTab is the tab of all items; the others are favorite tabs by name.
const HistoryTab = ""

// Row is an item as the list shows it.
type Row struct {
	ID string `json:"id"`
	// Text: the first 300 characters on one line.
	Text string `json:"text"`
	// Match: the text around the search's matches, when the row's lines don't show them (history.Item.Excerpt).
	Match     []string  `json:"match,omitempty"`
	Source    string    `json:"source"`
	AppName   string    `json:"appName"`
	BundleID  string    `json:"bundleID,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	Tabs      []string  `json:"tabs"`
	Monospace bool      `json:"monospace,omitempty"`
	Image     bool      `json:"image,omitempty"`
	// Format: "rtf" or "html" when the item has a rich form (RTF wins, as in v1).
	Format       string             `json:"format,omitempty"`
	Chars        int                `json:"chars"`
	PasteCount   int                `json:"pasteCount"`
	WasPasted    bool               `json:"wasPasted,omitempty"`
	Shortcut     *settings.Shortcut `json:"shortcut,omitempty"`
	Description  string             `json:"description,omitempty"`
	ReferenceURL string             `json:"referenceURL,omitempty"`
	Separator    bool               `json:"separator,omitempty"`
}

// TabCount is a tab and how many items match the search in it.
type TabCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// View is the first rows of a tab, filtered by the search.
type View struct {
	Generation uint64 `json:"generation"`
	Tab        string `json:"tab"`
	Query      string `json:"query"`
	// Total matching rows (Rows has at most the limit asked for).
	Total int        `json:"total"`
	Rows  []Row      `json:"rows"`
	Tabs  []TabCount `json:"tabs"`
	// MaxPasteCount among the matching rows: the paste count bar's scale.
	MaxPasteCount int `json:"maxPasteCount"`
}

func row(it *history.Item) Row {
	r := Row{
		ID: it.ID, Text: it.Display(), Source: string(it.Source), AppName: it.AppName, BundleID: it.BundleID,
		CreatedAt: it.CreatedAt, Tabs: it.FavoriteTabs, Monospace: it.Monospace, Image: it.IsImage(), Chars: it.Chars(),
		PasteCount: it.PasteCount, WasPasted: it.WasPasted, Description: it.SnippetDescription,
		ReferenceURL: it.ReferenceURL, Separator: it.IsSeparator,
	}
	switch {
	case len(it.RTFData) > 0:
		r.Format = "rtf"
	case it.HTMLData != "":
		r.Format = "html"
	}
	if it.ShortcutKeyCode != nil && it.ShortcutModifiers != nil {
		r.Shortcut = &settings.Shortcut{KeyCode: *it.ShortcutKeyCode, Modifiers: *it.ShortcutModifiers}
	}
	return r
}

// View returns tab's items matching query (every space-separated term, in
// text, app, bundle ID or description), the first limit of them. History is
// newest first without separators; a favorite tab is in its custom order.
// width is about how many characters a row's line shows, for Row.Match (0: none).
func (a *App) View(tab, query string, limit, width int) View {
	terms := history.Terms(query)
	at := make([]int, len(terms))
	// where the terms are in the items whose rows may hide them
	deep := map[*history.Item][]int{}
	lines := a.Settings.Get().ItemLineLimit
	shown := min(width*lines, history.DisplayCap)
	note := func(it *history.Item) {
		for i, t := range terms {
			if width > 0 && at[i]+len(t) > shown {
				deep[it] = slices.Clone(at)
				return
			}
		}
	}
	tabs := a.Favorites.Names()
	v := View{Tab: tab, Query: query, Rows: []Row{}}
	counts := make(map[string]int, len(tabs)+1)
	var matched []*history.Item
	a.History.Read(func(items []*history.Item, gen uint64) {
		v.Generation = gen
		var inTab []*history.Item
		for _, it := range items {
			if !it.Find(terms, at) {
				continue
			}
			if !it.IsSeparator {
				counts[HistoryTab]++
			}
			for _, t := range it.FavoriteTabs {
				counts[t]++
			}
			switch {
			case tab == HistoryTab && !it.IsSeparator:
				if len(matched) < limit {
					note(it)
				}
				matched = append(matched, it)
			case tab != HistoryTab && it.InTab(tab):
				note(it)
				inTab = append(inTab, it)
			}
		}
		if tab != HistoryTab {
			matched = history.CustomOrder(inTab)
		}
		v.Total = len(matched)
		for i, it := range matched {
			v.MaxPasteCount = max(v.MaxPasteCount, it.PasteCount)
			if i < limit {
				r := row(it)
				if at, ok := deep[it]; ok {
					r.Match = it.Excerpt(terms, at, width, lines)
				}
				v.Rows = append(v.Rows, r)
			}
		}
	})
	v.Tabs = append(v.Tabs, TabCount{Name: "History", Count: counts[HistoryTab]})
	for _, t := range tabs {
		v.Tabs = append(v.Tabs, TabCount{Name: t, Count: counts[t]})
	}
	return v
}

// Copy puts an item on the clipboard, without pasting it (a click on a row, v1).
func (a *App) Copy(id string, plain bool) error {
	it, ok := a.History.Get(id)
	if !ok {
		return errNoItem
	}
	f := capture.Rich
	if plain {
		f = capture.Plain
	}
	return a.Capture.Restore(it, f, a.readImage)
}

// Delete removes an item.
func (a *App) Delete(id string) { a.History.Delete(id) }

// ClearHistory removes every item not in a favorite tab.
func (a *App) ClearHistory() { a.History.ClearNonFavorites() }
