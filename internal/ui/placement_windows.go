//go:build windows

package ui

// A visibility change is part of the same operation as moving the
// neighbours. Showing or hiding a child separately exposes stale pixels.
type placement struct {
	window            uintptr
	x, y, w, h, flags uintptr
}

const (
	moveQuietly = 0x001c // SWP_NOZORDER | SWP_NOREDRAW | SWP_NOACTIVATE
	showChild   = 0x0040
	hideChild   = 0x0080
	noCopy      = 0x0100
)

func (a *app) place(id int, b box, flags uintptr) placement {
	return placement{a.controls[id], uintptr(a.px(b.X)), uintptr(a.px(b.Y)), uintptr(a.px(b.W)), uintptr(a.px(b.H)), moveQuietly | flags}
}

// Use the same placement path for the initial layout and every animation
// frame. If Windows cannot allocate a batch, keep redraw suppressed until
// every individual move has been made.
func placeTogether(moves []placement) {
	if len(moves) == 0 {
		return
	}
	batch, _, _ := beginMoves.Call(uintptr(len(moves)))
	for _, m := range moves {
		if batch == 0 {
			break
		}
		batch, _, _ = deferMove.Call(batch, m.window, 0, m.x, m.y, m.w, m.h, m.flags)
	}
	if batch != 0 {
		if ok, _, _ := endMoves.Call(batch); ok != 0 {
			return
		}
	}
	for _, m := range moves {
		pSetWindowPos.Call(m.window, 0, m.x, m.y, m.w, m.h, m.flags)
	}
}
