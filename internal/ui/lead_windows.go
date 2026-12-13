//go:build windows

package ui

import (
	"unsafe"
)

var (
	styledButtonProc uintptr
	pGetSysBrush     = user32.NewProc("GetSysColorBrush")
	pGetSysColor     = user32.NewProc("GetSysColor")
	pFrameRect       = user32.NewProc("FrameRect")
	pDrawFocusRect   = user32.NewProc("DrawFocusRect")
	pDrawText        = user32.NewProc("DrawTextW")
)

var leadTextColor = color(246, 249, 242)

func windowsHighContrast() bool {
	var hc struct {
		size, flags uint32
		scheme      *uint16
	}
	hc.size = uint32(unsafe.Sizeof(hc))
	ok, _, _ := pSystemParametersInfo.Call(0x0042, uintptr(hc.size), uintptr(unsafe.Pointer(&hc)), 0)
	return ok != 0 && hc.flags&1 != 0
}

// Native radio and disclosure buttons retain their input and accessibility behavior.
func styledButtonWindow(w uintptr, msg uint32, wp, lp, id, data uintptr) uintptr {
	a := currentApp
	if a != nil {
		paint := a.paintLead
		if id == idInfoTitle {
			paint = a.paintInfoToggle
		}
		switch msg {
		case wmPaint:
			var ps paintStruct
			dc, _, _ := pBeginPaint.Call(w, uintptr(unsafe.Pointer(&ps)))
			paint(w, dc)
			pEndPaint.Call(w, uintptr(unsafe.Pointer(&ps)))
			return 0
		case 0x0318: // WM_PRINTCLIENT
			paint(w, wp)
			return 0
		case wmEraseBkgnd:
			return 1
		}
	}
	if msg == 0x0082 { // WM_NCDESTROY
		pRemoveSubclass.Call(w, styledButtonProc, id)
	}
	result, _, _ := pDefSubclass.Call(w, uintptr(msg), wp, lp)
	switch msg {
	case 0x000c, 0x00f1, 0x00f3, 0x0007, 0x0008, 0x0015, 0x001a, 0x0128, 0x031a: // check, press, focus, system colors/settings, UI state, theme
		pInvalidateRect.Call(w, 0, 0)
	}
	return result
}

func (a *app) paintLead(w, dc uintptr) {
	var bounds rect
	pGetClientRect.Call(w, uintptr(unsafe.Pointer(&bounds)))
	checked := send(w, 0x00f0, 0, 0) == 1                    // BM_GETCHECK
	face, ink, edge := uintptr(15), uintptr(18), uintptr(16) // button face, text and shadow
	if checked {
		face, ink, edge = 13, 14, 13 // system selection and selection text
	}
	faceBrush, _, _ := pGetSysBrush.Call(face)
	border, _, _ := pGetSysBrush.Call(edge)
	foreground, _, _ := pGetSysColor.Call(ink)
	if checked && !windowsHighContrast() {
		faceBrush, foreground, border = a.brushLead, leadTextColor, a.brushLead
	}
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&bounds)), faceBrush)
	pFrameRect.Call(dc, uintptr(unsafe.Pointer(&bounds)), border)

	font := send(w, 0x0031, 0, 0) // WM_GETFONT
	old, _, _ := pSelectObject.Call(dc, font)
	defer pSelectObject.Call(dc, old)
	pSetTextColor.Call(dc, foreground)
	pSetBkMode.Call(dc, 1)
	label := bounds
	label.Left, label.Right = a.px(6), bounds.Right-a.px(6)
	title := utf(textOf(w))
	const format = 0x0811 // DT_CENTER | DT_WORDBREAK | DT_NOPREFIX
	measured := label
	pDrawText.Call(dc, uintptr(unsafe.Pointer(title)), ^uintptr(0), uintptr(unsafe.Pointer(&measured)), format|0x0400)
	label.Top += max(0, (bounds.Bottom-bounds.Top-(measured.Bottom-measured.Top))/2)
	pDrawText.Call(dc, uintptr(unsafe.Pointer(title)), ^uintptr(0), uintptr(unsafe.Pointer(&label)), format)
	if focus, _, _ := pGetFocus.Call(); focus == w {
		d := a.px(3)
		focusRect := rect{d, d, bounds.Right - d, bounds.Bottom - d}
		pDrawFocusRect.Call(dc, uintptr(unsafe.Pointer(&focusRect)))
	}
}

const infoArrowWidth = 19

func (a *app) paintInfoToggle(w, dc uintptr) {
	var bounds rect
	pGetClientRect.Call(w, uintptr(unsafe.Pointer(&bounds)))
	background, ink := a.brushPanel, leadTextColor
	if windowsHighContrast() {
		background, _, _ = pGetSysBrush.Call(5) // COLOR_WINDOW
		ink, _, _ = pGetSysColor.Call(8)        // COLOR_WINDOWTEXT
	}
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&bounds)), background)
	old, _, _ := pSelectObject.Call(dc, send(w, 0x0031, 0, 0))
	defer pSelectObject.Call(dc, old)
	pSetTextColor.Call(dc, ink)
	pSetBkMode.Call(dc, 1)
	arrow := "▾"
	if a.infoCollapsed {
		arrow = "▸"
	}
	const singleLine = 0x0824 // DT_SINGLELINE | DT_VCENTER | DT_NOPREFIX
	marker := bounds
	marker.Right = a.px(infoArrowWidth - 3)
	pDrawText.Call(dc, uintptr(unsafe.Pointer(utf(arrow))), ^uintptr(0), uintptr(unsafe.Pointer(&marker)), singleLine|1)
	label := bounds
	label.Left += a.px(infoArrowWidth)
	title := utf(textOf(w))
	// The arrow alone indicates expansion. Keep native focus and keyboard
	// handling without painting a selection box around the Info View title.
	pDrawText.Call(dc, uintptr(unsafe.Pointer(title)), ^uintptr(0), uintptr(unsafe.Pointer(&label)), singleLine|0x8000)
}
