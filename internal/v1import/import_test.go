package v1import

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/liamhess/clipiary/internal/favorites"
	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
)

// v1's defaults as `defaults read dev.liamhess.clipiary` showed them (the developer's, without personal values)
const v1Defaults = `{"alwaysShowSearch":false,"autoMonospaceFromTerminals":true,"clipboardMonitoringEnabled":true,
 "copyOnSelectBufferLimit":3,"copyOnSelectCooldownMilliseconds":500,"copyOnSelectEnabled":false,"globalHotKeyKeyCode":9,
 "globalHotKeyModifiers":262144,"historyLimit":2500,"ignoredBundleIDs":[],"itemLineLimit":2,"moveToTopOnPaste":true,
 "moveToTopSkipFavoriteTabs":["Clips"],"moveToTopSkipFavorites":true,"panelHeight":1265,"panelWidth":767,
 "pasteCountBarScheme":"none","quickPasteHotKeyKeyCode":35,"quickPasteHotKeyModifiers":1835008,"richTextPasteDefault":true,
 "selectedThemeID":"5BD84CA3-0593-46F5-80DF-E444D413BAE5","showAppIcons":true,"showCharCountBadge":false,
 "showFavoriteTabBadges":true,"showItemDetails":false,"showSizeBar":true,"sizeBarThresholds":"100,1000,5000,10000",
 "NSStatusItem Preferred Position Item-0":465}`

func TestFromDefaults(t *testing.T) {
	var d map[string]any
	json.Unmarshal([]byte(v1Defaults), &d)
	s := FromDefaults(d, settings.Defaults(), []string{"Snippets", "Clips"})
	if s.AlwaysShowSearch || s.HistoryLimit != 2500 || s.PanelWidth != 767 || s.PanelHeight != 1265 || s.ShowItemDetails ||
		s.PasteCountBarScheme != "none" || s.CopyOnSelectCooldownMilliseconds != 500 || s.SizeBarThresholds != "100,1000,5000,10000" {
		t.Fatalf("%+v", s)
	}
	if s.GlobalHotKey != (settings.Shortcut{KeyCode: 9, Modifiers: settings.Control}) ||
		s.QuickPasteHotKey != (settings.Shortcut{KeyCode: 35, Modifiers: settings.Control | settings.Option | settings.Command}) {
		t.Fatal("shortcuts", s.GlobalHotKey, s.QuickPasteHotKey)
	}
	// not written by v1: v2's defaults
	if s.LocalContextMenuHotKey != settings.Defaults().LocalContextMenuHotKey || s.SizeBarScheme != "sunset" {
		t.Fatal("defaults")
	}
	if !slices.Equal(s.MoveToTopSkipFavoriteTabs, []string{"Clips"}) {
		t.Fatal(s.MoveToTopSkipFavoriteTabs)
	}
	// the old switch alone: all tabs (v1's migration)
	delete(d, "moveToTopSkipFavoriteTabs")
	if s := FromDefaults(d, settings.Defaults(), []string{"Snippets", "Clips"}); !slices.Equal(s.MoveToTopSkipFavoriteTabs, []string{"Snippets", "Clips"}) {
		t.Fatal(s.MoveToTopSkipFavoriteTabs)
	}
}

func TestImport(t *testing.T) {
	v1, v2 := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(v1, "images"), 0o755)
	os.WriteFile(filepath.Join(v1, "images", "IMG1.png"), []byte("png"), 0o644)
	os.WriteFile(filepath.Join(v1, "history.json"), []byte(`[
	 {"id":"A","text":"hello","source":"clipboard","appName":"T","bundleID":"t","createdAt":"2026-12-20T11:00:00Z","favoriteTabs":["Snippets"],"monospace":false,"wasPasted":false,"pasteCount":0,"isSeparator":false},
	 {"id":"B","text":"Image 1×1","source":"clipboard","appName":"T","createdAt":"2026-12-20T10:00:00Z","favoriteTabs":["Old"],"imageFileName":"IMG1.png","imageHash":"h","monospace":false,"wasPasted":false,"pasteCount":0,"isSeparator":false},
	 {"id":"C","text":"Image 2×2","source":"clipboard","appName":"T","createdAt":"2026-12-20T09:00:00Z","favoriteTabs":[],"imageFileName":"GONE.png","imageHash":"g","monospace":false,"wasPasted":false,"pasteCount":0,"isSeparator":false}]`), 0o644)
	os.WriteFile(filepath.Join(v1, "config.json"), []byte(`{"favorites":[{"name":"Snippets"},{"name":"Clips"}]}`), 0o644)
	v1History, _ := os.ReadFile(filepath.Join(v1, "history.json"))

	if !Needed(v2) {
		t.Fatal("not needed")
	}
	h, fav, st := history.Open(v2), favorites.Open(v2), settings.Open(v2)
	var d map[string]any
	json.Unmarshal([]byte(v1Defaults), &d)
	r, err := Import(v1, d, true, v2, h, fav, st)
	if err != nil {
		t.Fatal(err)
	}
	if r.Items != 3 || r.Images != 1 || r.MissingImages != 1 || r.Tabs != 3 || !r.Settings {
		t.Fatalf("%+v", r)
	}
	if Needed(v2) {
		t.Fatal("still needed after importing")
	}
	if got := history.Open(v2).Len(); got != 3 {
		t.Fatal(got)
	}
	if got := favorites.Open(v2).Names(); !slices.Equal(got, []string{"Snippets", "Clips", "Old"}) {
		t.Fatal(got)
	}
	if got := settings.Open(v2).Get(); got.HistoryLimit != 2500 {
		t.Fatal(got.HistoryLimit)
	}
	// the image is v2's too; deleting it in v2 leaves v1's
	h.Delete("B")
	if _, err := os.Stat(filepath.Join(v1, "images", "IMG1.png")); err != nil {
		t.Fatal("v1's image went with v2's")
	}
	if after, _ := os.ReadFile(filepath.Join(v1, "history.json")); string(after) != string(v1History) {
		t.Fatal("v1's history changed")
	}
}

func TestImportWithoutV1(t *testing.T) {
	v2 := t.TempDir()
	r, err := Import(t.TempDir(), nil, true, v2, history.Open(v2), favorites.Open(v2), settings.Open(v2))
	if err != nil || r.Items != 0 || Needed(v2) {
		t.Fatal(r, err)
	}
}
