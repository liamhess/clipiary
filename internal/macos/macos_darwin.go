// Package macos is Clipiary's AppKit layer: the menu bar item and the panel
// window's behaviour (placement below the item, closing when it loses focus,
// handing the focus back to the app the user came from). The Objective-C is
// in macos_darwin.m; its functions may be called from any goroutine.
package macos

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
#include "macos_darwin.h"
*/
import "C"

import (
	"sync"
	"unsafe"
)

// MenuItem is a status item menu entry.
type MenuItem int

// The status item menu's entries.
const (
	MenuShow    MenuItem = C.CL_MENU_SHOW
	MenuUpdates MenuItem = C.CL_MENU_UPDATES
	MenuQuit    MenuItem = C.CL_MENU_QUIT
)

// Handlers receive AppKit's callbacks, each on a goroutine of its own (never
// AppKit's main thread, which a handler calling back into Wails would block).
type Handlers struct {
	StatusItemClicked func(right bool)
	MenuItemChosen    func(MenuItem)
	// PanelLostFocus: the panel resigned key or the app went to the background, not by a click on the
	// status item or the panel's edge; why says which ("resigned key", "app resigned active").
	PanelLostFocus func(why string)
	// PanelResized: the user resized the panel to width×height.
	PanelResized func(width, height int)
	// AppActivated: Clipiary became the active app (⌘Tab, the Dock; also by its own doing).
	AppActivated func()
}

var (
	mu       sync.Mutex
	handlers Handlers
)

// SetHandlers installs the callbacks.
func SetHandlers(h Handlers) {
	mu.Lock()
	handlers = h
	mu.Unlock()
}

func current() Handlers {
	mu.Lock()
	defer mu.Unlock()
	return handlers
}

//export goStatusItemClicked
func goStatusItemClicked(right C.int) {
	if f := current().StatusItemClicked; f != nil {
		go f(right != 0)
	}
}

//export goMenuItemChosen
func goMenuItemChosen(tag C.int) {
	if f := current().MenuItemChosen; f != nil {
		go f(MenuItem(tag))
	}
}

//export goPanelLostFocus
func goPanelLostFocus(why C.int) {
	if f := current().PanelLostFocus; f != nil {
		reason := "resigned key"
		if why == 2 {
			reason = "app resigned active"
		}
		go f(reason)
	}
}

//export goPanelResized
func goPanelResized(w, h C.int) {
	if f := current().PanelResized; f != nil {
		go f(int(w), int(h))
	}
}

//export goAppActivated
func goAppActivated() {
	if f := current().AppActivated; f != nil {
		go f()
	}
}

// CreateStatusItem adds the menu bar item.
func CreateStatusItem() { C.clCreateStatusItem() }

// SetStatusItemState highlights the item (the panel is open) and dims it (capture is off).
func SetStatusItemState(highlighted, disabled bool) {
	C.clSetStatusItemState(cbool(highlighted), cbool(disabled))
}

// ShowStatusMenu opens the item's menu.
func ShowStatusMenu(withUpdates bool) { C.clShowStatusMenu(cbool(withUpdates)) }

// SetupPanel takes over the panel's NSWindow (Wails' NativeWindow()).
func SetupPanel(window unsafe.Pointer, minW, minH, maxW int) {
	C.clSetupPanel(window, C.int(minW), C.int(minH), C.int(maxW))
}

// ShowPanel shows the panel below the menu bar item, width×height at most.
func ShowPanel(width, height int) { C.clShowPanel(C.int(width), C.int(height)) }

// HidePanel hides it and reactivates the app the user came from.
func HidePanel() { C.clHidePanel() }

// PanelVisible reports whether the panel is on screen.
func PanelVisible() bool { return C.clPanelVisible() != 0 }

func cbool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}

// SetupPreview takes over the preview's NSWindow.
func SetupPreview(window unsafe.Pointer) { C.clSetupPreview(window) }

// ShowPreview shows the preview (width×height) beside the panel, centered on the row at x,y,w,h (the panel's page).
func ShowPreview(x, y, w, h float64, width, height int) {
	C.clShowPreview(C.double(x), C.double(y), C.double(w), C.double(h), C.int(width), C.int(height))
}

// HidePreview hides the preview.
func HidePreview() { C.clHidePreview() }

// Activate brings Clipiary to the front.
func Activate() { C.clActivate() }

// SetInAppSwitcher puts Clipiary into ⌘Tab's app switcher and the Dock (a regular app), or takes it out
// again (an accessory app).
func SetInAppSwitcher(on bool) { C.clSetInAppSwitcher(cbool(on)) }

// WindowOpen reports whether the panel or another window of Clipiary's (the settings) is on screen.
func WindowOpen() bool { return C.clWindowOpen() != 0 }

// Look is a theme's native look (internal/themes.Look).
type Look struct {
	// Material: "ultraThin", "thin", "regular", "thick", "ultraThick"; "" none.
	Material string
	// Appearance: "dark", "light", "" the system's.
	Appearance string
	// Radius is the panel's corner radius.
	Radius float64
}

// SetLook gives the panel the theme's vibrancy (behind the page, in the panel's shape) and the
// panel, the preview and settingsWindow (an NSWindow, nil none) its appearance.
func SetLook(settingsWindow unsafe.Pointer, l Look) {
	m := map[string]C.int{"": C.CL_MATERIAL_NONE, "ultraThin": C.CL_MATERIAL_ULTRA_THIN, "thin": C.CL_MATERIAL_THIN,
		"thick": C.CL_MATERIAL_THICK, "ultraThick": C.CL_MATERIAL_ULTRA_THICK}
	material, ok := m[l.Material]
	if !ok {
		material = C.CL_MATERIAL_REGULAR
	}
	appearance := C.int(C.CL_APPEARANCE_SYSTEM)
	switch l.Appearance {
	case "dark":
		appearance = C.CL_APPEARANCE_DARK
	case "light":
		appearance = C.CL_APPEARANCE_LIGHT
	}
	C.clSetLook(settingsWindow, material, appearance, C.double(l.Radius))
}

// PlaceOnPanelScreen centers window (an NSWindow) on the screen of the panel (or of the status item),
// unless it's there already.
func PlaceOnPanelScreen(window unsafe.Pointer) { C.clPlaceOnPanelScreen(window) }
