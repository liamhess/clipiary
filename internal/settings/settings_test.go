package settings

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	st := Open(dir)
	if st.Existed {
		t.Fatal("Existed without a file")
	}
	if got := st.Get(); got.HistoryLimit != 1000 || got.GlobalHotKey != (Shortcut{KeyV, Command | Shift}) {
		t.Fatalf("defaults: %+v", got)
	}
	if _, err := st.Update(func(s *Settings) { s.HistoryLimit = 2500; s.IgnoredBundleIDs = []string{"b", "a", "b"} }); err != nil {
		t.Fatal(err)
	}
	again := Open(dir)
	if !again.Existed {
		t.Fatal("not Existed after saving")
	}
	got := again.Get()
	if got.HistoryLimit != 2500 || !slices.Equal(got.IgnoredBundleIDs, []string{"a", "b"}) {
		t.Fatalf("reloaded: %+v", got)
	}
}

func TestOlderFileKeepsNewDefaults(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, File), []byte(`{"historyLimit": 50}`), 0o644)
	got := Open(dir).Get()
	if got.HistoryLimit != 50 || !got.ClipboardMonitoringEnabled || got.ItemLineLimit != 2 {
		t.Fatalf("%+v", got)
	}
}

func TestBrokenFileMovedAside(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, File), []byte(`{nope`), 0o644)
	if got := Open(dir).Get(); got.HistoryLimit != 1000 {
		t.Fatalf("%+v", got)
	}
	if _, err := os.Stat(filepath.Join(dir, File+".broken")); err != nil {
		t.Fatal("broken file not kept:", err)
	}
}

func TestNormalize(t *testing.T) {
	s := Settings{PanelWidth: 2000, PanelHeight: 10, MinimumSelectionLength: 99, SizeBarScheme: "x", GlobalHotKey: Shortcut{9, Command | 1}}
	s.Normalize()
	if s.PanelWidth != 800 || s.PanelHeight != 400 || s.MinimumSelectionLength != 10 || s.SizeBarScheme != "sunset" || s.GlobalHotKey.Modifiers != Command {
		t.Fatalf("%+v", s)
	}
}

func TestThresholds(t *testing.T) {
	cases := map[string][]int{
		"100,1000,5000,10000": {100, 1000, 5000, 10000},
		" 500, 100 ,x, 100":   {100, 500},
		"":                    {100, 500, 2000, 5000, 10000},
		"0, -3":               {100, 500, 2000, 5000, 10000},
	}
	for in, want := range cases {
		if got := (Settings{SizeBarThresholds: in}).Thresholds(); !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", in, got, want)
		}
	}
}

func TestIsTerminal(t *testing.T) {
	s := Defaults()
	if !s.IsTerminal("com.mitchellh.ghostty") || s.IsTerminal("com.apple.Safari") || s.IsTerminal("") {
		t.Fatal("terminal list")
	}
	s.AutoMonospaceFromTerminals = false
	if s.IsTerminal("com.apple.Terminal") {
		t.Fatal("auto monospace off")
	}
}
