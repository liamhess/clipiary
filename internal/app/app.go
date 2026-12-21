// Package app is the object bound to the frontend (by Wails, and by the
// headless backend's WebSocket): every exported method of App is callable by
// name from the frontend's transport.
package app

import (
	"context"
	"errors"
	"net/url"
	"os"

	"github.com/liamhess/clipiary/internal/bridge"
	"github.com/liamhess/clipiary/internal/capture"
	"github.com/liamhess/clipiary/internal/favorites"
	"github.com/liamhess/clipiary/internal/history"
	"github.com/liamhess/clipiary/internal/settings"
	"github.com/liamhess/clipiary/internal/themes"
	"github.com/liamhess/clipiary/internal/update"
)

var errNoItem = errors.New("no such item (deleted?)")

// SettingsEvent carries the settings to the frontend after every change.
const SettingsEvent = "cl:settings"

// App is bound to the frontend.
type App struct {
	Settings  *settings.Store
	History   *history.Store
	Favorites *favorites.Store
	Capture   *capture.Capture
	Panel     *Panel
	System    System
	Emit      bridge.Emitter
	// OnSettings runs after the settings changed (the status item's look).
	OnSettings func(settings.Settings)
	hotKeys    hotKeys
	// Updater checks for and installs new versions; nil = none (tests).
	Updater *update.Updater
	// OpenURLFn opens a link in the browser; nil = links aren't opened (headless: the page opens them).
	OpenURLFn func(string) error
	// QuitFn ends the app; nil = nothing (headless).
	QuitFn func()
	// SettingsWindow shows (true) or hides the settings window; nil = none (headless: the page is opened directly).
	SettingsWindow func(show bool)
	// ThemesDir holds the user's own themes ("" none: in memory).
	ThemesDir string
	// OnTheme runs when the theme changed: the native windows' material and appearance.
	OnTheme func(themes.Look)
	theme   themeState
}

// Info is what the frontend needs once at start.
type Info struct {
	Version string `json:"version"`
	Locale  Locale `json:"locale"`
	// Headless: no native window (browser development, E2E).
	Headless bool `json:"headless"`
}

// Info returns the app's static facts.
func (a *App) Info() Info {
	i := Info{Version: Version, Headless: a.QuitFn == nil, Locale: Locale{ID: "en-US", Grouping: ",", Decimal: "."}}
	if a.System != nil {
		i.Locale = a.System.Locale()
	}
	return i
}

// GetSettings returns the current settings.
func (a *App) GetSettings() settings.Settings { return a.Settings.Get() }

// SetSettings saves s (normalized) and tells every window.
func (a *App) SetSettings(s settings.Settings) (settings.Settings, error) {
	before := a.Settings.Get()
	saved, err := a.Settings.Set(s)
	if saved.HistoryLimit != before.HistoryLimit {
		a.History.Trim(saved.HistoryLimit)
	}
	if saved.GlobalHotKey != before.GlobalHotKey || saved.QuickPasteHotKey != before.QuickPasteHotKey || saved.GlobalAltPasteHotKey != before.GlobalAltPasteHotKey {
		a.RegisterHotKeys()
	}
	if a.OnSettings != nil {
		a.OnSettings(saved)
	}
	a.Emit.Emit(SettingsEvent, saved)
	if saved.SelectedThemeID != before.SelectedThemeID {
		a.applyTheme(false)
	}
	return saved, err
}

func (a *App) readImage(name string) ([]byte, error) {
	p := a.History.ImagePath(name)
	if p == "" {
		return nil, errors.New("no image file")
	}
	return os.ReadFile(p)
}

// PanelState is whether the panel is open.
func (a *App) PanelState() PanelState { return a.Panel.State() }

// ShowPreview shows item id's preview beside its row (Space).
func (a *App) ShowPreview(id string, row Rect) { a.Panel.Preview(id, row) }

// PreviewSized: the preview window rendered request seq at width×height.
func (a *App) PreviewSized(seq, width, height int) { a.Panel.PreviewSized(seq, width, height) }

// HidePreview hides the preview.
func (a *App) HidePreview() { a.Panel.ClosePreview() }

// PreviewState is what the preview shows (the preview window asks when it loads).
func (a *App) PreviewState() PreviewState { return a.Panel.PreviewState() }

// HidePanel closes the panel (Esc, after a paste).
func (a *App) HidePanel() { a.Panel.Hide() }

// KeepPanelOpen keeps the panel open when it loses focus while reason is on
// (the update overlay).
func (a *App) KeepPanelOpen(reason string, on bool) { a.Panel.KeepOpen(reason, on) }

// OpenSettings shows the settings window (⌘,); the panel stays open meanwhile.
func (a *App) OpenSettings() {
	a.Panel.KeepOpen("settings", true)
	if a.SettingsWindow != nil {
		a.SettingsWindow(true)
	}
}

// CloseSettings hides the settings window (Esc in it).
func (a *App) CloseSettings() {
	if a.SettingsWindow != nil {
		a.SettingsWindow(false)
	}
	a.SettingsClosed()
}

// SettingsClosed: the settings window was closed (it's hidden, kept for the next time).
func (a *App) SettingsClosed() {
	a.Panel.KeepOpen("settings", false)
	a.SetRecording("settings", false)
}

// HistoryFileSize is the size of the history file in bytes (the history limit's help).
func (a *App) HistoryFileSize() int64 { return a.History.FileSize() }

// Quit ends Clipiary.
func (a *App) Quit() {
	if a.QuitFn != nil {
		a.QuitFn()
	}
}

// StartUpdater runs the updater's schedule (daily) until ctx ends.
func (a *App) StartUpdater(ctx context.Context) {
	if a.Updater != nil {
		go a.Updater.Run(ctx)
	}
}

// UpdateStatus is the update state (also pushed as update.Event on every change).
func (a *App) UpdateStatus() update.Status {
	if a.Updater == nil {
		return update.Status{Current: Version, Released: update.Released(Version), CannotInstall: "updates are off in this build"}
	}
	return a.Updater.Status()
}

// CheckUpdate checks the releases now.
func (a *App) CheckUpdate() (update.Status, error) {
	if a.Updater == nil {
		return a.UpdateStatus(), errors.New("updates are off in this build")
	}
	return a.Updater.Check(context.Background())
}

// SkipUpdate hides the hint for version until a newer one is out ("" = undo).
func (a *App) SkipUpdate(version string) update.Status {
	if a.Updater == nil {
		return a.UpdateStatus()
	}
	return a.Updater.Skip(version)
}

// AnnounceUpdate claims the update overlay's one opening by itself for
// version: true the first time (the frontend opens it), false after.
func (a *App) AnnounceUpdate(version string) bool {
	if a.Updater == nil {
		return false
	}
	return a.Updater.Announce(version)
}

// InstallUpdate downloads and installs the offered version, then restarts
// Clipiary. Progress and failures arrive as update.Event.
func (a *App) InstallUpdate() error {
	if a.Updater == nil {
		return errors.New("updates are off in this build")
	}
	return a.Updater.Install(context.Background())
}

// OpenURL opens an http(s) link in the default browser (the webview itself
// must never navigate away from the app).
func (a *App) OpenURL(link string) error {
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return errors.New("not a web link: " + link)
	}
	if a.OpenURLFn == nil {
		return errors.New("no browser to open " + link)
	}
	return a.OpenURLFn(u.String())
}
