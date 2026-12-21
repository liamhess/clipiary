package macos

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework Carbon
#include "hotkey_darwin.h"
*/
import "C"

import "sync"

var (
	hkMu      sync.Mutex
	hkHandler func(id int)
)

// SetHotKeyHandler receives the presses of the registered hotkeys (on a goroutine).
func SetHotKeyHandler(f func(id int)) {
	hkMu.Lock()
	hkHandler = f
	hkMu.Unlock()
}

//export goHotKey
func goHotKey(id C.int) {
	hkMu.Lock()
	f := hkHandler
	hkMu.Unlock()
	if f != nil {
		go f(int(id))
	}
}

// RegisterHotKey registers a global hotkey (modifiers as NSEvent's bits); false: taken by another app.
func RegisterHotKey(id, keyCode, modifiers int) bool {
	return C.clRegisterHotKey(C.int(id), C.int(keyCode), C.int(modifiers)) != 0
}

// UnregisterAllHotKeys removes every hotkey Clipiary registered.
func UnregisterAllHotKeys() { C.clUnregisterAllHotKeys() }
