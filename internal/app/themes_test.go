package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liamhess/clipiary/internal/themes"
)

func (e *events) count(prefix string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	for _, g := range e.got {
		if strings.HasPrefix(g, prefix) {
			n++
		}
	}
	return n
}

func TestThemeSelection(t *testing.T) {
	a, _, ev := newTestApp()
	var looks []themes.Look
	a.OnTheme = func(l themes.Look) { looks = append(looks, l) }
	if got := a.Theme().ID; got != themes.Default {
		t.Fatalf("theme %q, want the default", got)
	}
	if n := len(a.Themes()); n != 17 {
		t.Errorf("%d themes", n)
	}
	a.ReloadTheme()
	a.ReloadTheme() // unchanged: nothing sent again
	if n := ev.count(ThemeEvent); n != 1 || len(looks) != 1 {
		t.Errorf("%d theme events, %d looks after two reloads, want 1", n, len(looks))
	}
	s := a.GetSettings()
	s.SelectedThemeID = "macos-light"
	if _, err := a.SetSettings(s); err != nil {
		t.Fatal(err)
	}
	if n := ev.count(ThemeEvent + ` {"id":"macos-light"`); n != 1 {
		t.Errorf("choosing macOS Light: %d events", n)
	}
	if l := looks[len(looks)-1]; l.Appearance != "light" || l.Material != "regular" {
		t.Errorf("look %+v", l)
	}
	// a theme that's gone shows the default
	s.SelectedThemeID = "deleted"
	_, _ = a.SetSettings(s)
	if a.Theme().ID != themes.Default {
		t.Errorf("a missing theme gives %q", a.Theme().ID)
	}
}

func TestImportThemes(t *testing.T) {
	v1, data := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(v1, "themes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(v1, "themes", "nebula.json"), []byte(`{"id":"nebula","name":"Nebula"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// v2 ran before (its settings and history are there), without themes
	if err := os.WriteFile(filepath.Join(data, "settings.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a := Build(Options{DataDir: data, Window: &fakeWindow{}, Emit: &events{}, Pasteboard: &FakePasteboard{}, System: &FakeSystem{}})
	importThemes(a, v1, func() map[string]any { return map[string]any{"selectedThemeID": "nebula"} })
	if got := a.Theme(); got.ID != "nebula" || !got.Custom {
		t.Errorf("after the import: %+v", got.Info)
	}
	// once: v2's choice stays
	s := a.GetSettings()
	s.SelectedThemeID = "rose"
	_, _ = a.SetSettings(s)
	importThemes(a, v1, func() map[string]any { return map[string]any{"selectedThemeID": "nebula"} })
	if got := a.Theme().ID; got != "rose" {
		t.Errorf("imported again: %q", got)
	}
}
