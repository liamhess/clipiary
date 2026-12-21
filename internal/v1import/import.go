// Package v1import brings v1's data into v2 on v2's first start (Spec.md
// §2.2): the history and its images, the favorite tabs (config.json) and the
// settings (v1's UserDefaults). v1's files stay as they are, so going back
// to v1 still works; images are hard-linked, not moved.
package v1import

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/liamhess/clipiary/internal/favorites"
	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
)

// Report says what was imported.
type Report struct {
	Items, Images, MissingImages, Tabs int
	Settings                           bool
}

func (r Report) String() string {
	s := fmt.Sprintf("%d items (%d images", r.Items, r.Images)
	if r.MissingImages > 0 {
		s += fmt.Sprintf(", %d missing", r.MissingImages)
	}
	s += fmt.Sprintf("), %d tabs", r.Tabs)
	if r.Settings {
		s += ", the settings"
	}
	return s
}

// Needed: v2 has no history yet (its first start, or v1's data was never imported).
func Needed(v2Dir string) bool { return v2Dir != "" && !history.Exists(v2Dir) }

// Import reads v1's data directory (history.json, images/, config.json) and
// its defaults; settings only when withSettings (v2 has none of its own yet).
// The history is written at once: it marks the import as done.
func Import(v1Dir string, defaults map[string]any, withSettings bool, v2Dir string, h *history.Store, fav *favorites.Store, st *settings.Store) (Report, error) {
	var r Report
	items := []*history.Item{}
	if b, err := os.ReadFile(filepath.Join(v1Dir, history.File)); err == nil {
		if items, err = history.Decode(b); err != nil {
			return r, fmt.Errorf("v1's %s: %w", history.File, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return r, err
	}
	for _, it := range items {
		if !it.IsImage() {
			continue
		}
		if err := link(filepath.Join(v1Dir, history.ImagesDir, it.ImageFileName), h.ImagePath(it.ImageFileName)); err != nil {
			r.MissingImages++
			continue
		}
		r.Images++
	}
	r.Items = len(items)

	if b, err := os.ReadFile(filepath.Join(v1Dir, "config.json")); err == nil {
		if c, err := favorites.Parse(b); err == nil && len(favorites.Clean(c.Favorites)) > 0 {
			if err := fav.Set(c.Favorites); err != nil {
				return r, err
			}
		}
	}
	var used []string
	for _, it := range items {
		used = append(used, it.FavoriteTabs...)
	}
	slices.Sort(used)
	if err := fav.EnsureTabs(slices.Compact(used)); err != nil {
		return r, err
	}
	r.Tabs = len(fav.Names())

	if withSettings && len(defaults) > 0 {
		s := FromDefaults(defaults, st.Get(), fav.Names())
		if _, err := st.Set(s); err != nil {
			return r, err
		}
		r.Settings = true
	}
	// last: once the history is written, the import is done
	h.Replace(items)
	h.Trim(st.Get().HistoryLimit)
	return r, h.Flush()
}

// link puts a hard link of src at dst (a copy across volumes).
func link(src, dst string) error {
	if _, err := os.Stat(src); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	if os.Link(src, dst) == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// FromDefaults maps v1's UserDefaults onto base (keys v1 didn't write keep
// base's values). tabs are the favorite tabs, for v1's migration of
// "not for favorites" to the per-tab list.
func FromDefaults(d map[string]any, base settings.Settings, tabs []string) settings.Settings {
	s := base
	bools := map[string]*bool{
		"clipboardMonitoringEnabled": &s.ClipboardMonitoringEnabled, "copyOnSelectEnabled": &s.CopyOnSelectEnabled,
		"copyOnSelectSmartPasteEnabled": &s.CopyOnSelectSmartPasteEnabled, "moveToTopOnPaste": &s.MoveToTopOnPaste,
		"moveToTopSkipFavorites": &s.MoveToTopSkipFavorites, "showItemDetails": &s.ShowItemDetails,
		"showCharCountBadge": &s.ShowCharCountBadge, "alwaysShowSearch": &s.AlwaysShowSearch, "showAppIcons": &s.ShowAppIcons,
		"showFavoriteTabBadges": &s.ShowFavoriteTabBadges, "autoMonospaceFromTerminals": &s.AutoMonospaceFromTerminals,
		"isRichTextCaptureEnabled": &s.IsRichTextCaptureEnabled, "richTextPasteDefault": &s.RichTextPasteDefault,
	}
	for k, p := range bools {
		if v, ok := d[k].(bool); ok {
			*p = v
		}
	}
	ints := map[string]*int{
		"minimumSelectionLength": &s.MinimumSelectionLength, "copyOnSelectCooldownMilliseconds": &s.CopyOnSelectCooldownMilliseconds,
		"copyOnSelectBufferLimit": &s.CopyOnSelectBufferLimit, "historyLimit": &s.HistoryLimit,
		"panelWidth": &s.PanelWidth, "panelHeight": &s.PanelHeight, "itemLineLimit": &s.ItemLineLimit,
	}
	for k, p := range ints {
		if v, ok := d[k].(float64); ok {
			*p = int(v)
		}
	}
	strs := map[string]*string{
		"sizeBarScheme": &s.SizeBarScheme, "sizeBarThresholds": &s.SizeBarThresholds,
		"pasteCountBarScheme": &s.PasteCountBarScheme, "terminalBundleIDs": &s.TerminalBundleIDs,
		"selectedThemeID": &s.SelectedThemeID,
	}
	if len(d) > 0 {
		// v1 ran: without a choice it showed its "Default" theme, not v2's
		s.SelectedThemeID = "default"
	}
	for k, p := range strs {
		if v, ok := d[k].(string); ok {
			*p = v
		}
	}
	keys := map[string]*settings.Shortcut{
		"globalHotKey": &s.GlobalHotKey, "quickPasteHotKey": &s.QuickPasteHotKey, "globalAltPasteHotKey": &s.GlobalAltPasteHotKey,
		"localAltPasteHotKey": &s.LocalAltPasteHotKey, "localRawSourcePasteHotKey": &s.LocalRawSourcePasteHotKey,
		"localMarkdownPasteHotKey": &s.LocalMarkdownPasteHotKey, "localContextMenuHotKey": &s.LocalContextMenuHotKey,
	}
	for k, p := range keys {
		code, ok1 := d[k+"KeyCode"].(float64)
		mods, ok2 := d[k+"Modifiers"].(float64)
		if ok1 && ok2 {
			*p = settings.Shortcut{KeyCode: int(code), Modifiers: int(mods)}
		}
	}
	if v, ok := strings(d["ignoredBundleIDs"]); ok {
		s.IgnoredBundleIDs = v
	}
	if v, ok := strings(d["moveToTopSkipFavoriteTabs"]); ok {
		s.MoveToTopSkipFavoriteTabs = v
	} else if s.MoveToTopSkipFavorites {
		// v1's migration: the old switch meant all tabs
		s.MoveToTopSkipFavoriteTabs = slices.Clone(tabs)
	}
	s.Normalize()
	return s
}

func strings(v any) ([]string, bool) {
	a, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := []string{}
	for _, e := range a {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}
	return out, true
}
