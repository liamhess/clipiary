package macos

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices
#include <stdlib.h>
#include "ax_darwin.h"
*/
import "C"

import (
	"sync"
	"unsafe"
)

// AXHandlers receive copy-on-select's callbacks. FrontmostChanged and
// SelectionEvent run on goroutines; CommandV on AppKit's main thread while
// the key is held back from the app in front, so it must be quick (and not
// wait for the main thread).
type AXHandlers struct {
	FrontmostChanged func()
	SelectionEvent   func()
	// CommandV: ⌘V in another app; early: before that app has it (the event tap), else after (the monitor).
	CommandV func(early bool)
}

var (
	axMu       sync.Mutex
	axHandlers AXHandlers
)

// SetAXHandlers installs the callbacks.
func SetAXHandlers(h AXHandlers) {
	axMu.Lock()
	axHandlers = h
	axMu.Unlock()
}

func axCurrent() AXHandlers {
	axMu.Lock()
	defer axMu.Unlock()
	return axHandlers
}

//export goFrontmostChanged
func goFrontmostChanged() {
	if f := axCurrent().FrontmostChanged; f != nil {
		go f()
	}
}

//export goSelectionEvent
func goSelectionEvent() {
	if f := axCurrent().SelectionEvent; f != nil {
		go f()
	}
}

//export goCommandV
func goCommandV(early C.int) {
	if f := axCurrent().CommandV; f != nil {
		f(early != 0)
	}
}

// StartAppMonitor reports activations of other apps (FrontmostChanged).
func StartAppMonitor() { C.clStartAppMonitor() }

// FrontmostPID is the process id of the app in front.
func FrontmostPID() int { return int(C.clFrontmostPID()) }

// AttachObserver watches app pid's focus and selection (SelectionEvent); 0 stops.
func AttachObserver(pid int) { C.clAttachObserver(C.int(pid)) }

// ActivateThirdParty asks Chromium and Electron app pid to build its accessibility tree.
func ActivateThirdParty(pid int) { C.clActivateThirdParty(C.int(pid)) }

// Selection is what's selected in the app in front.
type Selection struct {
	HasText bool
	Text    string
	Secure  bool
	Reason  string
}

// ReadSelection reads app pid's selected text.
func ReadSelection(pid int) Selection {
	s := C.clReadSelection(C.int(pid))
	defer C.clSelectionFree(s)
	out := Selection{Secure: s.secure != 0, Reason: goString(s.reason)}
	if s.text.n >= 0 {
		out.HasText, out.Text = true, goString(s.text)
	}
	return out
}

// InputMonitoringTrusted: Input Monitoring is granted (the paste tap needs it).
func InputMonitoringTrusted() bool { return C.clInputMonitoringTrusted() != 0 }

// RequestInputMonitoring asks for Input Monitoring (macOS shows its prompt once).
func RequestInputMonitoring() bool { return C.clRequestInputMonitoring() != 0 }

// StartPasteTap creates the ⌘V event tap; false while it can't (permissions).
func StartPasteTap() bool { return C.clStartPasteTap() != 0 }

// StartPasteMonitor watches ⌘V without the tap (after the app had it).
func StartPasteMonitor() { C.clStartPasteMonitor() }

// PostCopy types ⌘C into the app in front.
func PostCopy() { C.clPostCopy() }

// OpenURL opens a URL (System Settings' privacy panes).
func OpenURL(u string) {
	c := C.CString(u)
	defer C.free(unsafe.Pointer(c))
	C.clOpenURL(c)
}
