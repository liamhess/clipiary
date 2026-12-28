// Package history is the clipboard history: its items, v1's rules for adding,
// deduplicating and trimming them, and their file (history.json, v1's JSON
// keys, so v1's file reads as is: see Spec.md §2).
package history

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Source says how an item was captured.
type Source string

const (
	FromClipboard    Source = "clipboard"
	FromCopyOnSelect Source = "copyOnSelect"
	// FromConfig: a seeded favorite entry (v1: "restored").
	FromConfig Source = "restored"
)

// Item is one history entry, in v1's JSON form.
type Item struct {
	ID                 string    `json:"id"`
	Text               string    `json:"text"`
	Source             Source    `json:"source"`
	AppName            string    `json:"appName"`
	BundleID           string    `json:"bundleID,omitempty"`
	CreatedAt          time.Time `json:"createdAt"`
	FavoriteTabs       []string  `json:"favoriteTabs"`
	Monospace          bool      `json:"monospace"`
	ImageFileName      string    `json:"imageFileName,omitempty"`
	ImageHash          string    `json:"imageHash,omitempty"`
	WasPasted          bool      `json:"wasPasted"`
	PasteCount         int       `json:"pasteCount"`
	ShortcutKeyCode    *int      `json:"shortcutKeyCode,omitempty"`
	ShortcutModifiers  *int      `json:"shortcutModifiers,omitempty"`
	SortIndex          *float64  `json:"sortIndex,omitempty"`
	SnippetDescription string    `json:"snippetDescription,omitempty"`
	ReferenceURL       string    `json:"referenceURL,omitempty"`
	IsSeparator        bool      `json:"isSeparator"`
	RTFData            []byte    `json:"rtfData,omitempty"`
	HTMLData           string    `json:"htmlData,omitempty"`

	// derived (rebuild): what search matches and the row shows
	corpus  []byte
	display string
	count   int
}

// UnmarshalJSON reads v1's items too: the legacy isFavorite flag (the tab
// "Favorites"), and fields older versions didn't write.
func (it *Item) UnmarshalJSON(b []byte) error {
	type plain Item
	aux := struct {
		*plain
		IsFavorite *bool `json:"isFavorite"`
	}{plain: (*plain)(it)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	if it.FavoriteTabs == nil && aux.IsFavorite != nil && *aux.IsFavorite {
		it.FavoriteTabs = []string{"Favorites"}
	}
	it.normalize()
	return nil
}

func (it *Item) normalize() {
	if it.FavoriteTabs == nil {
		it.FavoriteTabs = []string{}
	}
	slices.Sort(it.FavoriteTabs)
	it.FavoriteTabs = slices.Compact(it.FavoriteTabs)
	it.rebuild()
}

// DisplayCap is how many characters of the text a row shows (v1's displayText).
const DisplayCap = 300

func (it *Item) rebuild() {
	d, n := it.Text, 0
	for i := range d {
		if n == DisplayCap {
			d = d[:i]
			break
		}
		n++
	}
	it.display = strings.TrimSpace(strings.ReplaceAll(d, "\n", " "))
	it.count = utf8.RuneCountInString(it.Text)
	it.corpus = []byte(strings.ToLower(it.Text + it.corpusTail()))
}

// corpusTail is what search matches besides the text.
func (it *Item) corpusTail() string {
	return "\n" + it.AppName + "\n" + it.BundleID + "\n" + it.SnippetDescription
}

// Display is the start of the text on one line.
func (it *Item) Display() string { return it.display }

// Chars is the text's length in characters.
func (it *Item) Chars() int { return it.count }

// IsImage: the item is a copied image (its text describes it).
func (it *Item) IsImage() bool { return it.ImageFileName != "" }

// IsFavorite: the item is in a favorite tab (never trimmed).
func (it *Item) IsFavorite() bool { return len(it.FavoriteTabs) > 0 }

// InTab: the item is in favorite tab name.
func (it *Item) InTab(name string) bool { return slices.Contains(it.FavoriteTabs, name) }

// Find reports whether every term (lowercased) is in the text, app name, bundle
// ID or description, and sets at[i] to where term i is first (for Excerpt).
func (it *Item) Find(terms [][]byte, at []int) bool {
	for i, t := range terms {
		if at[i] = bytes.Index(it.corpus, t); at[i] < 0 {
			return false
		}
	}
	return true
}

// Terms splits a query into lowercased terms (v1: on spaces, all must match).
func Terms(query string) [][]byte {
	var out [][]byte
	for f := range strings.FieldsSeq(strings.ToLower(query)) {
		out = append(out, []byte(f))
	}
	return out
}

func (it *Item) clone() *Item {
	c := *it
	c.FavoriteTabs = slices.Clone(it.FavoriteTabs)
	return &c
}
