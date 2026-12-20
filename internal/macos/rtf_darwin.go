package macos

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
#include "rtf_darwin.h"
*/
import "C"

import (
	"encoding/json"
	"unsafe"
)

// RTFRun is a stretch of RTF text with one formatting.
type RTFRun struct {
	Text   string  `json:"text"`
	Bold   bool    `json:"bold"`
	Italic bool    `json:"italic"`
	Mono   bool    `json:"mono"`
	Link   string  `json:"link"`
	Size   float64 `json:"size"`
}

// RTFRuns decodes RTF (NSAttributedString) into its runs; nil if it isn't RTF.
func RTFRuns(rtf []byte) []RTFRun {
	if len(rtf) == 0 {
		return nil
	}
	p := C.CBytes(rtf)
	defer C.free(p)
	out := C.clRTFRuns(p, C.int(len(rtf)))
	if out.p == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(out.p))
	var runs []RTFRun
	_ = json.Unmarshal(C.GoBytes(out.p, out.n), &runs)
	return runs
}
