package macos

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
#include "pasteboard_darwin.h"
*/
import "C"

import (
	"encoding/json"
	"strings"
	"unsafe"
)

// Clip is what the general pasteboard holds.
type Clip struct {
	ChangeCount int
	Types       []string
	// HasText: there is a plain-text form (Text may still be empty).
	HasText bool
	Text    string
	RTF     []byte
	HTML    string
	// PNG: the image, when there is no text.
	PNG []byte
}

// Pasteboard is the general pasteboard (NSPasteboard), from any goroutine.
type Pasteboard struct{}

// ChangeCount is the pasteboard's change counter.
func (Pasteboard) ChangeCount() int { return int(C.clPasteboardChangeCount()) }

// Read reads the pasteboard: the text (with its RTF and HTML forms when rich), else an image as PNG.
func (Pasteboard) Read(rich bool) Clip {
	c := C.clPasteboardRead(cbool(rich))
	defer C.clClipFree(c)
	out := Clip{ChangeCount: int(c.changeCount), RTF: goBytes(c.rtf), PNG: goBytes(c.png)}
	if t := goString(c.types); t != "" {
		out.Types = strings.Split(t, "\n")
	}
	if c.text.n >= 0 {
		out.HasText, out.Text = true, goString(c.text)
	}
	out.HTML = goString(c.html)
	return out
}

// ReadText reads only the pasteboard's plain text (ok: there is one), without the
// image conversion Read does: cheap enough for the ⌘V event tap.
func (Pasteboard) ReadText() (text string, ok bool) {
	b := C.clPasteboardReadText()
	defer C.free(b.p)
	return goString(b), b.n >= 0
}

// Write puts text (with RTF and HTML forms, if given) or, with png, an image on the
// pasteboard; it returns the new change count (-1: it failed).
func (Pasteboard) Write(text string, rtf []byte, html string, png []byte) int {
	t, r, h, p := cBytes([]byte(text)), cBytes(rtf), cBytes([]byte(html)), cBytes(png)
	defer func() {
		for _, b := range []C.CLBytes{t, r, h, p} {
			C.free(b.p)
		}
	}()
	return int(C.clPasteboardWrite(t, r, h, p))
}

// FrontmostApp is the app in front: its bundle ID and name ("" when unknown).
func FrontmostApp() (bundleID, name string) {
	b := C.clFrontmostApp()
	defer C.free(b.p)
	s := goString(b)
	bundleID, name, _ = strings.Cut(s, "\n")
	return bundleID, name
}

// Defaults reads an app's preferences (as `defaults read domain`), JSON values only.
func Defaults(domain string) map[string]any {
	d := C.CString(domain)
	defer C.free(unsafe.Pointer(d))
	b := C.clDefaultsJSON(d)
	defer C.free(b.p)
	out := map[string]any{}
	_ = json.Unmarshal(goBytes(b), &out)
	return out
}

func goBytes(b C.CLBytes) []byte {
	if b.p == nil || b.n <= 0 {
		return nil
	}
	return C.GoBytes(b.p, b.n)
}

func goString(b C.CLBytes) string { return string(goBytes(b)) }

// cBytes copies b to C memory (the caller frees p); empty is a zero-length value, not none.
func cBytes(b []byte) C.CLBytes {
	if len(b) == 0 {
		return C.CLBytes{p: nil, n: 0}
	}
	return C.CLBytes{p: C.CBytes(b), n: C.int(len(b))}
}
