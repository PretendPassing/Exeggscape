package ui

import "time"

// Windows may report another mouse move at the same coordinates after the
// Info View changes size. Keep keyboard help until the pointer actually moves.
type hintInput struct {
	fromKeyboard bool
	at           point
}

func (h *hintInput) keyboard(at point) {
	h.fromKeyboard, h.at = true, at
}

func (h *hintInput) pointer(at point) bool {
	if h.fromKeyboard && h.at == at {
		return false
	}
	h.fromKeyboard = false
	return true
}

// Hover changes share a frame budget. Only a move into empty space gets
// a grace period, so crossing a gutter cannot flash the idle instructions.
const (
	hoverFrame = 16 * time.Millisecond
	idleGrace  = 95 * time.Millisecond
)

type hoverQueue struct {
	pending   string
	due, last time.Time
}

func (q *hoverQueue) offer(now time.Time, key, shown string) bool {
	if key == shown {
		key = ""
	}
	if q.pending == key {
		return false
	}
	q.pending = key
	if key == "" {
		q.due = time.Time{}
		return true
	}
	q.due = q.last.Add(hoverFrame)
	if key == "info_idle" {
		q.due = now.Add(idleGrace)
	}
	return true
}

func (q *hoverQueue) take(now time.Time) (string, time.Duration) {
	if q.pending == "" {
		return "", 0
	}
	if wait := q.due.Sub(now); wait > 0 {
		return "", wait
	}
	key := q.pending
	q.pending = ""
	q.last = now
	return key, 0
}
