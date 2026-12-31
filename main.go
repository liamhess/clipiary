// Clipiary: a menu bar clipboard manager (see docs/v2/Spec.md).
package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/liamhess/clipiary/internal/app"
	"github.com/liamhess/clipiary/internal/bridge"
	"github.com/liamhess/clipiary/internal/capture"
	"github.com/liamhess/clipiary/internal/macos"
	"github.com/liamhess/clipiary/internal/settings"
	"github.com/liamhess/clipiary/internal/themes"
	"github.com/liamhess/clipiary/internal/update"
)

// pasteboard adapts package macos's pasteboard to capture's.
type pasteboard struct{ macos.Pasteboard }

func (p pasteboard) Read(rich bool) capture.Clip {
	c := p.Pasteboard.Read(rich)
	return capture.Clip{ChangeCount: c.ChangeCount, Types: c.Types, HasText: c.HasText, Text: c.Text, RTF: c.RTF, HTML: c.HTML, PNG: c.PNG}
}

//go:embed all:frontend/dist
var assets embed.FS

// BundleID is the app's identifier (build/darwin/Info.plist): v1's, so v2 keeps its permissions and data.
const BundleID = "dev.liamhess.clipiary"

type wailsEmitter struct{ app *application.App }

// Emit sends an event to the frontend; before the app exists (the v1 import at start) there is no one to tell.
func (e *wailsEmitter) Emit(name string, data any) {
	if e.app != nil {
		e.app.Event.Emit(name, data)
	}
}

// system is macOS (package macos) for the app.
type system struct{}

func (system) AXTrusted() bool { return macos.AXTrusted() }
func (system) PostPaste()      { macos.PostPaste() }
func (system) WaitKeyUp(key int, d time.Duration) {
	macos.WaitKeyUp(key, int(d/time.Millisecond))
}
func (system) AppIcon(bundleID string) []byte { return macos.AppIcon(bundleID, 64) }
func (system) Locale() app.Locale             { return app.Locale(macos.CurrentLocale()) }
func (system) InputMonitoringTrusted() bool   { return macos.InputMonitoringTrusted() }
func (system) RequestInputMonitoring()        { macos.RequestInputMonitoring() }
func (system) OpenURL(u string)               { macos.OpenURL(u) }
func (system) OtherInstances() (int, int)     { return macos.OtherInstances() }
func (system) LoginItem() (on, denied bool)   { return macos.LoginItem() }
func (system) SetLoginItem(on bool) error     { return macos.SetLoginItem(on) }
func (system) OpenLoginItems()                { macos.OpenLoginItems() }

// hotKeys are the global hotkeys (package macos).
type hotKeys struct{}

func (hotKeys) Register(id, keyCode, modifiers int) bool {
	return macos.RegisterHotKey(id, keyCode, modifiers)
}
func (hotKeys) UnregisterAll() { macos.UnregisterAllHotKeys() }

// rtfRuns decodes RTF for the Markdown conversion (package macos).
func rtfRuns(rtf []byte) []capture.Run {
	var out []capture.Run
	for _, r := range macos.RTFRuns(rtf) {
		out = append(out, capture.Run(r))
	}
	return out
}

// accessibility is copy-on-select's macOS side (package macos).
type accessibility struct{}

func (accessibility) Trusted() bool { return macos.AXTrusted() }
func (accessibility) Frontmost() capture.App {
	pid := macos.FrontmostPID()
	bundleID, name := macos.FrontmostApp()
	return capture.App{PID: pid, BundleID: bundleID, Name: name}
}
func (accessibility) Attach(pid int)             { macos.AttachObserver(pid) }
func (accessibility) ActivateThirdParty(pid int) { macos.ActivateThirdParty(pid) }
func (accessibility) Read(pid int) capture.Selection {
	s := macos.ReadSelection(pid)
	return capture.Selection{HasText: s.HasText, Text: s.Text, Secure: s.Secure}
}
func (accessibility) PostCopy() { macos.PostCopy() }

// startCopyOnSelect starts copy-on-select and the ⌘V watch (smart paste, paste counting): the event tap
// as soon as macOS allows it (retried every 2s, v1), a key monitor until then.
func startCopyOnSelect(ctx context.Context, c *capture.Capture, panel *app.Panel) {
	cos := &capture.CopyOnSelect{Capture: c, AX: accessibility{}, Self: BundleID}
	ax := accessibility{}
	macos.SetAXHandlers(macos.AXHandlers{
		FrontmostChanged: func() {
			if bundleID, _ := macos.FrontmostApp(); bundleID != BundleID {
				debugf("another app came to the front: %s", bundleID)
				panel.OtherAppActivated()
			}
			cos.FrontmostChanged()
		},
		SelectionEvent: cos.SelectionEvent,
		CommandV: func(early bool) {
			// in Clipiary itself, ⌘V pastes into its own fields
			if bundleID, _ := macos.FrontmostApp(); bundleID == BundleID {
				return
			}
			c.CommandV(early, func() capture.Selection { return ax.Read(macos.FrontmostPID()) })
		},
	})
	macos.StartAppMonitor()
	go cos.Run(ctx)
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		for !macos.StartPasteTap() {
			macos.StartPasteMonitor()
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}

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
	dataDir := flag.String("data", "", "v2's data directory (default: ~/Library/Application Support/Clipiary/v2; headless: none, in memory)")
	v1Dir := flag.String("v1", "", "v1's data directory, imported on the first start (default: ~/Library/Application Support/Clipiary; headless: none)")
	v1Defaults := flag.String("v1-defaults", "", "headless only: v1's UserDefaults as a JSON file, for the import (default: none)")
	releases := flag.String("releases", "", "try the updates: the update check reads this file (GitHub's release list as JSON, e.g. testdata/releases.json) instead of GitHub; installs are only pretended")
	releasesCurrent := flag.String("releases-current", "", "with -releases: the version the update check takes as running (default: this build's)")
	version := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *version {
		fmt.Println(app.Version)
		return
	}
	var defaultData string
	if *headless == "" {
		dir, err := os.UserConfigDir() // ~/Library/Application Support
		if err != nil {
			log.Fatal(err)
		}
		defaultData = filepath.Join(dir, "Clipiary", "v2")
		if *dataDir == "" {
			*dataDir = defaultData
		}
		if *v1Dir == "" {
			*v1Dir = filepath.Join(dir, "Clipiary")
		}
	}
	current := *releasesCurrent
	if current == "" {
		current = app.Version
	}
	if *headless != "" {
		runHeadless(*headless, *dataDir, *v1Dir, *v1Defaults, *releases, current)
		return
	}

	if debug {
		app.Debug = func(m string) { debugf("%s", m) }
	}
	emit := &wailsEmitter{}
	api := app.Build(app.Options{DataDir: *dataDir, Window: nativeWindow{}, Emit: emit, Pasteboard: pasteboard{}, Frontmost: macos.FrontmostApp, System: system{}, HotKeys: hotKeys{}})
	capture.RTFRuns = rtfRuns
	app.ImportV1(api, *dataDir, *v1Dir, func() map[string]any { return macos.Defaults(BundleID) })
	app.Seed(api)
	st, panel := api.Settings, api.Panel
	api.OnSettings = func(s settings.Settings) {
		macos.SetStatusItemState(panel.State().Open, !s.ClipboardMonitoringEnabled && !s.CopyOnSelectEnabled)
		macos.SetInAppSwitcher(s.ShowInAppSwitcher)
	}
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
		Assets:      application.AssetOptions{Handler: api.Assets(application.AssetFileServerFS(assets))},
		Mac: application.MacOptions{
			// also with ShowInAppSwitcher, which is set once started: Wails brings a regular app to the front at its start
			ActivationPolicy: application.ActivationPolicyAccessory,
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		// launching Clipiary again (Finder, Spotlight) toggles the panel of the one running, as in v1
		// the last half second of changes, which the debounced write would lose
		OnShutdown: func() { _ = api.History.Flush() },
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: instanceID(*dataDir, defaultData),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				debugf("launched again: toggling the panel")
				panel.Toggle()
			},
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

	// the preview beside the panel (Space): v1's popover, a window of its own as it reaches outside the panel
	previewWin := a.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:           "preview",
		Title:          "Clipiary Preview",
		Width:          500,
		Height:         300,
		Frameless:      true,
		Hidden:         true,
		BackgroundType: application.BackgroundTypeTransparent,
		Mac: application.MacWindow{
			WindowClass:      application.MacWindowClassPanel,
			PanelPreferences: application.MacPanelPreferences{FloatingPanel: true, NonActivating: true, BecomesKeyOnlyIfNeeded: true},
			Appearance:       application.NSAppearanceNameDarkAqua,
			Backdrop:         application.MacBackdropTransparent,
		},
		URL: "/?window=preview",
	})

	// the settings (⌘,): a window of its own above the panel (v1's), hidden when closed, kept for the next time
	settingsWin := a.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "settings",
		Title:     "Clipiary Settings",
		Width:     840,
		Height:    725,
		MinWidth:  540,
		MinHeight: 340,
		Hidden:    true,
		Mac: application.MacWindow{
			Appearance:  application.NSAppearanceNameDarkAqua,
			WindowLevel: application.MacWindowLevelModalPanel,
		},
		BackgroundColour: application.NewRGB(0x5e, 0x5e, 0x5e),
		URL:              "/?window=settings",
	})
	settingsWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		settingsWin.Hide()
		api.SettingsClosed()
	})
	api.SettingsWindow = func(show bool) {
		if show {
			// on the screen the panel is on (v1's), not where it was created
			macos.PlaceOnPanelScreen(settingsWin.NativeWindow())
			settingsWin.Show()
			settingsWin.Focus()
			macos.Activate()
		} else {
			settingsWin.Hide()
		}
	}

	// the theme's vibrancy and appearance (the page draws the rest)
	api.OnTheme = func(l themes.Look) { macos.SetLook(settingsWin.NativeWindow(), macos.Look(l)) }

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
		PanelLostFocus: func(why string) {
			debugf("panel lost focus: %s", why)
			panel.LostFocus()
		},
		PanelResized: panel.Resized,
		AppActivated: func() {
			// not when Clipiary activated itself (the panel is open then) or its settings were clicked
			if st.Get().ShowInAppSwitcher && !macos.WindowOpen() {
				debugf("activated: showing the panel")
				panel.Activated()
			}
		},
	})
	// a click on the Dock icon, or opening the running Clipiary again in the Finder: the panel, instead of
	// Wails' default, which shows every hidden window (the preview and the settings too)
	a.Event.RegisterApplicationEventHook(events.Mac.ApplicationShouldHandleReopen, func(e *application.ApplicationEvent) {
		e.Cancel()
		if !macos.WindowOpen() {
			debugf("reopened: showing the panel")
			panel.Activated()
		}
	})
	a.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		macos.SetupPanel(win.NativeWindow(), settings.PanelMinWidth, settings.PanelMinHeight, settings.PanelMaxWidth)
		macos.SetupPreview(previewWin.NativeWindow())
		api.ReloadTheme()
		macos.CreateStatusItem()
		s := st.Get()
		macos.SetStatusItemState(false, !s.ClipboardMonitoringEnabled && !s.CopyOnSelectEnabled)
		macos.SetInAppSwitcher(s.ShowInAppSwitcher)
	})

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	api.StartUpdater(ctx)
	go api.Capture.Run(ctx)
	go api.WatchPermissions(ctx.Done())
	a.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		startCopyOnSelect(ctx, api.Capture, panel)
		macos.SetHotKeyHandler(func(id int) {
			debugf("hotkey %d pressed", id)
			api.HotKey(id)
		})
		api.RegisterHotKeys()
		// diagnosing: the open hotkey's handler, as if pressed, after CLIPIARY_DEBUG_HOTKEY seconds
		if secs, err := strconv.Atoi(os.Getenv("CLIPIARY_DEBUG_HOTKEY")); err == nil {
			time.AfterFunc(time.Duration(secs)*time.Second, func() {
				debugf("simulated open hotkey")
				api.HotKey(1)
			})
		}
	})
	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}

// debug: CLIPIARY_DEBUG=1 logs why the panel shows and hides (diagnosing focus handling).
var debug = os.Getenv("CLIPIARY_DEBUG") != ""

func debugf(format string, args ...any) {
	if debug {
		log.Printf("debug: "+format, args...)
	}
}

// instanceID: one Clipiary per data directory (a development run with -data beside the installed one).
func instanceID(dataDir, defaultData string) string {
	if dataDir == defaultData {
		return BundleID
	}
	sum := sha256.Sum256([]byte(dataDir))
	return BundleID + "." + hex.EncodeToString(sum[:8])
}

// mainMenu is only seen with ShowInAppSwitcher (an accessory app has no menu bar of its own), but its key
// equivalents always work in the panel: the Edit menu gives WKWebView's text fields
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
func runHeadless(addr, dataDir, v1Dir, v1Defaults, releases, current string) {
	hub := bridge.NewHub()
	pb := &app.FakePasteboard{}
	sys := &app.FakeSystem{}
	api := app.Build(app.Options{DataDir: dataDir, Window: headlessWindow{}, Emit: hub, Pasteboard: pb, System: sys, Frontmost: func() (string, string) { return "com.apple.Terminal", "Terminal" }})
	if v1Dir != "" {
		app.ImportV1(api, dataDir, v1Dir, func() map[string]any {
			d := map[string]any{}
			if b, err := os.ReadFile(v1Defaults); err == nil {
				_ = json.Unmarshal(b, &d)
			}
			return d
		})
	}
	app.Seed(api)
	go api.Capture.Run(context.Background())
	if releases != "" {
		// tests: a fake feed, checked on request only, never installed (no Installer)
		api.Updater = update.New(update.Options{Current: current, Feed: update.File(releases), StateDir: dataDir, Emit: hub.Emit})
	}
	mux := http.NewServeMux()
	mux.Handle("/cl-ws", hub.Handler(api))
	// tests: another app copying (the fake pasteboard), as JSON {"Text": …, "HasText": true, …}
	mux.HandleFunc("POST /fake-copy", func(w http.ResponseWriter, r *http.Request) {
		var c capture.Clip
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		pb.Copy(c)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /fake-clipboard", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(pb.Contents())
	})
	// tests: how many ⌘V the app typed
	mux.HandleFunc("GET /fake-pastes", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(sys.PasteCount())
	})
	mux.Handle(app.ImagePath, api.Assets(http.NotFoundHandler()))
	mux.Handle(app.IconPath, api.Assets(http.NotFoundHandler()))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	log.Printf("Clipiary headless backend on ws://%s/cl-ws", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func (nativeWindow) ShowPreview(r app.Rect, w, h int) { macos.ShowPreview(r.X, r.Y, r.W, r.H, w, h) }
func (nativeWindow) HidePreview()                     { macos.HidePreview() }
func (headlessWindow) ShowPreview(app.Rect, int, int) {}
func (headlessWindow) HidePreview()                   {}
