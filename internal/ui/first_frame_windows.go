//go:build windows

package ui

import "unsafe"

// showReady stages the first paint behind DWM. A permanent
// WS_EX_COMPOSITED surface would also buffer every drag and fold.
const (
	formExStyle      = 0
	formStyle        = 0x00CF0000 | 0x02000000 // WS_OVERLAPPEDWINDOW | WS_CLIPCHILDREN
	dwmCloak         = 13
	dwmNoTransitions = 3
	drawFrame        = 0x0581 // RDW_INVALIDATE | RDW_ALLCHILDREN | RDW_UPDATENOW | RDW_FRAME
)

var (
	flushGDI = gdi32.NewProc("GdiFlush")
	flushDWM = dwmapi.NewProc("DwmFlush")
)

func windowFlag(window, attr uintptr, enabled bool) bool {
	if pDwmSetAttribute.Find() != nil {
		return false
	}
	var v int32
	if enabled {
		v = 1
	}
	hr, _, _ := pDwmSetAttribute.Call(window, attr, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	return int32(hr) >= 0
}

// Native list headers, edit focus and other child surfaces are only fully
// realised after ShowWindow. Keep that first paint off screen where DWM
// supports it. Never wait on a timer or on user input to reveal the form.
func (a *app) showReady() {
	w := a.window
	var before, after rect
	pGetClientRect.Call(w, uintptr(unsafe.Pointer(&before)))
	paused := windowFlag(w, dwmNoTransitions, true)
	hidden := windowFlag(w, dwmCloak, true)
	pShowWindow.Call(w, 5)
	pGetClientRect.Call(w, uintptr(unsafe.Pointer(&after)))
	if before != after && after.Right > 0 && after.Bottom > 0 {
		a.resize()
	}
	pSetFocus.Call(a.controls[idSeed])
	var cursor point
	if ok, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok != 0 {
		a.pointerHint(cursor)
	}
	pRedrawWindow.Call(w, 0, 0, drawFrame)
	flushGDI.Call()
	a.starting = false
	if hidden {
		windowFlag(w, dwmCloak, false)
	}
	if paused {
		// Restore the normal system transitions after this first frame.
		if flushDWM.Find() == nil {
			flushDWM.Call()
		}
		windowFlag(w, dwmNoTransitions, false)
	}
}
