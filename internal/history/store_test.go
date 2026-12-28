package history

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

func item(text, bundle string, at int, tabs ...string) *Item {
	return &Item{ID: NewID(), Text: text, Source: FromClipboard, AppName: bundle, BundleID: bundle, CreatedAt: t0.Add(time.Duration(at) * time.Minute), FavoriteTabs: tabs}
}

func texts(s *Store) []string {
	var out []string
	for _, it := range s.Snapshot() {
		out = append(out, it.Text)
	}
	return out
}

func TestAddDedups(t *testing.T) {
	s := Open("")
	a := item("a", "app1", 1, "Snippets")
	a.PasteCount = 3
	s.Add(a, 100)
	s.Add(item("b", "app1", 2), 100)
	s.Add(item("a", "app2", 3), 100) // another app: its own item
	s.Add(item("a", "app1", 4), 100) // a duplicate: moves up
	if got := texts(s); !slices.Equal(got, []string{"a", "a", "b"}) {
		t.Fatalf("%v", got)
	}
	top := s.Snapshot()[0]
	if top.ID != a.ID || top.PasteCount != 3 || !top.InTab("Snippets") || !top.CreatedAt.Equal(t0.Add(4*time.Minute)) {
		t.Fatalf("duplicate lost its state: %+v", top)
	}
	if s.Len() != 3 {
		t.Fatal(s.Len())
	}
}

func TestTrimKeepsFavorites(t *testing.T) {
	s := Open("")
	s.Add(item("fav", "x", 0, "F"), 10)
	sep := item("", "x", 1, "F")
	sep.IsSeparator = true
	s.Add(sep, 10)
	for i := range 5 {
		s.Add(item(string(rune('a'+i)), "x", 2+i), 3)
	}
	// limit 3: the favorite counts, the separator doesn't → 2 non-favorites, the newest
	if got := texts(s); !slices.Equal(got, []string{"e", "d", "", "fav"}) {
		t.Fatalf("%v", got)
	}
	s.Trim(1)
	if got := texts(s); !slices.Equal(got, []string{"", "fav"}) {
		t.Fatalf("%v", got)
	}
}

func TestMoveToTopKeepsCustomOrder(t *testing.T) {
	s := Open("")
	s.now = func() time.Time { return t0.Add(time.Hour) }
	x, y, z := item("x", "a", 1, "F"), item("y", "a", 2, "F"), item("z", "a", 3)
	for _, it := range []*Item{x, y, z} {
		s.Add(it, 100)
	}
	s.MoveToTop(x.ID)
	if got := texts(s); !slices.Equal(got, []string{"x", "z", "y"}) {
		t.Fatalf("recency %v", got)
	}
	var tab []*Item
	for _, it := range s.Snapshot() {
		if it.InTab("F") {
			tab = append(tab, it)
		}
	}
	order := CustomOrder(tab)
	if order[0].Text != "y" || order[1].Text != "x" {
		t.Fatalf("tab order changed: %s %s", order[0].Text, order[1].Text)
	}
}

func TestMarkPastedDeleteClear(t *testing.T) {
	s := Open("")
	a, b := item("a", "x", 1, "F"), item("b", "x", 2)
	s.Add(a, 10)
	s.Add(b, 10)
	s.MarkPasted(b.ID)
	s.MarkPasted(b.ID)
	if got, _ := s.Get(b.ID); got.PasteCount != 2 || !got.WasPasted {
		t.Fatal(got)
	}
	s.ClearNonFavorites()
	if got := texts(s); !slices.Equal(got, []string{"a"}) {
		t.Fatal(got)
	}
	s.Delete(a.ID)
	if s.Len() != 0 {
		t.Fatal(s.Len())
	}
}

func TestSearch(t *testing.T) {
	it := item("kubectl Annotate seed", "com.mitchellh.ghostty", 0)
	it.SnippetDescription = "Emergency brake"
	it.rebuild()
	for q, want := range map[string]bool{"": true, "ANN": true, "k ann": true, "ghostty": true, "brake seed": true, "nope": false, "ann nope": false} {
		if got := it.Find(Terms(q), make([]int, len(Terms(q)))); got != want {
			t.Errorf("%q: %v", q, got)
		}
	}
}

func TestDisplay(t *testing.T) {
	long := ""
	for range 400 {
		long += "ä"
	}
	it := item("  line one\nline two  ", "x", 0)
	it.rebuild()
	if it.Display() != "line one line two" {
		t.Fatalf("%q", it.Display())
	}
	it.Text = long
	it.rebuild()
	if n := len([]rune(it.Display())); n != DisplayCap || it.Chars() != 400 {
		t.Fatal(n, it.Chars())
	}
}

func TestFileRoundTripAndV1(t *testing.T) {
	dir := t.TempDir()
	// v1's form, with the legacy isFavorite and fields missing
	v1 := `[{"id":"A1","text":"hello","source":"clipboard","appName":"Terminal","bundleID":"com.apple.Terminal","createdAt":"2026-12-20T11:58:40Z","isFavorite":true,"monospace":true,"rtfData":"e1xydGYx"},
	        {"id":"B2","text":"older","source":"copyOnSelect","appName":"X","createdAt":"2026-12-19T11:58:40Z","favoriteTabs":["Clips","Snippets"],"sortIndex":300,"pasteCount":2,"wasPasted":true}]`
	os.WriteFile(filepath.Join(dir, File), []byte(v1), 0o644)
	s := Open(dir)
	got := s.Snapshot()
	if len(got) != 2 || !got[0].InTab("Favorites") || !got[0].Monospace || string(got[0].RTFData) != "{\\rtf1" || *got[1].SortIndex != 300 || got[1].PasteCount != 2 {
		t.Fatalf("%+v %+v", got[0], got[1])
	}
	s.Add(item("new", "x", 1000), 100)
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	again := Open(dir).Snapshot()
	if len(again) != 3 || again[0].Text != "new" || again[2].Text != "older" || string(again[1].RTFData) != "{\\rtf1" {
		t.Fatalf("%v", again)
	}
}

func TestBrokenFileKept(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, File), []byte(`[{"id":`), 0o644)
	if s := Open(dir); s.Len() != 0 {
		t.Fatal(s.Len())
	}
	if _, err := os.Stat(filepath.Join(dir, File+".broken")); err != nil {
		t.Fatal(err)
	}
}

func TestDebouncedWrite(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	s.Add(item("a", "x", 0), 10)
	if Exists(dir) {
		t.Fatal("written at once")
	}
	time.Sleep(writeDelay + 300*time.Millisecond)
	if !Exists(dir) {
		t.Fatal("not written after the delay")
	}
}

func TestImages(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	name, err := s.SaveImage([]byte("png"))
	if err != nil {
		t.Fatal(err)
	}
	img := &Item{ID: NewID(), Text: "Image 1×1", ImageFileName: name, ImageHash: "h", BundleID: "x", CreatedAt: t0}
	s.Add(img, 10)
	// the same image again: the new file goes
	name2, _ := s.SaveImage([]byte("png"))
	s.Add(&Item{ID: NewID(), Text: "Image 1×1", ImageFileName: name2, ImageHash: "h", BundleID: "x", CreatedAt: t0.Add(time.Minute)}, 10)
	if _, err := os.Stat(s.ImagePath(name2)); err == nil {
		t.Fatal("duplicate's file kept")
	}
	s.Delete(img.ID)
	if _, err := os.Stat(s.ImagePath(name)); err == nil {
		t.Fatal("deleted item's file kept")
	}
	if s.ImagePath("../x") != "" {
		t.Fatal("path escapes")
	}
}
