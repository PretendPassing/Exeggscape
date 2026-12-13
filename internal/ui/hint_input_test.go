package ui

import "time"

import "testing"

func TestTabKeepsEachEditHintUntilPointerMoves(t *testing.T) {
	s := defaults()
	var input hintInput
	at := point{105, 60}
	for _, tc := range []struct {
		id  int
		key string
	}{{idSeed, "info_seed"}, {idPID, "info_pid"}, {idMinimum, "minimum_hint"}, {idCount, "info_count"}} {
		input.keyboard(at)
		if controlHint(tc.id, s) != tc.key || input.pointer(at) || input.pointer(at) {
			t.Fatalf("field %d lost its keyboard hint beneath a stationary pointer", tc.id)
		}
	}
	at.X++
	if !input.pointer(at) || !input.pointer(at) {
		t.Fatal("moving the pointer must restore hover help")
	}
	input.keyboard(at)
	input.fromKeyboard = false // an actual click at the same coordinates
	if !input.pointer(at) {
		t.Fatal("a click must take precedence over the keyboard hint")
	}
}

func TestHoverSkipsGapsAndKeepsNewestField(t *testing.T) {
	var q hoverQueue
	at := time.Unix(12, 0)
	if !q.offer(at, "info_seed", "info_idle") {
		t.Fatal("first field ignored")
	}
	if k, _ := q.take(at); k != "info_seed" {
		t.Fatal("first field delayed")
	}
	q.offer(at, "info_idle", "info_seed")
	if k, wait := q.take(at.Add(time.Millisecond)); k != "" || wait <= 0 {
		t.Fatal("idle flashed in a gutter")
	}
	if !q.offer(at.Add(2*time.Millisecond), "info_pid", "info_seed") {
		t.Fatal("missing new field")
	}
	if k, wait := q.take(at.Add(2 * time.Millisecond)); k != "" || wait != 14*time.Millisecond {
		t.Fatal("wrong frame budget")
	}
	q.offer(at.Add(8*time.Millisecond), "info_lead", "info_seed")
	if k, _ := q.take(at.Add(16 * time.Millisecond)); k != "info_lead" {
		t.Fatal("obsolete hover delivered")
	}
	if q.offer(at, "info_lead", "info_lead") {
		t.Fatal("redrawing the same hint")
	}
}

func TestHoverLeavesAndReturns(t *testing.T) {
	var q hoverQueue
	now := time.Unix(34, 0)
	q.offer(now, "info_idle", "info_pid")
	if q.offer(now.Add(50*time.Millisecond), "info_idle", "info_pid") {
		t.Fatal("mouse movement extended grace period")
	}
	q.offer(now.Add(60*time.Millisecond), "info_pid", "info_pid")
	if k, wait := q.take(now.Add(time.Second)); k != "" || wait != 0 {
		t.Fatal("idle displaced the active field")
	}
	q.offer(now, "info_idle", "info_pid")
	if k, _ := q.take(now.Add(idleGrace)); k != "info_idle" {
		t.Fatal("idle never returned")
	}
}
