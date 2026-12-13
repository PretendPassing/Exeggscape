package ui

import (
	"math"
	"time"
)

const foldDuration = 160 * time.Millisecond

// Work in logical pixels and elapsed time. A delayed UI message skips a
// frame, never a button press. Reversals start from the last painted frame.
type infoFold struct {
	start    time.Time
	from, to int
	duration time.Duration
}

func newInfoFold(now time.Time, width, current int, close bool) infoFold {
	end := openFooter(width)
	if close {
		end = closedFooter
	}
	span := max(1, openFooter(width)-closedFooter)
	distance := max(end-current, current-end)
	return infoFold{now, current, end, foldDuration * time.Duration(distance) / time.Duration(span)}
}

func (f infoFold) active() bool { return !f.start.IsZero() }

func (f infoFold) heightAt(now time.Time) (int, bool) {
	elapsed := now.Sub(f.start)
	if elapsed >= f.duration || f.duration <= 0 {
		return f.to, true
	}
	t := max(0.0, float64(elapsed)/float64(f.duration))
	// Smoothstep starts and stops gently without overshoot.
	offset := int(math.Round(float64(f.to-f.from) * t * t * (3 - 2*t)))
	h := f.from + offset
	return h, h == f.to
}

// If every result fits at both heights, only the empty area changes.
func foldNeedsPage(total, before, after int) bool {
	return before != after && total > min(before, after)
}
