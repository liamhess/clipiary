// Clipiary: a menu bar clipboard manager (see docs/v2/Spec.md).
package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/liamhess/clipiary/internal/app"
	"github.com/liamhess/clipiary/internal/bridge"
	"github.com/liamhess/clipiary/internal/macos"
	"github.com/liamhess/clipiary/internal/settings"
	"github.com/liamhess/clipiary/internal/update"
)

//go:embed all:frontend/dist
var assets embed.FS

// BundleID is the app's identifier (build/darwin/Info.plist): v1's, so v2 keeps its permissions and data.
const BundleID = "dev.liamhess.clipiary"

type wailsEmitter struct{ app *application.App }

func (e *wailsEmitter) Emit(name string, data any) { e.app.Event.Emit(name, data) }

// nativeWindow is the panel and the menu bar item (package macos).
type nativeWindow struct{}

func (nativeWindow) ShowPanel(w, h int)                { macos.ShowPanel(w, h) }
func (nativeWindow) HidePanel()                        { macos.HidePanel() }
func (nativeWindow) SetStatusItemState(high, dis bool) { macos.SetStatusItemState(high, dis) }
func (nativeWindow) ShowStatusMenu(withUpdates bool)   { macos.ShowStatusMenu(withUpdates) }
func (headlessWindow) ShowPanel(int, int)              {}
func (headlessWindow) HidePanel()                      {}
func (headlessWindow) SetStatusItemState(bool, bool)   {}
func (headlessWindow) ShowStatusMenu(bool)             {}

// headlessWindow: no native UI (the page in the browser is the panel).
type headlessWindow struct{}

func main() {
	headless := flag.String("headless", "", "serve the frontend's API over WebSocket on this address instead of running the app (e.g. 127.0.0.1:7788)")
	dataDir := flag.String("data", "", "the data directory (default: ~/Library/Application Support/Clipiary; headless: none, in memory)")
	releases := flag.String("releases", "", "try the updates: the update check reads this file (GitHub's release list as JSON, e.g. testdata/releases.json) instead of GitHub; installs are only pretended")
	releasesCurrent := flag.String("releases-current", "", "with -releases: the version the update check takes as running (default: this build's)")
	version := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *version {
		fmt.Println(app.Version)
		return
	}
	if *dataDir == "" && *headless == "" {
		dir, err := os.UserConfigDir() // ~/Library/Application Support
		if err != nil {
			log.Fatal(err)
		}
		*dataDir = filepath.Join(dir, "Clipiary")
	}
	current := *releasesCurrent
	if current == "" {
		current = app.Version
	}
	if *headless != "" {
		runHeadless(*headless, *dataDir, *releases, current)
		return
	}

	emit := &wailsEmitter{}
	st := settings.Open(*dataDir)
	panel := app.NewPanel(nativeWindow{}, st, emit)
	api := &app.App{Settings: st, Panel: panel, Emit: emit}
	installer := &update.Installer{Bundle: update.RunningBundle(), PublicKey: update.PublicKey}
	if *releases != "" {
		// trying the update UI: a fake feed, a pretend install, nothing remembered
		api.Updater = update.New(update.Options{Current: current, Feed: update.File(*releases), Emit: emit.Emit, Installer: update.Simulated{}})
	} else {
		api.Updater = update.New(update.Options{Current: app.Version, Feed: update.GitHub{}, StateDir: *dataDir, Emit: emit.Emit, Installer: installer})
	}

	a := application.New(application.Options{
		Name:        "Clipiary",
		Description: "clipboard manager\n\nversion " + app.Version,
		Services:    []application.Service{application.NewService(api)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyAccessory,
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		// launching Clipiary again (Finder, Spotlight) toggles the panel of the one running, as in v1
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               BundleID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { panel.Toggle() },
		},
	})
	emit.app = a
	installer.Quit = a.Quit
	api.QuitFn = a.Quit
	api.OpenURLFn = a.Browser.OpenURL
	a.Menu.Set(mainMenu())

	win := a.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:           "panel",
		Title:          "Clipiary",
		Width:          st.Get().PanelWidth,
		Height:         st.Get().PanelHeight,
		Frameless:      true,
		Hidden:         true,
		BackgroundType: application.BackgroundTypeTransparent,
		Mac: application.MacWindow{
			WindowClass:      application.MacWindowClassPanel,
			PanelPreferences: application.MacPanelPreferences{FloatingPanel: true},
			Appearance:       application.NSAppearanceNameDarkAqua,
			// the page draws the panel's rounded shape; the window's shadow follows it
			Backdrop: application.MacBackdropTransparent,
		},
		URL: "/",
	})

	macos.SetHandlers(macos.Handlers{
		StatusItemClicked: func(right bool) {
			if right {
				macos.ShowStatusMenu(api.Updater != nil)
			} else {
				panel.Toggle()
			}
		},
		MenuItemChosen: func(m macos.MenuItem) {
			switch m {
			case macos.MenuShow:
				panel.Show()
			case macos.MenuUpdates:
				panel.Show()
				emit.Emit(app.CommandEvent, app.CommandCheckUpdates)
			case macos.MenuQuit:
				a.Quit()
			}
		},
		PanelLostFocus: panel.LostFocus,
		PanelResized:   panel.Resized,
	})
	a.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		macos.SetupPanel(win.NativeWindow(), settings.PanelMinWidth, settings.PanelMinHeight, settings.PanelMaxWidth)
		macos.CreateStatusItem()
		s := st.Get()
		macos.SetStatusItemState(false, !s.ClipboardMonitoringEnabled && !s.CopyOnSelectEnabled)
	})

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	api.StartUpdater(ctx)
	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}

// mainMenu is never shown (Clipiary has no menu bar of its own), but its key
// equivalents work in the panel: the Edit menu gives WKWebView's text fields
// ⌘C/⌘V/⌘X/⌘A/⌘Z, the app menu ⌘Q.
func mainMenu() *application.Menu {
	m := application.NewMenu()
	appMenu := m.AddSubmenu("Clipiary")
	appMenu.AddRole(application.Hide)
	appMenu.AddSeparator()
	appMenu.AddRole(application.Quit)
	m.AddRole(application.EditMenu)
	return m
}

// runHeadless serves the API over WebSocket (browser development, E2E).
func runHeadless(addr, dataDir, releases, current string) {
	hub := bridge.NewHub()
	st := settings.Open(dataDir)
	api := &app.App{Settings: st, Panel: app.NewPanel(headlessWindow{}, st, hub), Emit: hub}
	if releases != "" {
		// tests: a fake feed, checked on request only, never installed (no Installer)
		api.Updater = update.New(update.Options{Current: current, Feed: update.File(releases), StateDir: dataDir, Emit: hub.Emit})
	}
	mux := http.NewServeMux()
	mux.Handle("/cl-ws", hub.Handler(api))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	log.Printf("Clipiary headless backend on ws://%s/cl-ws", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
