//go:build windows

package ui

import (
	"time"
	"unsafe"

	"exeggscape/internal/model"
)

var (
	setTimer   = user32.NewProc("SetTimer")
	killTimer  = user32.NewProc("KillTimer")
	beginMoves = user32.NewProc("BeginDeferWindowPos")
	deferMove  = user32.NewProc("DeferWindowPos")
	endMoves   = user32.NewProc("EndDeferWindowPos")
)

const infoTimer = 0x5142

func (a *app) stopFold() {
	if a.fold.active() {
		killTimer.Call(a.window, infoTimer)
		a.fold = infoFold{}
	}
}

func (a *app) toggleInfo(close bool) {
	a.cancelHover()
	reversing := a.fold.active()
	a.stopFold()
	a.pendingFoldHint = ""
	if !reversing {
		if close {
			// Keep the visible instruction until it slides out of view.
			a.setHint("info_toggle")
		} else {
			// Populate the hidden text before the first pixel appears.
			a.infoKey = "info_idle"
			if a.hintInput.fromKeyboard {
				a.infoKey = "info_toggle"
			}
			a.lastInfo = infoViewText(a.settings.AppLanguage, a.infoKey)
			send(a.controls[idInfo], wmSetFont, a.fonts[0], 0)
			setLabel(a.controls[idInfo], a.lastInfo)
		}
	}
	a.infoCollapsed = close
	a.fold = newInfoFold(time.Now(), a.layout.Footer.W, a.layout.Footer.H, close)
	var animate int32
	// SPI_GETCLIENTAREAANIMATION respects the Windows animation preference.
	pSystemParametersInfo.Call(0x1042, 0, uintptr(unsafe.Pointer(&animate)), 0)
	if animate != 0 && a.fold.duration > 0 {
		if ok, _, _ := setTimer.Call(a.window, infoTimer, 15, 0); ok != 0 {
			if !close {
				a.fitFoldPage()
			}
			// Initial pagination and native setup must not consume frames.
			a.fold.start = time.Now()
			return
		}
	}
	a.stepFold(a.fold.start.Add(a.fold.duration))
}

func (a *app) stepFold(now time.Time) {
	if !a.fold.active() {
		return
	}
	height, done := a.fold.heightAt(now)
	old := a.layout
	if !done && old.Footer.H == height {
		return
	}
	g := layoutAtFooter(old.Footer.W, old.Height, height)
	if a.settings.Mode == model.BallOnly {
		arrangePhaseButtons(&g, 1)
	}
	g.Controls[idTitle], g.Controls[idSubtitle] = old.Controls[idTitle], old.Controls[idSubtitle]
	if done {
		a.stopFold()
	}
	a.layout = g
	// Move the list edge and route controls together. The form, column
	// headers, guide button and credit stay in place throughout the motion.
	ids := [...]int{idResults, idSelectedTitle, idDetails, idCopy1, idCopy2, idCopy3, idWindow1, idWindow2, idWindow3, idInstruction, idInfoTitle, idInfo}
	moves := make([]placement, 0, len(ids))
	for _, id := range ids {
		from, wasVisible := old.Controls[id]
		to, visible := g.Controls[id]
		if !visible {
			if wasVisible {
				moves = append(moves, a.place(id, box{}, hideChild|3))
			}
			continue
		}
		if wasVisible && from == to {
			continue
		}
		var flags uintptr
		if id != idResults {
			flags |= noCopy
		}
		if !wasVisible {
			flags |= showChild
		}
		moves = append(moves, a.place(id, to, flags))
	}
	placeTogether(moves)
	if done {
		if !a.infoCollapsed {
			if a.pendingFoldHint != "" {
				a.setHint(a.pendingFoldHint)
			} else {
				var cursor point
				if ok, _, _ := pGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok != 0 {
					a.pointerHint(cursor)
				}
			}
		}
		a.pendingFoldHint = ""
		a.fitFoldPage()
	}
	// A single deferred invalidation leaves the message loop free to take
	// input. Do not force a full synchronous paint between animation ticks.
	r := rect{0, a.px(min(old.Selected.Y, g.Selected.Y) - 10), a.px(g.Footer.W), a.px(g.Height)}
	pRedrawWindow.Call(a.window, uintptr(unsafe.Pointer(&r)), 0, 0x0481) // INVALIDATE | ALLCHILDREN | FRAME
}

// The fold only changes height. If the visible page is unchanged, avoid
// measuring every column and rewriting the selection and phase controls.
func (a *app) fitFoldPage() {
	if a.result == nil || len(a.result.Routes) == 0 {
		return
	}
	capacity := a.rowsPerPage(a.controls[idResults])
	if foldNeedsPage(len(a.result.Routes), a.pageCapacity, capacity) {
		a.renderRoutes()
	} else {
		a.pageCapacity = capacity
	}
}
