package planner

// guardOffsets reserves one exterior raw state on each side of the K pairs.
// The extra reserve is deliberately excluded from the advertised width.
func guardOffsets(width int) (int64, int64) {
	left := width / 2
	return int64(-2 - 2*left), int64(2*(width-left) - 1)
}

// GuardedWindow finds the largest fully guarded two-parity window within a
// consecutive run of passing CHECK STARTS. lag converts a before-A index to
// its check start. There is no same-parity scan and no arbitrary width cap.
func GuardedWindow(start, end, lag int64, minimum int) (Window, bool) {
	if minimum < 1 || lag < 0 || end < start || end < lag {
		return Window{}, false
	}
	if start < lag {
		start = lag // A cannot be scheduled before the reference origin.
	}
	width := int((end - start - 1) / 2)
	for ; width >= minimum; width-- {
		left, right := guardOffsets(width)
		lo, hi := start-lag-left, end-lag-right
		if lo&1 != 0 {
			lo++
		}
		if hi&1 != 0 {
			hi--
		}
		if lo > hi {
			continue
		}
		aim := (lo + hi) / 2
		if aim&1 != 0 {
			aim++
		}
		return Window{Start: start, End: end, Aim: aim, Width: width,
			GuardStart: aim + left, GuardEnd: aim + right, Lag: lag}, true
	}
	return Window{}, false
}

type span struct{ start, end int64 }

// constrainedWindow maximizes the actual guarded width while respecting a
// legal interval for the EVEN before-A middle. The passing run itself is not
// shortened. This is timing-constraint clipping, not a minimum-plus-padding cap.
func constrainedWindow(s span, lag int64, minimum int, aimLow, aimHigh int64) (Window, bool) {
	full, ok := GuardedWindow(s.start, s.end, lag, minimum)
	if !ok || aimLow > aimHigh {
		return Window{}, false
	}
	if aimLow < 0 {
		aimLow = 0
	}
	if aimLow&1 != 0 {
		aimLow++
	}
	if aimHigh&1 != 0 {
		aimHigh--
	}
	if aimLow > aimHigh {
		return Window{}, false
	}
	aim := full.Aim
	if aim < aimLow {
		aim = aimLow
	}
	if aim > aimHigh {
		aim = aimHigh
	}
	for width := full.Width; width >= minimum; width-- {
		left, right := guardOffsets(width)
		if aim+left >= 0 && aim+left+lag >= s.start && aim+right+lag <= s.end {
			return Window{Start: s.start, End: s.end, Aim: aim, Width: width, GuardStart: aim + left, GuardEnd: aim + right, Lag: lag}, true
		}
	}
	return Window{}, false
}

func earliestMiddle(s span, lag int64, width int, aimLow int64) (int64, bool) {
	left, right := guardOffsets(width)
	lo, hi := s.start-lag-left, s.end-lag-right
	if lo < aimLow {
		lo = aimLow
	}
	if lo&1 != 0 {
		lo++
	}
	return lo, lo >= 0 && lo+left >= 0 && lo <= hi
}

func windowsFor(spans []span, lag int64, minimum int, earliestGuard int64) []Window {
	out := make([]Window, 0, len(spans))
	for _, s := range spans {
		lo := s.start
		if earliestGuard+lag > lo {
			lo = earliestGuard + lag
		}
		if w, ok := GuardedWindow(lo, s.end, lag, minimum); ok {
			w.Start = s.start
			out = append(out, w)
		}
	}
	return out
}

func widthMinimum(windows []Window) int {
	if len(windows) == 0 {
		return 0
	}
	minimum := windows[0].Width
	for _, w := range windows[1:] {
		if w.Width < minimum {
			minimum = w.Width
		}
	}
	return minimum
}
