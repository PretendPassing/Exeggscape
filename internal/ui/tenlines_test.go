package ui

import (
	"bytes"
	"image"

	"testing"
)

func TestTenLinesPicturesMatchTheirSourceRegions(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		size image.Rectangle
	}{
		{"Searcher", tenLinesSearcherJPEG, searcherRow},
		{"Target Seed", tenLinesTargetJPEG, initialField},
	} {
		pic, err := readGuideBitmap(tc.data)
		if err != nil || pic.width != tc.size.Dx() || pic.height != tc.size.Dy() || len(pic.pixels) != pic.width*pic.height*4 {
			t.Errorf("%s: invalid embedded screenshot (%d × %d, %v)", tc.name, pic.width, pic.height, err)
		}
	}
}

func TestInfoViewSelectsPicturesWithoutOverlappingTheHint(t *testing.T) {
	rectOf := func(b box) image.Rectangle { return image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H) }
	for _, width := range []int{570, 680, 820, 885, 898, 900, 1010, 1170, 1240, 2048} {
		for _, height := range []int{380, 465, 620, 940} {
			g := computeLayout(width, height, false)
			body := g.Controls[idInfo]
			if !(body.Y >= 0 && body.Y+body.H <= g.Height) || height-g.Footer.H < 40 {
				t.Fatalf("%d × %d: Info View blocks the form", width, height)
			}
			for _, key := range []string{"info_seed", "info_pid", "info_idle", "info_species"} {
				e := arrangeHintExample(body, key)
				if !illustratedHint(key) {
					if e.text != body || e.row.W != 0 || e.target.W != 0 {
						t.Fatal("an unrelated hint shows the target pictures", key)
					}
					continue
				}
				highlight := seedColumn
				if key == "info_pid" {
					highlight = pidColumn
				}
				if !highlight.In(e.crop) || !e.crop.In(searcherRow) || (e.target.W > 0) != (key == "info_seed") {
					t.Fatalf("%s: wrong image or column for %d × %d", key, width, height)
				}
				text, row, target := rectOf(e.text), rectOf(e.row), rectOf(e.target)
				if text.Dx() < 340 || text.Dy() < 90 || row.Dy() < 74 || !text.In(rectOf(body)) || !row.In(rectOf(body)) ||
					!target.In(rectOf(body)) || !rectOf(e.highlight).In(row) || text.Overlaps(row) || text.Overlaps(target) || row.Overlaps(target) {
					t.Fatalf("%s at %d × %d: %+v", key, width, height, e)
				}
			}
		}
	}
}

func TestTimerHintsShowVersionTabsAndOneSharedEditor(t *testing.T) {
	for _, tc := range []struct {
		data []byte
		w, h int
	}{{timerTabsPNG, 2 * timerTabsWidth, 2 * timerTabsHeight}, {timerPhasePNG, timerPanelWidth, timerPanelHeight}} {
		pic, err := readGuideBitmap(tc.data)
		if err != nil || pic.width != tc.w || pic.height != tc.h {
			t.Fatalf("invalid EonTimer screenshot: %d × %d, %v", pic.width, pic.height, err)
		}
	}
	for width := 570; width <= 2048; width++ {
		g := computeLayout(width, 940, false)
		body := g.Controls[idInfo]
		for _, key := range []string{"timer_add_ball", "timer_add_bait_rock", "info_bait", "info_ball",
			"action_text", "action_bait", "sequence_ball_only", "sequence_bait_rock",
			"copy_text_a", "copy_bait_a", "copy_ball_after_bait", "copy_ball_a", "untimed_rock"} {
			e := arrangeHintExample(body, key)
			if e.timerTabs.W <= 0 || e.timerPanel.W <= 0 || (e.game.W > 0) != (illustratedPhase(key) != "") {
				t.Fatalf("%s at %d: missing EonTimer or game example", key, width)
			}
			if width >= 1040 && (e.timerPanel.W < 310 || e.timerPanel.H < 97 || e.timerTabs.W < 300) {
				t.Fatalf("%s at %d: timer controls too small: %+v", key, width, e.timerTabs)
			}
			area := func(b box) image.Rectangle { return image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H) }
			parts := []box{e.text, e.timerTabs, e.timerPanel, e.game,
				e.titleBox(g.Controls[idInfoTitle]), g.Controls[idHelp], g.Controls[idCredits]}
			for i, part := range parts {
				if part.W == 0 {
					continue
				}
				if !area(part).In(area(g.Info)) || part.H <= 0 {
					t.Fatalf("%s at %d: clipped part %d: %+v", key, width, i, part)
				}
				for _, other := range parts[:i] {
					if area(part).Overlaps(area(other)) {
						t.Fatalf("%s at %d: overlap %+v and %+v", key, width, part, other)
					}
				}
			}
		}
		for _, key := range []string{"info_seed", "info_pid", "info_idle", "info_width", "start_fish", "info_lead"} {
			e := arrangeHintExample(body, key)
			if e.timerTabs.W != 0 || e.timerPanel.W != 0 {
				t.Fatalf("unrelated hint %s shows EonTimer", key)
			}
		}
	}
}

func TestHoverOnlyRepaintsChangedArtwork(t *testing.T) {
	b := computeLayout(1224, 940, false).Controls[idInfo]
	ex := func(key string) hintExample { return arrangeHintExample(b, key) }
	change := func(before, after string) box { return hintDamage(ex(before), before, ex(after), after) }
	if r := change("info_idle", "info_lead"); r != (box{}) {
		t.Fatalf("text-only change repaints the parent: %+v", r)
	}
	if r := change("copy_text_a", "copy_bait_a"); r != ex("copy_text_a").game {
		t.Fatalf("the shared editor should remain untouched: %+v", r)
	}
	if r := change("action_bait", "copy_bait_a"); r != (box{}) {
		t.Fatal("same instruction re-rendered")
	}
	for _, key := range []string{"copy_text_a", "info_seed", "info_pid", "info_bait", "info_ball", "untimed_rock"} {
		e := ex(key)
		for _, r := range []box{change(key, "info_idle"), change("info_idle", key)} {
			for _, pic := range []box{e.game, e.timerPanel, e.timerTabs, e.row, e.target} {
				if pic.W > 0 && (!r.contains(pic.X, pic.Y) || !r.contains(pic.X+pic.W-1, pic.Y+pic.H-1)) {
					t.Fatalf("incomplete draw or stale %s illustration: %+v / %+v", key, r, pic)
				}
			}
		}
	}
}

func TestPreloadedGuidesMatchOriginalPixels(t *testing.T) {
	p := guidePictures()
	check := func(data []byte, b guideBitmap) {
		t.Helper()
		src, _, err := image.Decode(bytes.NewReader(data))
		if err != nil || b.width != src.Bounds().Dx() || b.height != src.Bounds().Dy() {
			t.Fatal("undecodable guide", err)
		}
		for y := range b.height {
			for x := range b.width {
				r, g, blue, _ := src.At(x, y).RGBA()
				i := 4 * (y*b.width + x)
				if b.pixels[i] != byte(blue>>8) || b.pixels[i+1] != byte(g>>8) || b.pixels[i+2] != byte(r>>8) {
					t.Fatalf("guide pixel changed at %d,%d", x, y)
				}
			}
		}
	}
	check(tenLinesSearcherJPEG, p.searcher)
	check(tenLinesTargetJPEG, p.target)
	check(timerTabsPNG, p.tabs)
	check(timerPhasePNG, p.editor)
	if len(p.phases) != 4 {
		t.Fatal("missing phases")
	}
	for k, pic := range p.phases {
		data, err := phaseFiles.ReadFile("assets/phases/" + k + ".png")
		if err != nil {
			t.Fatal(err)
		}
		check(data, pic)
	}
}
