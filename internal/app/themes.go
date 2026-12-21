package app

import (
	"bytes"
	"net/url"
	"os"
	"sync"

	"github.com/liamhess/clipiary/internal/themes"
)

// ThemeEvent carries the selected theme (themes.Theme) to every window when it changes.
const ThemeEvent = "cl:theme"

// themeState is the theme the windows show.
type themeState struct {
	mu   sync.Mutex
	data []byte
}

// Themes lists the themes for Settings' picker: the built-in ones and the user's files.
func (a *App) Themes() []themes.Info {
	var out []themes.Info
	for _, t := range themes.All(a.ThemesDir) {
		out = append(out, t.Info)
	}
	return out
}

// Theme returns the selected theme (the default when it's gone).
func (a *App) Theme() themes.Theme {
	return themes.Get(a.ThemesDir, a.Settings.Get().SelectedThemeID)
}

// ReloadTheme reads the selected theme's file again (the panel opening, ⌃R): an edited
// theme reaches the windows, an unchanged one doesn't bother them.
func (a *App) ReloadTheme() { a.applyTheme(false) }

// applyTheme sends the selected theme to the windows (and the native side) when it changed, or always.
func (a *App) applyTheme(always bool) {
	t := a.Theme()
	a.theme.mu.Lock()
	same := bytes.Equal(a.theme.data, t.Data)
	a.theme.data = t.Data
	a.theme.mu.Unlock()
	if same && !always {
		return
	}
	a.Emit.Emit(ThemeEvent, t)
	if a.OnTheme != nil {
		a.OnTheme(t.Look())
	}
}

// OpenThemesFolder shows the folder of the user's own themes in Finder (made if missing).
func (a *App) OpenThemesFolder() error {
	if a.ThemesDir == "" || a.System == nil {
		return nil
	}
	if err := os.MkdirAll(a.ThemesDir, 0o755); err != nil {
		return err
	}
	a.System.OpenURL((&url.URL{Scheme: "file", Path: a.ThemesDir + "/"}).String())
	return nil
}
