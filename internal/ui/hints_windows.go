//go:build windows

package ui

import (
	"syscall"
	"unsafe"

	"exeggscape/internal/model"
)

var (
	pScreenToClient = user32.NewProc("ScreenToClient")
	pGetParent      = user32.NewProc("GetParent")
	pGetComboInfo   = user32.NewProc("GetComboBoxInfo")
	pSubclass       = comctl32.NewProc("SetWindowSubclass")
	pDefSubclass    = comctl32.NewProc("DefSubclassProc")
	pRemoveSubclass = comctl32.NewProc("RemoveWindowSubclass")
	pGetDC          = user32.NewProc("GetDC")
	pReleaseDC      = user32.NewProc("ReleaseDC")
	pSelectObject   = gdi32.NewProc("SelectObject")
	pTextExtent     = gdi32.NewProc("GetTextExtentPoint32W")
)

type comboInfo struct {
	Size              uint32
	Item, Button      rect
	State             uint32
	Combo, Edit, List uintptr
}
type headerHit struct {
	Point point
	Flags uint32
	Item  int32
}

var optionProc uintptr
var pTrackMouseEvent = user32.NewProc("TrackMouseEvent")
var pGetCursorPos = user32.NewProc("GetCursorPos")

func trackPointerLeave(window uintptr, nonClient bool) {
	t := struct {
		Size, Flags uint32
		Window      uintptr
		HoverTime   uint32
	}{Flags: 2, Window: window}
	if nonClient {
		t.Flags |= 0x10
	}
	t.Size = uint32(unsafe.Sizeof(t))
	pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&t)))
}

func (a *app) setHint(key string) {
	a.cancelHover()
	if a.infoCollapsed {
		return
	}
	if key == "" {
		key = "info_idle"
	}
	if a.fold.active() {
		a.pendingFoldHint = key
		return
	}
	if key == a.infoKey && a.lastInfo != "" {
		return
	}
	previous, oldKey := a.hintExample(), a.infoKey
	a.infoKey = key
	value := infoViewText(a.settings.AppLanguage, key)
	example := a.hintExample()
	a.updateInfoTitle(example)
	field := a.controls[idInfo]
	if b := example.text; b.W > 0 {
		a.fitHintFont(b, value)
		if previous.text != b || a.lastInfo == "" {
			// The parent will repair exposed edges in the same frame.
			pSetWindowPos.Call(field, 0, uintptr(a.px(b.X)), uintptr(a.px(b.Y)),
				uintptr(a.px(b.W)), uintptr(a.px(b.H)), 0x001c)
			pInvalidateRect.Call(field, 0, 0)
		}
	}
	if a.lastInfo != value {
		setText(field, value)
	}
	a.lastInfo = value
	if b := hintDamage(previous, oldKey, example, key); b.W > 0 {
		r := rect{a.px(b.X), a.px(b.Y), a.px(b.X + b.W), a.px(b.Y + b.H)}
		pInvalidateRect.Call(a.window, uintptr(unsafe.Pointer(&r)), 0)
	}
}

// Prefer the regular text size. Measure wrapped lines in the actual
// Windows font and DPI before using a smaller size for a long translation.
func (a *app) fitHintFont(b box, value string) {
	w := a.controls[idInfo]
	if font, ok := a.hintFonts[a.infoKey]; ok {
		if send(w, 0x0031, 0, 0) != font {
			send(w, wmSetFont, font, 0)
		}
		return
	}
	dc, _, _ := pGetDC.Call(w)
	if dc == 0 {
		return
	}
	defer pReleaseDC.Call(w, dc)
	old, _, _ := pSelectObject.Call(dc, a.fonts[0])
	defer pSelectObject.Call(dc, old)
	text := utf(value)
	font := a.fonts[0]
	for _, index := range [...]int{0, 4, 5, 1} {
		font = a.fonts[index]
		pSelectObject.Call(dc, font)
		bounds := rect{Right: a.px(b.W) - 1}
		pDrawText.Call(dc, uintptr(unsafe.Pointer(text)), ^uintptr(0), uintptr(unsafe.Pointer(&bounds)), 0x0c10) // CALCRECT | NOPREFIX | WORDBREAK
		if bounds.Bottom <= a.px(b.H) && bounds.Right <= a.px(b.W) {
			break
		}
	}
	if a.hintFonts == nil {
		a.hintFonts = make(map[string]uintptr)
	}
	a.hintFonts[a.infoKey] = font
	if send(w, 0x0031, 0, 0) != font {
		send(w, wmSetFont, font, 0)
	}
}

// Fit the localized phase name beside the reference images.
func (a *app) updateInfoTitle(example hintExample) {
	b := example.titleBox(a.layout.Controls[idInfoTitle])
	if b.W <= 0 {
		return
	}
	field := a.controls[idInfoTitle]
	// The disclosure already has its final position from layout.
	// Its caption may change without moving the native button.
	title := a.t("info")
	if example.game.W == 0 && example.timerPanel.W > 0 {
		title += " · EonTimer"
	}
	if example.game.W > 0 {
		full := title + " · " + a.t(illustratedPhase(a.infoKey))
		if a.settings.GameLanguage != model.English {
			full += " (" + model.English.NativeName() + ")"
		}
		dc, _, _ := pGetDC.Call(field)
		if dc != 0 {
			old, _, _ := pSelectObject.Call(dc, a.fonts[3])
			label, _ := syscall.UTF16FromString(full)
			var extent point
			ok, _, _ := pTextExtent.Call(dc, uintptr(unsafe.Pointer(&label[0])), uintptr(len(label)-1), uintptr(unsafe.Pointer(&extent)))
			pSelectObject.Call(dc, old)
			pReleaseDC.Call(field, dc)
			if ok != 0 && extent.X+2 <= a.px(b.W-infoArrowWidth) {
				title = full
			}
		}
	} else if example.row.W > 0 {
		title += " · " + a.t("ten_lines_example")
	}
	setLabel(field, title)
}

func (a *app) focusHint() {
	w, _, _ := pGetFocus.Call()
	for w != 0 && w != a.window {
		for id, host := range a.controls {
			if w == host {
				a.setHint(controlHint(id, a.settings))
				return
			}
		}
		w, _, _ = pGetParent.Call(w)
	}
}

func (a *app) pointerHint(screen point) {
	if a.infoCollapsed || a.fold.active() || !a.hintInput.pointer(screen) {
		return
	}
	p := screen
	if ok, _, _ := pScreenToClient.Call(a.window, uintptr(unsafe.Pointer(&p))); ok == 0 || a.scale <= 0 {
		return
	}
	x, y := int(float64(p.X)/a.scale), int(float64(p.Y)/a.scale)
	for id, b := range a.layout.Controls {
		if (id == idPageRange || id == idNextPage || id == idPreviousPage) && (a.result == nil || a.pageCapacity <= 0 || len(a.result.Routes) <= a.pageCapacity) {
			continue
		}
		if !b.contains(x, y) {
			continue
		}
		if id == idInfo {
			a.hoverHint("info_idle")
			return
		}
		if id == idResults {
			a.hoverHint(a.reportHint(screen))
			return
		}
		a.hoverHint(controlHint(id, a.settings))
		return
	}
	a.hoverHint("info_idle")
}

// Empty space under the last row is neutral, just like the margins.
func (a *app) reportHint(screen point) string {
	list := a.controls[idResults]
	header := send(list, lvmFirst+31, 0, 0)
	h := headerHit{Point: screen}
	pScreenToClient.Call(header, uintptr(unsafe.Pointer(&h.Point)))
	var bounds rect
	pGetClientRect.Call(header, uintptr(unsafe.Pointer(&bounds)))
	if h.Point.Y >= 0 && h.Point.Y < bounds.Bottom {
		i := int(int32(send(header, 0x1206, 0, uintptr(unsafe.Pointer(&h))))) // HDM_HITTEST
		if i >= 0 && i < len(a.report.hints) {
			return a.report.hints[i].hint
		}
		return "info_idle"
	}
	if count := len(a.report.rows); count > 0 {
		var last rect
		if send(list, lvmFirst+14, uintptr(count-1), uintptr(unsafe.Pointer(&last))) != 0 {
			pScreenToClient.Call(list, uintptr(unsafe.Pointer(&screen)))
			if screen.Y >= bounds.Bottom && screen.Y < last.Bottom {
				return "recommendation_hint"
			}
		}
	}
	return "info_idle"
}

// A dropped native combo runs its own message loop. Read the item under the
// cursor from its list window without changing selection or starting a search.
func (a *app) installOptionHints() {
	if optionProc == 0 {
		optionProc = syscall.NewCallback(optionWindow)
	}
	for _, id := range []int{idMode, idMethod, idApp, idGame, idSpecies} {
		info := comboInfo{Size: uint32(unsafe.Sizeof(comboInfo{}))}
		if ok, _, _ := pGetComboInfo.Call(a.controls[id], uintptr(unsafe.Pointer(&info))); ok != 0 && info.List != 0 {
			pSubclass.Call(info.List, optionProc, uintptr(id), 0)
		}
	}
}

func optionWindow(w uintptr, msg uint32, wp, lp, id, data uintptr) uintptr {
	a := currentApp
	switch msg {
	case 0x0200: // WM_MOUSEMOVE, list-client coordinates
		if a != nil {
			var at point
			if ok, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&at))); ok != 0 && !a.hintInput.pointer(at) {
				break
			}
			item := send(w, 0x01a9, 0, lp) // LB_ITEMFROMPOINT
			if item>>16 == 0 {
				key := controlHint(int(id), a.settings)
				index := int(item & 0xffff)
				switch int(id) {
				case idMode:
					key = modeHint(model.BallOnly)
					if index == 1 {
						key = modeHint(model.BaitRock)
					}
				case idMethod:
					if index < len(a.methods) {
						key = anchorKey(a.methods[index])
					}
				}
				a.hoverHint(key)
			}
		}
	case 0x0082: // WM_NCDESTROY
		pRemoveSubclass.Call(w, optionProc, id)
	}
	r, _, _ := pDefSubclass.Call(w, uintptr(msg), wp, lp)
	return r
}

func (a *app) nextDialogControl(w, l uintptr) {
	next := w
	if l == 0 {
		focus, _, _ := pGetFocus.Call()
		next, _, _ = pGetNextDlgTabItem.Call(a.window, focus, w)
	}
	if next == 0 {
		return
	}
	pSetFocus.Call(next)
	if send(next, 0x0087, 0, 0)&8 != 0 { // WM_GETDLGCODE: DLGC_HASSETSEL
		send(next, 0x00B1, 0, ^uintptr(0)) // EM_SETSEL: ready to type or paste a replacement
	}
	a.focusHint()
}

func (a *app) editFrame(id int) rect {
	b := a.layout.Controls[id]
	if b.W == 0 {
		return rect{}
	}
	return rect{a.px(b.X - 3), a.px(b.Y - 3), a.px(b.X + b.W + 3), a.px(b.Y + b.H + 3)}
}

func (a *app) redrawEditFrame(id int) {
	if r := a.editFrame(id); r.Right > r.Left {
		pInvalidateRect.Call(a.window, uintptr(unsafe.Pointer(&r)), 0)
	}
}

func (a *app) paintEditFocus(dc uintptr) {
	focus, _, _ := pGetFocus.Call()
	if focus == 0 {
		return
	}
	for _, id := range editFields {
		if a.controls[id] != focus {
			continue
		}
		r := a.editFrame(id)
		brush := a.brushExample
		if windowsHighContrast() {
			brush, _, _ = pGetSysBrush.Call(13) // COLOR_HIGHLIGHT
		}
		for i := int32(0); i < max(int32(1), a.px(2)); i++ {
			pFrameRect.Call(dc, uintptr(unsafe.Pointer(&r)), brush)
			r.Left++
			r.Top++
			r.Right--
			r.Bottom--
		}
		return
	}
}
