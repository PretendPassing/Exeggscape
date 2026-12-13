//go:build windows

package ui

import "time"

const hoverTimer = 0x5143

func (a *app) cancelHover() {
	if a.hover.pending != "" {
		killTimer.Call(a.window, hoverTimer)
		a.hover.pending = ""
	}
}

func (a *app) hoverHint(key string) {
	if a.infoCollapsed || a.fold.active() {
		return
	}
	now := time.Now()
	if a.hover.offer(now, key, a.infoKey) || (a.hover.pending != "" && !now.Before(a.hover.due)) {
		a.applyHover(now)
	}
}

// SetTimer repeats by default. Process only the most recent request and
// disarm the timer as soon as the frame has been displayed or cancelled.
func (a *app) applyHover(now time.Time) {
	key, wait := a.hover.take(now)
	if wait > 0 {
		delay := (wait + time.Millisecond - 1) / time.Millisecond
		if ok, _, _ := setTimer.Call(a.window, hoverTimer, uintptr(delay), 0); ok != 0 {
			return
		}
		key, _ = a.hover.take(a.hover.due)
	}
	killTimer.Call(a.window, hoverTimer)
	if key != "" {
		a.setHint(key)
	}
}
