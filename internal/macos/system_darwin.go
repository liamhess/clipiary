package macos

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices -framework ServiceManagement
#include <stdlib.h>
#include "system_darwin.h"
*/
import "C"

import (
	"errors"
	"strings"
	"unsafe"
)

// AXTrusted: Clipiary may use Accessibility (paste into other apps, copy-on-select).
func AXTrusted() bool { return C.clAXTrusted() != 0 }

// PostPaste types ⌘V into the app in front.
func PostPaste() { C.clPostPaste() }

// WaitKeyUp waits (at most timeout ms) until keyCode and ⌃⌥⇧ are released.
func WaitKeyUp(keyCode, timeoutMs int) { C.clWaitKeyUp(C.int(keyCode), C.int(timeoutMs)) }

// AppIcon is the app's icon as a px×px PNG, nil if there's no app with bundleID.
func AppIcon(bundleID string, px int) []byte {
	b := C.CString(bundleID)
	defer C.free(unsafe.Pointer(b))
	out := C.clAppIcon(b, C.int(px))
	defer C.free(out.p)
	if out.p == nil {
		return nil
	}
	return C.GoBytes(out.p, out.n)
}

// Locale is how the user's region writes numbers and times.
type Locale struct {
	// ID is a BCP 47 tag (en-DE).
	ID       string `json:"id"`
	Grouping string `json:"grouping"`
	Decimal  string `json:"decimal"`
	Hour24   bool   `json:"hour24"`
}

// CurrentLocale reads the user's locale.
func CurrentLocale() Locale {
	out := C.clLocale()
	defer C.free(out.p)
	f := strings.Split(string(C.GoBytes(out.p, out.n)), "\n")
	for len(f) < 4 {
		f = append(f, "")
	}
	id, _, _ := strings.Cut(f[0], "@") // en_DE@rg=dezzzz → en_DE
	return Locale{ID: strings.ReplaceAll(id, "_", "-"), Grouping: f[1], Decimal: f[2], Hour24: f[3] == "1"}
}

// OtherInstances is how many other Clipiarys run (the same bundle ID: v1, another v2 build), and how many
// of them started before this one.
func OtherInstances() (all, older int) {
	var o C.int
	n := C.clOtherInstances(&o)
	return int(n), int(o)
}

// LoginItem is whether macOS starts Clipiary at login: on, or added but turned off in System Settings (denied).
func LoginItem() (on, denied bool) {
	st := C.clLoginItem()
	return st == 1, st == 2
}

// SetLoginItem adds the running bundle to the login items, or removes it.
func SetLoginItem(on bool) error {
	var c C.int
	if on {
		c = 1
	}
	msg := C.clSetLoginItem(c)
	if msg == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(msg))
	return errors.New(C.GoString(msg))
}

// OpenLoginItems opens System Settings' Login Items.
func OpenLoginItems() { C.clOpenLoginItems() }
