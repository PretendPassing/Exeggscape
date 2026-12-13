//go:build windows

package ui

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"exeggscape/internal/model"
	"exeggscape/internal/planner"
)

type completion struct {
	result planner.Result
	err    error
}
type app struct {
	window, instance                                             uintptr
	controls                                                     map[int]uintptr
	settings                                                     Settings
	suppress                                                     bool
	scale                                                        float64
	layout                                                       geometry
	viewport                                                     viewportSize
	dpiScale                                                     float64
	pageStart, pageCapacity                                      int
	resizing, infoCollapsed                                      bool
	buffered, beginningPaint                                     bool
	infoKey, lastInfo, pendingFoldHint                           string
	hintInput                                                    hintInput
	hover                                                        hoverQueue
	starting                                                     bool
	hintFonts                                                    map[string]uintptr
	fonts                                                        [6]uintptr
	fold                                                         infoFold
	report                                                       reportView
	brushCanvas, brushPanel, brushHeader, brushEdit, brushBorder uintptr
	badgePixels                                                  []byte
	badgeInfo                                                    bitmapInfo
	searcherPicture, targetPicture                               guideBitmap
	timerTabsPicture, timerPanelPicture                          guideBitmap
	phasePictures                                                map[string]guideBitmap
	brushExample, brushLead                                      uintptr
	species                                                      []model.Species
	methods                                                      []model.Method
	result                                                       *planner.Result
	selected                                                     int
	token                                                        uint64
	cancel                                                       context.CancelFunc
	searching                                                    bool
	mu                                                           sync.Mutex
	completed                                                    map[uint64]completion
	progress                                                     map[uint64]planner.Progress
}

var currentApp *app
var windowProcedure uintptr

func Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if pSetDpiAwareness.Find() == nil {
		pSetDpiAwareness.Call(^uintptr(3))
	}
	// Decode immutable screenshot data while Win32 prepares the form.
	go guidePictures()
	icc := struct{ Size, Classes uint32 }{8, 1}
	pInitCommonControls.Call(uintptr(unsafe.Pointer(&icc)))
	instance, _, err := pGetModuleHandle.Call(0)
	if instance == 0 {
		return err
	}
	a := &app{starting: true, infoKey: "info_idle", instance: instance, controls: make(map[int]uintptr), settings: readSettings(settingsPath()), suppress: true,
		scale: 1, dpiScale: 1, species: model.SpeciesList(), selected: -1, completed: make(map[uint64]completion), progress: make(map[uint64]planner.Progress)}
	currentApp = a
	// Buffered painting is thread-local. Keep a direct GDI fallback.
	if ok, _, _ := bufferedPaintInit.Call(); ok == 0 {
		a.buffered = true
		defer bufferedPaintUninit.Call()
	}
	defer func() { currentApp = nil }()
	windowProcedure = syscall.NewCallback(dispatchWindow)
	name := utf("ExeggscapeRewrite1")
	cursor, _, _ := pLoadCursor.Call(0, 32512)
	largeIcon, smallIcon, iconErr := brandIcons(instance, 96)
	if iconErr != nil {
		largeIcon, _, _ = pLoadIcon.Call(0, 32512)
		smallIcon = largeIcon
	}
	c := windowClass{Size: uint32(unsafe.Sizeof(windowClass{})), Style: 3, Proc: windowProcedure,
		Instance: instance, Icon: largeIcon, SmallIcon: smallIcon, Cursor: cursor, Name: name}
	if atom, _, err := pRegisterClass.Call(uintptr(unsafe.Pointer(&c))); atom == 0 {
		return fmt.Errorf("RegisterClassExW: %w", err)
	}
	defer releaseBrandIconsForClass(name, instance)
	w, _, err := pCreateWindow.Call(formExStyle, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(utf("Exeggscape"))),
		formStyle, 100, 60, 1240, 980, 0, 0, instance, 0)
	if w == 0 {
		return fmt.Errorf("CreateWindowExW: %w", err)
	}
	a.window = w
	defer func() {
		// Destroy the native window before its brushes/fonts and class-owned
		// cached icons are released. Normal WM_CLOSE has already destroyed it.
		pDestroyWindow.Call(w)
		a.freeResources()
	}()
	if pGetDpi.Find() == nil {
		dpi, _, _ := pGetDpi.Call(w)
		if dpi > 0 {
			a.dpiScale = float64(dpi) / 96
			a.scale = a.dpiScale
		}
	}
	_ = setBrandWindowIcons(w, instance, uint32(96*a.scale))
	// Size only after the actual monitor DPI is known. Keep the initial window
	// inside the work area when it can accommodate the minimum logical size.
	var work rect
	pSystemParametersInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&work)), 0)
	width, height := a.px(1240), a.px(980)
	if available := work.Right - work.Left - 40; available > 0 && width > available {
		width = available
	}
	if available := work.Bottom - work.Top - 40; available > 0 && height > available {
		height = available
	}
	pSetWindowPos.Call(w, 0, uintptr(work.Left+20), uintptr(work.Top+20), uintptr(width), uintptr(height), 0x0014)
	var dark int32 = 1
	if pDwmSetAttribute.Find() == nil {
		pDwmSetAttribute.Call(w, 20, uintptr(unsafe.Pointer(&dark)), 4)
	}
	var client rect
	pGetClientRect.Call(w, uintptr(unsafe.Pointer(&client)))
	if client.Right > 0 && client.Bottom > 0 {
		a.scale, _, _ = fitViewport(int(client.Right), int(client.Bottom), a.dpiScale)
	}
	a.createResources()
	if err := a.createControls(); err != nil {
		pDestroyWindow.Call(w)
		return err
	}
	a.installOptionHints()
	a.loadControls()
	a.suppress = false
	a.setStatus(a.t("ready") + " · " + a.t("input_hint"))
	a.resize()
	a.showReady()
	var tracked uintptr
	var nonClient bool
	var m message
	for {
		r, _, err := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) == -1 {
			return fmt.Errorf("GetMessageW: %w", err)
		}
		if r == 0 {
			break
		}
		keyboard := m.ID >= 0x0100 && m.ID <= 0x0109
		if keyboard {
			a.hintInput.keyboard(m.Point)
		}
		if m.ID == 0x0200 || m.ID == 0x00a0 {
			if tracked != m.Window || nonClient != (m.ID == 0x00a0) {
				tracked, nonClient = m.Window, m.ID == 0x00a0
				trackPointerLeave(tracked, nonClient)
			}
			a.pointerHint(m.Point)
		} else if m.ID == 0x02a3 || m.ID == 0x02a2 {
			if tracked == m.Window && nonClient == (m.ID == 0x02a2) {
				tracked = 0
			}
			var pt point
			if ok, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); ok != 0 {
				a.pointerHint(pt)
			}
		} else if m.ID == 0x0201 || m.ID == 0x0204 || m.ID == 0x0207 {
			a.hintInput.fromKeyboard = false
			a.pointerHint(m.Point)
		}
		// Enter on the disclosure operates it instead of the form’s default search button.
		if m.Window == a.controls[idInfoTitle] && m.ID == 0x0100 && m.WParam == 13 {
			if m.LParam&(1<<30) == 0 {
				send(m.Window, 0x00f5, 0, 0) // BM_CLICK
			}
			continue
		}
		if handled, _, _ := pIsDialogMessage.Call(w, uintptr(unsafe.Pointer(&m))); handled != 0 {
			if keyboard {
				a.focusHint()
			}
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		if keyboard {
			a.focusHint()
		}
	}
	return nil
}

func dispatchWindow(window uintptr, id uint32, w, l uintptr) uintptr {
	a := currentApp
	if a != nil {
		switch id {
		case 0x001c: // WM_ACTIVATEAPP
			if w == 0 && a.controls[idInfo] != 0 {
				a.setHint("info_idle")
			}
		case wmCommand:
			id, code := int(w&0xffff), int((w>>16)&0xffff)
			if code == 0x0100 || code == 0x0200 { // EN_SETFOCUS / EN_KILLFOCUS
				a.redrawEditFrame(id)
			}
			if a.suppress || a.starting {
				return 0
			}
			if code == 0x0100 || code == 3 && (id == idApp || id == idGame || id == idSpecies || id == idMode || id == idMethod) {
				a.setHint(controlHint(id, a.settings))
			}
			a.command(id, code)
			return 0
		case 0x0028: // WM_NEXTDLGCTL on a regular top-level window
			a.nextDialogControl(w, l)
			return 0
		case wmNotify:
			if a.suppress || a.starting {
				return 0
			}
			// WM_NOTIFY supplies an OS-owned NMHDR address valid for this
			// synchronous callback; it is not an address retained from Go memory.
			n := (*notification)(unsafe.Pointer(l))
			if n.ID == idResults && n.Code == 0xffffff9b { // LVN_ITEMCHANGED = -101
				// The same native notification allocation contains NMLISTVIEW;
				// this typed view is consumed before returning to Windows.
				x := (*listNotification)(unsafe.Pointer(l))
				if x.NewState&2 != 0 && x.Item >= 0 && a.result != nil && a.pageStart+int(x.Item) < len(a.result.Routes) {
					a.selected = a.pageStart + int(x.Item)
					a.renderSelection()
				}
			}
			return 0
		case 0x0113: // WM_TIMER
			if w == hoverTimer {
				a.applyHover(time.Now())
				return 0
			}
			if w == infoTimer {
				a.stepFold(time.Now())
				return 0
			}
		case wmSize:
			if a.window != 0 && !a.starting && w != 1 { // SIZE_MINIMIZED
				a.syncViewport(false)
			}
			return 0
		case wmGetMinMax:
			// WM_GETMINMAXINFO owns this writable native buffer for the
			// duration of the callback; no Go heap pointer crosses the ABI.
			i := (*minMaxInfo)(unsafe.Pointer(l))
			i.MinTrack = point{600, 435}
			return 0
		case wmDPIChanged:
			a.dpiScale = float64(w&0xffff) / 96
			_ = setBrandWindowIcons(window, a.instance, uint32(w&0xffff))
			// WM_DPICHANGED supplies a native suggested RECT valid until
			// this callback returns; SetWindowPos consumes its values now.
			r := (*rect)(unsafe.Pointer(l))
			pSetWindowPos.Call(window, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x0014)
			// SetWindowPos can also deliver WM_SIZE synchronously.
			a.syncViewport(false)
			return 0
		case wmPaint:
			a.paint(window)
			return 0
		case wmEraseBkgnd:
			// BeginPaint is about to fill this entire update region. A
			// separate child-window erase still needs its background now.
			if !a.beginningPaint && !a.starting {
				a.paintRegion(w, window, rect{})
			}
			return 1
		case wmCtlColorStatic, wmCtlColorButton:
			pSetTextColor.Call(w, color(231, 240, 225))
			pSetBkMode.Call(w, 2)
			if l == a.controls[idTitle] || l == a.controls[idSubtitle] || l == a.controls[idAppLabel] || l == a.controls[idGameLabel] {
				pSetBkColor.Call(w, color(27, 62, 39))
				return a.brushHeader
			}
			pSetBkColor.Call(w, color(14, 31, 21))
			return a.brushPanel
		case wmCtlColorEdit, wmCtlColorList:
			pSetTextColor.Call(w, color(231, 240, 225))
			pSetBkColor.Call(w, color(7, 18, 12))
			return a.brushEdit
		case wmProgress:
			a.acceptProgress(uint64(w))
			return 0
		case wmResult:
			a.acceptResult(uint64(w))
			return 0
		case wmClose:
			a.captureSettings()
			if a.cancel != nil {
				a.cancel()
			}
			_ = writeSettings(settingsPath(), a.settings)
			pDestroyWindow.Call(window)
			return 0
		case wmDestroy:
			a.cancelHover()
			a.stopFold()
			pPostQuitMessage.Call(0)
			return 0
		case 0x0400:
			return uintptr(0x534b0000 | idSearch) // DM_GETDEFID for Enter/Tab navigation.
		}
	}
	r, _, _ := pDefWindowProc.Call(window, uintptr(id), w, l)
	return r
}

func (a *app) createControls() error {
	labels := []int{idAppLabel, idGameLabel, idSpeciesLabel, idSeedLabel, idPIDLabel, idModeLabel, idMethodLabel, idMinimumLabel, idCountLabel, idStatus, idTitle, idSubtitle, idResultsTitle, idSelectedTitle, idPageRange, idDetails, idCredits, idInstruction, idLeadLabel, idInfo, idWindow1, idWindow2, idWindow3}
	for _, id := range labels {
		var style uint32
		if id == idTitle {
			style = 0x0200
		} else if id == idPageRange {
			style = 1 // SS_CENTER
		} else if id == idCredits {
			style = 0x0002 // SS_RIGHT, beside Quick guide
		}
		w, err := newControl("STATIC", "", style, a.window, a.instance, id)
		if err != nil {
			return err
		}
		a.controls[id] = w
	}
	for _, id := range []int{idApp, idGame, idSpecies, idMode, idMethod} {
		style := uint32(3 | wsVScroll | wsTabStop)
		if id == idMode {
			style |= 0x00020000 // WS_GROUP, ends the lead radio group
		}
		w, err := newControl("COMBOBOX", "", style, a.window, a.instance, id)
		if err != nil {
			return err
		}
		a.controls[id] = w
	}
	for _, id := range editFields {
		style := uint32(0x0080 | wsBorder | wsTabStop)
		w, err := newControl("EDIT", "", style, a.window, a.instance, id)
		if err != nil {
			return err
		}
		a.controls[id] = w
		if id == idSeed || id == idPID {
			send(w, 0x00C5, 10, 0)
		} else {
			send(w, 0x00C5, 12, 0)
		}
	}
	if styledButtonProc == 0 {
		styledButtonProc = syscall.NewCallback(styledButtonWindow)
	}
	for _, id := range []int{idLead, idLeadLower, idSearch, idCopy1, idCopy2, idCopy3, idInfoTitle, idHelp, idPreviousPage, idNextPage} {
		style := uint32(wsTabStop | 0x2000)
		switch id {
		case idLead:
			style = wsTabStop | 0x00020000 | 9 // BS_AUTORADIOBUTTON, WS_GROUP
		case idLeadLower:
			style = 9
		case idInfoTitle:
			style = wsTabStop | 0x1003 // BS_PUSHLIKE | BS_AUTOCHECKBOX
		case idSearch:
			style |= 0x00020000 | 1
		}
		w, err := newControl("BUTTON", "", style, a.window, a.instance, id)
		if err != nil {
			return err
		}
		a.controls[id] = w
		if id == idLead || id == idLeadLower || id == idInfoTitle {
			pSubclass.Call(w, styledButtonProc, uintptr(id), 0)
		}
		if id == idInfoTitle {
			send(w, 0x00f1, 1, 0) // BM_SETCHECK: the Info View starts expanded.
		}
	}
	w, err := newControl("SysListView32", "", 1|4|8|0x0040|wsBorder|wsTabStop, a.window, a.instance, idResults)
	if err != nil {
		return err
	}
	a.controls[idResults] = w
	// Keep selection and double buffering, but leave unused table space clean.
	send(w, lvmFirst+54, 0, 0x00010020)
	send(w, lvmFirst+1, 0, color(12, 28, 19))
	send(w, lvmFirst+36, 0, color(231, 240, 225))
	send(w, lvmFirst+38, 0, color(12, 28, 19))
	a.applyFonts()
	// Dialog traversal follows the visible form rather than creation batches.
	var previous uintptr
	for _, id := range []int{idApp, idGame, idSpecies, idSeed, idPID, idLead, idLeadLower, idMode, idMethod, idMinimum, idCount, idSearch, idPreviousPage, idNextPage, idResults, idCopy1, idCopy2, idCopy3, idInfoTitle, idHelp} {
		w := a.controls[id]
		pSetWindowPos.Call(w, previous, 0, 0, 0, 0, 0x0013)
		previous = w
	}
	return nil
}
