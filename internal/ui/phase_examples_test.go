package ui

import (
	"image"
	"testing"

	"exeggscape/internal/model"
)

func TestPhasePicturesMatchTheGameAction(t *testing.T) {
	pictures := loadPhasePictures()
	for _, language := range model.Languages() {
		for _, mode := range []model.Mode{model.BaitRock, model.BallOnly} {
			s := Settings{AppLanguage: model.English, GameLanguage: language, Mode: mode}
			cols := resultColumns(s, 1184)
			for i, phase := range phaseKeys(mode) {
				for _, key := range []string{controlHint(idCopy1+i, s), cols[i+2].hint} {
					if illustratedPhase(key) != phase {
						t.Fatalf("%s/%s: %s should show %s", language, mode, key, phase)
					}
					ref := referenceForPhase(phase)
					pic, ok := pictures[ref.file]
					if !ok || len(pic.pixels) != pic.width*pic.height*4 {
						t.Fatalf("%s/%s: missing screenshot %s", language, key, ref.file)
					}
					if pic.width != 240 || pic.height != 160 || ref.target.Empty() ||
						!ref.target.In(image.Rect(0, 112, 240, 160)) {
						t.Fatalf("%s must frame its action inside the full game screen: %s %v", phase, ref.file, ref.target)
					}
					switch phase {
					case "text_a":
						if ref.file != "text-en" || !image.Rect(6, 119, 151, 143).In(ref.target) {
							t.Fatal("Text A must outline the English wild message and its continue arrow")
						}
					case "bait_a":
						if ref.file != "bait-en" || !image.Rect(184, 123, 220, 133).In(ref.target) || ref.target.Max.Y > 139 {
							t.Fatal("Bait A must outline the upper-right BAIT entry")
						}
					case "ball_a":
						if ref.file != "ball-en" || !image.Rect(128, 123, 163, 133).In(ref.target) || ref.target.Max.Y > 139 {
							t.Fatal("Ball A must outline the upper-left BALL entry")
						}
					}
				}
			}
		}
	}
	for _, key := range []string{"timer_add_ball", "timer_add_bait_rock", "info_idle", "info_seed", "info_width", "start_fish"} {
		if illustratedPhase(key) != "" {
			t.Fatalf("a game screenshot leaked into %s", key)
		}
	}
}

func TestEnglishMenuRetainsTheOriginalRokuCursor(t *testing.T) {
	pictures := loadPhasePictures()
	pos := map[string]image.Point{"ball_a": {131, 128}, "bait_a": {187, 128}, "rock": {131, 144}}
	for phase, cursor := range pos {
		ref := referenceForPhase(phase)
		pic := pictures[ref.file]
		if pic.width != 240 || pic.height != 160 || !cursor.In(ref.target) {
			t.Fatalf("%s is missing its complete English menu or its command frame", phase)
		}
		for label, at := range pos {
			i := (at.Y*pic.width + at.X) * 4
			dark := pic.pixels[i] < 100 && pic.pixels[i+1] < 100 && pic.pixels[i+2] < 100
			if dark != (label == phase) {
				t.Fatalf("%s: incorrect captured cursor at %s", phase, label)
			}
		}
	}
}

func TestPhasePicturesStayInsideInfoView(t *testing.T) {
	asRect := func(b box) image.Rectangle { return image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H) }
	for _, w := range []int{570, 699, 700, 740, 980, 1040, 1224, 2048} {
		g := computeLayout(w, 940, false)
		body := g.Controls[idInfo]
		for _, key := range []string{"action_text", "copy_bait_a", "copy_ball_after_bait", "copy_ball_a"} {
			e := arrangeHintExample(body, key)
			b, p, text := asRect(g.Info), asRect(e.game), asRect(e.text)
			if p.Size() != image.Pt(240, 160) || text.Empty() || p.Overlaps(text) || !p.In(b) || !text.In(b) || e.timerTabs.W == 0 || e.timerPanel.W == 0 {
				t.Fatalf("width %d, %s: %+v", w, key, e)
			}
			for _, id := range []int{idInfoTitle, idHelp, idCredits} {
				if p.Overlaps(asRect(g.Controls[id])) || text.Overlaps(asRect(g.Controls[id])) {
					t.Fatalf("width %d, %s overlaps footer control %d", w, key, id)
				}
			}
		}
	}
}
