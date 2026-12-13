package ui

import (
	"testing"
	"time"
)

func TestFoldFramesStayAligned(t *testing.T) {
	now := time.Unix(100, 0)
	for _, view := range [][2]int{{600, 435}, {1040, 940}, {1224, 940}, {1366, 720}, {1920, 1080}, {2560, 1440}} {
		for _, scale := range []float64{1, 1.25, 1.5, 2} {
			_, w, h := fitViewport(view[0], view[1], scale)
			for _, closing := range []bool{true, false} {
				before, after := computeLayout(w, h, !closing), computeLayout(w, h, closing)
				fold := newInfoFold(now, w, before.Footer.H, closing)
				last := before.Footer.H
				for elapsed := time.Duration(0); elapsed <= foldDuration+15*time.Millisecond; elapsed += 5 * time.Millisecond {
					height, done := fold.heightAt(now.Add(elapsed))
					if (closing && height > last) || (!closing && height < last) || height < closedFooter || height > openFooter(w) {
						t.Fatal("non-monotone animated layout", view, elapsed, height)
					}
					g := layoutAtFooter(w, h, height)
					if g.Target != before.Target || g.Controls[idHelp] != before.Controls[idHelp] || g.Controls[idCredits] != before.Controls[idCredits] ||
						g.Results.H+g.Footer.H != before.Results.H+before.Footer.H || g.Results.Y+g.Results.H+8 != g.Selected.Y ||
						g.Selected.Y+g.Selected.H+8 != g.Info.Y || g.Height != h {
						t.Fatal("unrelated control moved or overlap", view, elapsed)
					}
					for _, count := range []int{3, 1} {
						arrangePhaseButtons(&g, count)
						for i := 0; i < count; i++ {
							b := g.Controls[idCopy1+i]
							if b.Y != g.Controls[idCopy1].Y || !g.Selected.contains(b.X, b.Y) || !g.Selected.contains(b.X+b.W-1, b.Y+b.H-1) {
								t.Fatal("phase controls misaligned", view, elapsed)
							}
						}
					}
					if (done && height != after.Footer.H) || (elapsed >= foldDuration && !done) {
						t.Fatal("incorrect final frame")
					}
					last = height
				}
			}
		}
	}
}

func TestFoldReversalAndDelayedFrame(t *testing.T) {
	now := time.Unix(200, 0)
	width := 1224
	open := openFooter(width)
	f := newInfoFold(now, width, open, true)
	mid, done := f.heightAt(now.Add(foldDuration / 2))
	if done || mid <= closedFooter || mid >= open {
		t.Fatal("missing intermediate frame")
	}
	back := newInfoFold(now, width, mid, false)
	if h, _ := back.heightAt(now); h != mid {
		t.Fatal("reversal jumped")
	}
	if h, done := back.heightAt(now.Add(time.Second)); !done || h != open {
		t.Fatal("delayed tick must finish")
	}
	if h, done := newInfoFold(now, width, open, false).heightAt(now); !done || h != open {
		t.Fatal("zero travel")
	}
}

func TestCompactInfoReferenceSizes(t *testing.T) {
	for width := 1040; width <= 2100; width += 5 {
		g := computeLayout(width, 940, false)
		if g.Info.H > 176 || g.Controls[idResults].H < 243 {
			t.Fatal("compact panel did not release list space", width)
		}
		for _, key := range []string{"copy_text_a", "copy_bait_a", "copy_ball_after_bait", "copy_ball_a", "untimed_rock"} {
			e := arrangeHintExample(g.Controls[idInfo], key)
			if e.game.W != 240 || e.game.H != 160 || e.timerPanel.W != 332 || e.timerPanel.H != 104 || e.timerTabs.W != 340 || e.timerTabs.H != 26 || e.text.H < 140 || e.text.W < 360 {
				t.Fatal("picture or directions too small", width, key, e)
			}
		}
	}
}

func TestDisclosureBodyIsClippedContinuously(t *testing.T) {
	for _, width := range []int{1040, 1100, 1224, 1366, 1920, 2560, 3840} {
		previous := box{}
		for height := closedFooter; height <= openFooter(width); height++ {
			g := layoutAtFooter(width, 940, height)
			b, visible := g.Controls[idInfo]
			if visible != (height > closedFooter) {
				t.Fatalf("blank intermediate frame at %d x %d", width, height)
			}
			if !visible {
				continue
			}
			head := g.Controls[idInfoTitle]
			if b.H <= 0 || b.H < previous.H || b.H > previous.H+1 || b.Y < head.Y+head.H || b.Y+b.H > g.Info.Y+g.Info.H {
				t.Fatalf("discontinuous clipping: %d / %d / %+v -> %+v", width, height, previous, b)
			}
			if previous.H > 0 && (b.Y > previous.Y || previous.Y-b.Y > 3) {
				t.Fatalf("text position jumped: %d / %d / %+v -> %+v", width, height, previous, b)
			}
			for _, id := range []int{idHelp, idCredits} {
				fixed := g.Controls[id]
				if b.X+b.W > fixed.X && b.Y+b.H > fixed.Y {
					t.Fatalf("animation covered footer action %d", id)
				}
			}
			previous = b
		}
	}
}

func TestWindowMoveDoesNotResetFold(t *testing.T) {
	start := viewportSize{1224, 940, 1}
	if start.needsLayout(start, false) || (viewportSize{0, 0, 1}).needsLayout(start, true) {
		t.Fatal("same-sized and minimized windows should skip layout")
	}
	if !start.needsLayout(start, true) {
		t.Fatal("an explicit layout request must still take effect")
	}
	for _, next := range []viewportSize{{1225, 940, 1}, {1224, 941, 1}, {1224, 940, 1.25}} {
		if !next.needsLayout(start, false) || next.needsLayout(next, false) {
			t.Fatalf("expected one layout on transition to %+v", next)
		}
	}
}

func TestFoldRefreshesOnlyWhenPaginationChanges(t *testing.T) {
	for _, total := range []int{1, 6, 10, 11, 15, 20, 63, 100} {
		for before := 1; before <= 24; before++ {
			for after := 1; after <= 24; after++ {
				refresh := foldNeedsPage(total, before, after)
				if refresh && (before == after || (total <= before && total <= after)) {
					t.Fatalf("unnecessary refresh of %d routes for %d to %d", total, before, after)
				}
				for selected := 0; selected < total; selected++ {
					b, e := routePage(total, before, selected)
					x, y := routePage(total, after, selected)
					if !refresh && (b != x || e != y) {
						t.Fatalf("stale page for row %d of %d, capacity %d to %d", selected, total, before, after)
					}
					if x > selected || selected >= y {
						t.Fatalf("selected row %d disappeared from page [%d,%d)", selected, x, y)
					}
				}
			}
		}
	}
}
