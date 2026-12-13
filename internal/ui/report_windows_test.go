//go:build windows

package ui

import (
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"exeggscape/internal/model"
	"exeggscape/internal/planner"
)

// Exercise actual common controls: a correct slice of column names alone does
// not show that the native header grew past its initial 100-pixel window.
func TestNativeReportHeaderAndContext(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	icc := struct{ Size, Classes uint32 }{8, 1}
	pInitCommonControls.Call(uintptr(unsafe.Pointer(&icc)))
	instance, _, _ := pGetModuleHandle.Call(0)
	parent, _, err := pCreateWindow.Call(0, uintptr(unsafe.Pointer(utf("STATIC"))), 0, 0x00cf0000, 0, 0, 1250, 982, 0, 0, instance, 0)
	if parent == 0 {
		t.Fatal(err)
	}
	a := &app{window: parent, instance: instance, settings: defaults(), controls: map[int]uintptr{}, scale: 1, dpiScale: 1, species: model.SpeciesList(), selected: -1}
	a.createResources()
	defer func() { pDestroyWindow.Call(parent); a.freeResources() }()
	if err := a.createControls(); err != nil {
		t.Fatal(err)
	}
	a.setHint("info_idle")
	for _, size := range [][2]int{{1240, 980}, {1110, 780}, {1470, 980}} {
		pSetWindowPos.Call(parent, 0, 0, 0, uintptr(size[0]), uintptr(size[1]), 0x0016)
		for _, lang := range model.Languages() {
			for _, mode := range []model.Mode{model.BaitRock, model.BallOnly} {
				a.settings.AppLanguage, a.settings.Mode = lang, mode
				r := planner.Route{Phases: []int{4841, 3147, 4251}, Windows: []planner.Window{{Width: 29}, {Width: 69}, {Width: 16}}, Weakest: 16}
				if mode == model.BallOnly {
					r.Phases = r.Phases[:1]
					r.Windows = r.Windows[:1]
				}
				a.result = &planner.Result{Routes: []planner.Route{r, r, r, r, r, r}}
				a.selected = 0
				a.resize()
				list := a.controls[idResults]
				hdr := send(list, lvmFirst+31, 0, 0)
				cols := resultColumns(a.settings, a.layout.Controls[idResults].W)
				if got := int(send(hdr, 0x1200, 0, 0)); got != len(cols) {
					t.Fatalf("%s/%s: %d native headers, want %d", lang, mode, got, len(cols))
				}
				var listRC, hdrRC rect
				pGetClientRect.Call(list, uintptr(unsafe.Pointer(&listRC)))
				pGetClientRect.Call(hdr, uintptr(unsafe.Pointer(&hdrRC)))
				if hdrRC.Right < listRC.Right-1 || hdrRC.Bottom <= 0 {
					t.Fatalf("truncated header: %+v list %+v", hdrRC, listRC)
				}
				var prior int32
				for i, col := range cols {
					var cell rect
					if send(hdr, 0x1207, uintptr(i), uintptr(unsafe.Pointer(&cell))) == 0 || cell.Left != prior || cell.Right <= cell.Left || cell.Right > listRC.Right {
						t.Fatalf("header %d outside table: %+v / %+v", i, cell, listRC)
					}
					if i > 0 {
						row := rect{Top: int32(i), Left: 0}
						if send(list, lvmFirst+56, 0, uintptr(unsafe.Pointer(&row))) == 0 || row.Left != cell.Left || row.Right != cell.Right {
							t.Fatalf("misaligned %s: row %+v header %+v", col.name, row, cell)
						}
					}
					var label [180]uint16
					native := listColumn{Mask: 4, Text: &label[0], TextMax: int32(len(label))}
					if send(list, lvmFirst+95, uintptr(i), uintptr(unsafe.Pointer(&native))) == 0 || syscall.UTF16ToString(label[:]) != col.name {
						t.Fatalf("column %d missing %q", i, col.name)
					}
					prior = cell.Right
				}
				if int(send(list, lvmFirst+4, 0, 0)) != 6 || a.pageCapacity < 6 {
					t.Fatalf("six rows must be visible: capacity %d", a.pageCapacity)
				}
				getStyle := user32.NewProc("GetWindowLongW")
				style, _, _ := getStyle.Call(list, ^uintptr(15))
				if style&(wsVScroll|0x00100000) != 0 {
					t.Fatalf("unexpected scrollbar: %#x", style)
				}
				// Mark a row with application data. A refresh of the same
				// page must retain the native item and its selection.
				marker := listItem{Mask: 4, Item: 2, Param: 187}
				if send(list, lvmFirst+76, 0, uintptr(unsafe.Pointer(&marker))) == 0 {
					t.Fatal("mark row")
				}
				a.selected = 2
				a.renderRoutes()
				marker.Param = 0
				if send(list, lvmFirst+75, 0, uintptr(unsafe.Pointer(&marker))) == 0 || marker.Param != 187 || int(send(list, lvmFirst+12, ^uintptr(0), 2)) != 2 {
					t.Fatal("refresh replaced rows or lost selection")
				}
				if a.infoKey != "info_idle" {
					t.Fatalf("selecting route opened %q", a.infoKey)
				}
				a.setHint(controlHint(idCopy1, a.settings))
				example := a.hintExample()
				if example.game.W <= 0 || example.timerTabs.W <= 0 || example.timerPanel.W <= 0 || illustratedPhase(a.infoKey) != phaseKeys(mode)[0] {
					t.Fatal("copy focus did not show the shared phase editor, version tabs and the matching in-game input")
				}
				if !strings.Contains(textOf(a.controls[idInfoTitle]), a.t(phaseKeys(mode)[0])) {
					t.Fatal("the phase hint must identify the current action")
				}
				a.setHint(controlHint(idSelectedTitle, a.settings))
				if a.hintExample().timerPanel.W <= 0 || a.hintExample().game.W != 0 {
					t.Fatal("the route title did not switch back to the EonTimer reference")
				}
				a.setHint(controlHint(idPID, a.settings))
				if a.hintExample().timerPanel.W != 0 || a.hintExample().row.W <= 0 {
					t.Fatal("PID kept timer reference")
				}
				a.setHint("info_idle")
			}
		}
	}
}

func TestNativeTabActivatesFieldAndInfoView(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	icc := struct{ Size, Classes uint32 }{8, 1}
	pInitCommonControls.Call(uintptr(unsafe.Pointer(&icc)))
	instance, _, _ := pGetModuleHandle.Call(0)
	name := utf("ExeggscapeFieldFocusTest")
	c := windowClass{Proc: syscall.NewCallback(dispatchWindow), Instance: instance, Name: name}
	c.Size = uint32(unsafe.Sizeof(c))
	if atom, _, err := pRegisterClass.Call(uintptr(unsafe.Pointer(&c))); atom == 0 {
		t.Fatal(err)
	}
	defer pBrandUnregisterClass.Call(uintptr(unsafe.Pointer(name)), instance)
	w, _, err := pCreateWindow.Call(formExStyle, uintptr(unsafe.Pointer(name)), 0, formStyle, 10, 10, 1240, 980, 0, 0, instance, 0)
	if w == 0 {
		t.Fatal(err)
	}
	a := &app{window: w, starting: true, infoKey: "info_idle", instance: instance, settings: defaults(), controls: map[int]uintptr{}, scale: 1, dpiScale: 1, species: model.SpeciesList(), selected: -1, suppress: true}
	previous := currentApp
	currentApp = a
	defer func() { currentApp = previous; pDestroyWindow.Call(w); a.freeResources() }()
	a.createResources()
	if err := a.createControls(); err != nil {
		t.Fatal(err)
	}
	a.loadControls()
	a.resize()
	a.suppress = false
	a.showReady()
	style, _, _ := user32.NewProc("GetWindowLongW").Call(w, ^uintptr(19)) // GWL_EXSTYLE
	if style&0x02000000 != 0 {
		t.Fatal("full-window compositing still active after startup")
	}
	if a.starting || a.layout.Info.W == 0 || a.lastInfo == "" {
		t.Fatal("form incomplete after its initial native paint")
	}
	var cloak int32
	getDWM := dwmapi.NewProc("DwmGetWindowAttribute")
	if getDWM.Find() == nil {
		if hr, _, _ := getDWM.Call(w, 14, uintptr(unsafe.Pointer(&cloak)), unsafe.Sizeof(cloak)); int32(hr) >= 0 && cloak&1 != 0 {
			t.Fatal("first frame left hidden by the application")
		}
	}
	var pointer point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pointer)))
	for _, tc := range []struct {
		previous, field int
		key             string
	}{
		{idSpecies, idSeed, "info_seed"}, {idSeed, idPID, "info_pid"},
		{idMethod, idMinimum, "minimum_hint"}, {idMinimum, idCount, "info_count"},
	} {
		pSetFocus.Call(a.controls[tc.previous])
		window := a.controls[tc.field]
		before := textOf(window)
		a.hintInput.keyboard(pointer)
		m := message{Window: a.controls[tc.previous], ID: 0x0100, WParam: 9, Point: pointer} // WM_KEYDOWN, VK_TAB
		if handled, _, _ := pIsDialogMessage.Call(w, uintptr(unsafe.Pointer(&m))); handled == 0 {
			t.Fatalf("Tab before %s was not handled", tc.key)
		}
		a.focusHint()
		a.pointerHint(pointer)
		focus, _, _ := pGetFocus.Call()
		r, b := a.editFrame(tc.field), a.layout.Controls[tc.field]
		if focus != window || a.infoKey != tc.key || textOf(window) != before ||
			textOf(a.controls[idInfo]) != infoViewText(a.settings.AppLanguage, tc.key) ||
			r.Left >= a.px(b.X) || r.Top >= a.px(b.Y) || r.Right <= a.px(b.X+b.W) || r.Bottom <= a.px(b.Y+b.H) {
			t.Fatalf("Tab to %s lost focus, its outline, its hint or its original value", tc.key)
		}
		if (tc.field == idPID || tc.field == idSeed) != (a.hintExample().row.W > 0) {
			t.Fatalf("%s: incorrect Ten Lines picture", tc.key)
		}
		send(w, 0x0028, 1, 0) // previous tab stop, as used for reverse traversal
		focus, _, _ = pGetFocus.Call()
		if focus != a.controls[tc.previous] {
			t.Fatalf("backward traversal from %s skipped the previous field", tc.key)
		}
	}
	// Stop on a neutral area after crossing the Seed control. The timer
	// must clear the picture even without a subsequent mouse event.
	a.hintInput = hintInput{}
	a.setHint("info_seed")
	toScreen := user32.NewProc("ClientToScreen")
	for _, at := range []point{{2, 2}, {a.px(40), a.px(a.layout.Results.Y + a.layout.Results.H - 12)}} {
		toScreen.Call(a.window, uintptr(unsafe.Pointer(&at)))
		a.setHint("info_seed")
		a.pointerHint(at)
		if a.hover.pending != "info_idle" || a.infoKey != "info_seed" {
			t.Fatal("neutral gap should not clear instantly")
		}
		a.applyHover(a.hover.due)
		if a.infoKey != "info_idle" || a.hintExample().row.W != 0 || textOf(a.controls[idInfo]) != a.t("info_idle") {
			t.Fatal("stale hover on neutral area")
		}
	}
	a.setHint("info_seed")
	a.hoverHint("info_idle")
	a.setHint("info_pid")
	a.applyHover(time.Now().Add(time.Second))
	if a.infoKey != "info_pid" {
		t.Fatal("late hover overrode Tab")
	}
	toggle := a.controls[idInfoTitle]
	visible := user32.NewProc("IsWindowVisible")
	if a.infoCollapsed || send(toggle, 0x00f0, 0, 0) != 1 {
		t.Fatal("Info View should start expanded")
	}
	openHeight := a.layout.Controls[idResults].H
	pSetFocus.Call(toggle)
	send(toggle, 0x00f5, 0, 0) // BM_CLICK sends the real button notification to the parent.
	if a.fold.active() {
		a.stepFold(a.fold.start.Add(a.fold.duration / 2))
		midHeight := a.layout.Controls[idResults].H
		send(w, wmSize, 0, 0)
		if !a.fold.active() || a.layout.Controls[idResults].H != midHeight {
			t.Fatal("redundant size notification interrupted the fold")
		}
		if shown, _, _ := visible.Call(a.controls[idInfo]); shown == 0 || a.layout.Controls[idResults].H <= openHeight {
			t.Fatal("first closing frame removed the body before moving the controls")
		}
	}
	a.setHint("copy_text_a")
	a.resize()
	if shown, _, _ := visible.Call(a.controls[idInfo]); !a.infoCollapsed || shown != 0 ||
		a.layout.Controls[idResults].H <= openHeight || a.hintExample().timerPanel.W != 0 {
		t.Fatal("hover or resize reopened the collapsed Info View")
	}
	send(toggle, 0x00f5, 0, 0)
	if a.fold.active() {
		a.stepFold(a.fold.start.Add(a.fold.duration / 2))
		if shown, _, _ := visible.Call(a.controls[idInfo]); shown == 0 || textOf(a.controls[idInfo]) == "" {
			t.Fatal("first opening frame contained a blank Info View")
		}
	}
	a.stepFold(time.Now().Add(foldDuration))
	if shown, _, _ := visible.Call(a.controls[idInfo]); a.infoCollapsed || shown == 0 || a.layout.Controls[idResults].H != openHeight {
		t.Fatal("could not restore the original Info View")
	}
	pSetFocus.Call(a.controls[idHelp])
	a.focusHint()
	if a.infoKey != "info_guide" || a.hintExample().timerPanel.W != 0 ||
		textOf(a.controls[idInfo]) != a.t("info_guide") {
		t.Fatal("focusing Quick guide should show its description alone")
	}
}

// Render into a real GDI bitmap so that a missing paint branch cannot pass
// just because the rectangles were laid out correctly.
func TestNativePhasePaintsTimerAndGameTogether(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a := &app{layout: computeLayout(1224, 940, false), scale: 1}
	a.createResources()
	defer a.freeResources()
	dc, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, dc)
	mem, _, _ := gdi32.NewProc("CreateCompatibleDC").Call(dc)
	defer gdi32.NewProc("DeleteDC").Call(mem)
	bitmap, _, _ := gdi32.NewProc("CreateCompatibleBitmap").Call(dc, 1224, 940)
	defer pDeleteObject.Call(bitmap)
	if dc == 0 || mem == 0 || bitmap == 0 {
		t.Fatal("cannot create test drawing surface")
	}
	prev, _, _ := pSelectObject.Call(mem, bitmap)
	defer pSelectObject.Call(mem, prev)
	getPixel := gdi32.NewProc("GetPixel")
	background := rect{0, 0, 1224, 940}
	for _, key := range []string{"copy_text_a", "copy_bait_a", "copy_ball_after_bait", "copy_ball_a"} {
		pFillRect.Call(mem, uintptr(unsafe.Pointer(&background)), a.brushCanvas)
		a.infoKey = key
		a.paintHintExample(mem)
		e := a.hintExample()
		for _, area := range []box{e.timerTabs, e.timerPanel, e.game} {
			palette := make(map[uintptr]bool)
			for y := area.Y + 2; y < area.Y+area.H-1; y += 3 {
				for x := area.X + 2; x < area.X+area.W-1; x += 5 {
					value, _, _ := getPixel.Call(mem, uintptr(x), uintptr(y))
					palette[value] = true
				}
			}
			if len(palette) < 5 {
				t.Fatalf("%s: screenshot area %+v was not painted", key, area)
			}
		}
	}
}
