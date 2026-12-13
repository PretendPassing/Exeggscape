package ui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"exeggscape/internal/i18n"
	"exeggscape/internal/model"
	"exeggscape/internal/planner"
)

func TestRouteViewMatchesTimerAndClipboard(t *testing.T) {
	for _, lang := range model.Languages() {
		s := Settings{AppLanguage: lang, Mode: model.BaitRock, Method: model.Fishing}
		r := planner.Route{Phases: []int{75414, 873, 4789}, Windows: []planner.Window{{Width: 7}, {Width: 33}, {Width: 8}}, Total: 81076, Weakest: 7}
		cells := routeCells(s, 0, r)
		cols := resultColumns(s, 980)
		if len(cols) != len(cells) || cells[len(cells)-1] != "7" {
			t.Fatalf("%s: incorrect minimum or columns", lang)
		}
		for i := range r.Phases {
			value, ok := phaseClipboard(r, i)
			if !ok || !strings.Contains(cells[i+2], value) || !strings.Contains(cols[i+2].name, phaseName(lang, s.Mode, i)) {
				t.Fatalf("%s: phase %d disagrees with copy", lang, i+1)
			}
		}
		if got := widthCaption(lang, 21, false); !strings.Contains(got, "10 "+i18n.Text(lang, "early")) || !strings.Contains(got, "10 "+i18n.Text(lang, "late")) {
			t.Fatal(got)
		}
		if got := widthCaption(lang, 8, true); !strings.Contains(got, "−4 / +3") {
			t.Fatal(got)
		}
		s.Mode = model.BallOnly
		s.Method = model.SweetScent
		if len(resultColumns(s, 980)) != 5 {
			t.Fatal("unexpected Ball only columns", lang)
		}
		if phaseName(lang, s.Mode, 1) != "" {
			t.Fatal("ball-only has an extra input")
		}
		if controlHint(idMode, s) != "info_ball" {
			t.Fatal("ball-only hover")
		}
		s.Mode = model.BaitRock
		if controlHint(idMode, s) != "info_bait" {
			t.Fatal("bait hover")
		}
	}
}

func TestTargetFieldsShowWhereToFindTheirValues(t *testing.T) {
	for _, lang := range model.Languages() {
		s := Settings{AppLanguage: lang}
		for _, field := range []struct {
			label, input int
			key, column  string
		}{
			{idSeedLabel, idSeed, "info_seed", "Seed"},
			{idPIDLabel, idPID, "info_pid", "PID"},
		} {
			if controlHint(field.label, s) != field.key || controlHint(field.input, s) != field.key {
				t.Fatalf("%s: label and input must both show %s", lang, field.key)
			}
			tenLines, pokeFinder, ok := strings.Cut(i18n.Text(lang, field.key), "\r\n")
			if !ok || !strings.Contains(tenLines, "Ten Lines") || !strings.Contains(tenLines, "Searcher") ||
				!strings.Contains(pokeFinder, "PokéFinder") || !strings.Contains(pokeFinder, "Searcher") || !strings.Contains(pokeFinder, field.column) {
				t.Errorf("%s/%s: missing source or result column", lang, field.key)
			}
			if field.input == idSeed && (!strings.Contains(tenLines, "Initial Seed") || !strings.Contains(tenLines, "Target Seed")) {
				t.Errorf("%s: missing Ten Lines location after selecting a target", lang)
			}
		}
	}
}

func TestQuickGuideAndPhaseHintsUseTheControlsPlayersSee(t *testing.T) {
	for _, lang := range model.Languages() {
		tl := func(key string) string { return i18n.Text(lang, key) }
		for _, mode := range []model.Mode{model.BallOnly, model.BaitRock} {
			for _, method := range []model.Method{model.SweetScent, model.Fishing} {
				s := Settings{AppLanguage: lang, Mode: mode, Method: method}
				guide := quickGuide(s)
				unit := tl("timer_unit")
				timer := infoViewText(lang, controlHint(idSelectedTitle, s))
				add := tl(timerSetupKey(mode))
				wantTimer := "1. " + tl("timer_setup") + "\r\n2. " + add + "\r\n3. " + tl("timer_fields")
				if !strings.Contains(timer, "EonTimer RC6") || !strings.Contains(timer, "EonTimer RC8") || timer != wantTimer || strings.Count(guide, tl("timer_setup")) != 1 || strings.Count(guide, tl("timer_fields")) != 1 || !strings.Contains(add, "+") ||
					timerHint(controlHint(idResults, s)) || strings.Contains(infoViewText(lang, controlHint(idSeed, s)), unit) {
					t.Fatalf("%s/%s: inconsistent encounter setup, catch phase count or fields", lang, mode)
				}
				if strings.Index(guide, tl("info_lead")) < 0 || strings.Index(guide, tl("info_lead")) >= strings.Index(guide, tl("find")) {
					t.Fatalf("%s/%s: lead is required before the search", lang, mode)
				}
				if !strings.Contains(guide, tl("mode")) || !strings.Contains(guide, catchModeName(lang, mode)) || !strings.Contains(guide, tl("find")) || !strings.Contains(guide, tl(anchorKey(method))) || strings.ContainsAny(guide, "{}") {
					t.Fatalf("%s/%s/%s: wrong setup in guide: %s", lang, mode, method, guide)
				}
				actions := []string{"sequence_ball_only"}
				if mode == model.BaitRock {
					actions = []string{"action_text", "action_bait", "sequence_bait_rock"}
				}
				pos := -1
				cols := resultColumns(s, 980)
				for i, want := range actions {
					next := strings.Index(guide, tl(want))
					if next <= pos || illustratedPhase(controlHint(idCopy1+i, s)) != phaseKeys(mode)[i] || cols[2+i].hint != want {
						t.Fatalf("%s/%s: phase %d has the wrong action or order", lang, mode, i+1)
					}
					setup := tl("timer_phase_one")
					if mode == model.BaitRock {
						setup = tl("timer_phase_three")
					}
					for _, key := range []string{controlHint(idCopy1+i, s), cols[2+i].hint} {
						hint := infoViewText(lang, key)
						if hint != setup+"\r\n"+tl(want) || !strings.Contains(setup, "EonTimer") || !strings.Contains(setup, "+") || !strings.Contains(setup, "Advances") || !strings.Contains(setup, "Target") {
							t.Fatalf("%s/%s: %s must show the timer setup before its action: %s", lang, mode, key, hint)
						}
					}
					pos = next
				}
				if mode == model.BallOnly && controlHint(idCopy2, s) != "info_idle" {
					t.Fatal("unexpected bait phase on a single-ball route", lang)
				}
				for _, internal := range []string{"−44", "−38", "−7", "offset", "correction", "parity", "PID rolls", "{mode}", "{find}"} {
					if strings.Contains(guide, internal) {
						t.Fatalf("%s guide includes %q", lang, internal)
					}
				}
				if lang == model.English && strings.Contains(strings.ToLower(guide), "method") {
					t.Fatal("ambiguous method wording in English Quick guide")
				}
			}
		}
	}
}

func TestQuickGuideCoversBothModesAndExplainsItsButton(t *testing.T) {
	for _, lang := range model.Languages() {
		tr := func(k string) string { return i18n.Text(lang, k) }
		ball := strings.Join([]string{tr("ball_only"), tr("sequence_ball_only")}, "\r\n")
		bait := strings.Join([]string{tr("bait_rock"), tr("why_bait_rock"),
			"1. " + tr("action_text"), "2. " + tr("action_bait"), "3. " + tr("sequence_bait_rock")}, "\r\n")
		for _, method := range []model.Method{model.SweetScent, model.Fishing} {
			for _, mode := range []model.Mode{model.BallOnly, model.BaitRock} {
				s := Settings{AppLanguage: lang, Method: method, Mode: mode}
				sections := strings.Split(quickGuide(s), "\r\n\r\n")
				if len(sections) != 4 || sections[2] != ball || sections[3] != bait {
					t.Fatalf("%s/%s/%s: both guides must be visible and the rock must follow bait", lang, method, mode)
				}
				setup := strings.Join([]string{"EonTimer", tr("timer_setup"), tr("ball_only") + " · " + tr("timer_add_ball"), tr("bait_rock") + " · " + tr("timer_add_bait_rock"), tr("timer_fields"), tr(anchorKey(method))}, "\r\n")
				if sections[1] != setup {
					t.Fatalf("%s: mode additions must precede field setup and the first input: %s", lang, sections[1])
				}
				key := controlHint(idHelp, s)
				example := arrangeHintExample(box{20, 780, 1184, 134}, key)
				if key != "info_guide" || infoViewText(lang, key) != tr("info_guide") ||
					example.timerTabs.W != 0 || example.timerPanel.W != 0 || example.game.W != 0 || example.row.W != 0 {
					t.Fatalf("%s/%s: the Quick guide button must show only its own description", lang, mode)
				}
				if !strings.Contains(infoViewText(lang, modeHint(model.BaitRock)), tr("why_bait_rock")) {
					t.Fatalf("%s: missing route comparison in the catch mode hint", lang)
				}
			}
		}
	}
}

func TestCollapsingInfoViewGivesTheSpaceToTheResults(t *testing.T) {
	for _, size := range [][2]int{{1040, 940}, {1224, 940}, {1920, 1080}, {1366, 720}, {600, 435}} {
		_, w, h := fitViewport(size[0], size[1], 1)
		open := computeLayout(w, h, false)
		closed := computeLayout(w, h, true)
		gain := open.Info.H - closed.Info.H
		if _, visible := closed.Controls[idInfo]; visible || gain <= 0 ||
			closed.Controls[idResults].H-open.Controls[idResults].H != gain ||
			closed.Controls[idResults].Y != open.Controls[idResults].Y ||
			closed.Selected.H != open.Selected.H || closed.Target != open.Target ||
			closed.Controls[idHelp] != open.Controls[idHelp] || closed.Controls[idCredits] != open.Controls[idCredits] {
			t.Fatalf("%v: the collapsed footer must release room to the existing table", size)
		}
		title := closed.Controls[idInfoTitle]
		if title.W <= 0 || title.H < 24 || title.X+title.W >= closed.Controls[idCredits].X ||
			!closed.Info.contains(title.X, title.Y) || !closed.Info.contains(title.X+title.W-1, title.Y+title.H-1) {
			t.Fatalf("%v: disclosure cannot be reached in the collapsed footer: %+v", size, title)
		}
		for _, key := range []string{"info_seed", "timer_add_bait_rock", "copy_text_a", "info_guide"} {
			if example := arrangeHintExample(closed.Controls[idInfo], key); example != (hintExample{}) {
				t.Fatalf("%v: collapsed view still has a visible %s hint", size, key)
			}
		}
	}
}

func TestRockInstructionNamesThePhaseBetweenBaitAndBall(t *testing.T) {
	for _, tc := range []struct {
		lang                 model.Language
		bait, phase2, phase3 string
	}{
		{model.English, "After Bait A", "phase 2", "phase 3"},
		{model.German, "Nach Köder A", "Phase 2", "Phase 3"},
		{model.Japanese, "エサだまを投げると", "第2フェーズ", "第3フェーズ"},
		{model.Spanish, "Tras pulsar A para lanzar el cebo", "fase 2", "fase 3"},
		{model.French, "Après avoir appuyé sur A pour lancer l’appât", "phase 2", "phase 3"},
		{model.Italian, "Dopo aver premuto A per lanciare l’esca", "fase 2", "fase 3"},
	} {
		s := Settings{AppLanguage: tc.lang, Mode: model.BaitRock, Method: model.SweetScent}
		key := sequenceKey(s.Mode)
		note := i18n.Text(tc.lang, key)
		first := strings.FieldsFunc(note, func(r rune) bool { return r == '.' || r == '。' })[0]
		if !strings.HasPrefix(first, tc.bait) || !strings.Contains(first, tc.phase2) || strings.Index(first, tc.phase3) <= strings.Index(first, tc.phase2) {
			t.Fatalf("%s: expected the opening to anchor phase 3 to Bait A at the end of phase 2: %s", tc.lang, first)
		}
		if infoViewText(tc.lang, controlHint(idInstruction, s)) != note || illustratedPhase(controlHint(idInstruction, s)) != "rock" || resultColumns(s, 1100)[4].hint != key || !strings.Contains(quickGuide(s), note) {
			t.Fatalf("%s: inconsistent rock instruction across route, hover, and Quick guide", tc.lang)
		}
		s.Mode = model.BallOnly
		if controlHint(idInstruction, s) == key || !strings.Contains(quickGuide(s), note) {
			t.Fatalf("%s: the rock belongs in the guide but not on a Ball only route", tc.lang)
		}
	}
}

func TestSearchErrorsGivePlayersAnAction(t *testing.T) {
	_, mismatch := model.VerifyEncounter(context.Background(), 0x72703E41, 0)
	if mismatch == nil {
		t.Fatal("bad input should fail")
	}
	for _, lang := range model.Languages() {
		reason := searchFailureMessage(lang, mismatch)
		if !strings.Contains(reason, "49FECEC8") || strings.Contains(reason, "{pid}") {
			t.Fatal(lang, reason)
		}
		internal := errors.New("raw RNG implementation details")
		if got := searchFailureMessage(lang, internal); got != i18n.Text(lang, "search_failed") || strings.Contains(got, internal.Error()) {
			t.Fatal(lang, got)
		}
	}
}

func TestLeadSettingsMigrationAndRequest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, old := range []string{`{}`, `{"lead":"invalid"}`, `{"lead":null}`, `{"lead":"higher"}`, `{"selected_lead":"invalid"}`} {
		if err := os.WriteFile(path, []byte(old), 0600); err != nil {
			t.Fatal(err)
		}
		s := readSettings(path)
		if req, err := s.requestForTarget(1, 2, 6, 5); s.Lead != "" || err == nil || req.Lead != "" {
			t.Fatalf("%s must prompt for a lead before searching", old)
		}
	}
	s := defaults()
	s.Lead = model.LeadSameOrLower
	if err := writeSettings(path, s); err != nil {
		t.Fatal(err)
	}
	if req, err := readSettings(path).requestForTarget(1, 2, 6, 5); err != nil || req.Lead != s.Lead {
		t.Fatal("lost lead selection")
	}
}

func TestFooterStaysVisibleAtDifferentScales(t *testing.T) {
	for _, dpi := range []int{96, 120, 144, 192} {
		_, width, height := fitViewport(1280, 688, float64(dpi)/96)
		g := computeLayout(width, height, false)
		for _, id := range []int{idInfoTitle, idInfo, idHelp, idCredits} {
			b := g.Controls[id]
			if !g.Footer.contains(b.X, b.Y) || !g.Footer.contains(b.X+b.W-1, b.Y+b.H-1) {
				t.Fatalf("DPI %d footer control %d outside: %+v", dpi, id, b)
			}
		}
		help, credit := g.Controls[idHelp], g.Controls[idCredits]
		body := g.Controls[idInfo]
		if g.Info.Y+g.Info.H != height-6 || help.X+help.W != width-20 || credit.X+credit.W >= help.X ||
			help.Y+help.H != g.Info.Y+g.Info.H-8 || body.Y+body.H > help.Y || body.Y+body.H > credit.Y ||
			!g.Info.contains(help.X, help.Y) || !g.Info.contains(credit.X, credit.Y) {
			t.Fatalf("DPI %d: Quick guide must be anchored at bottom right, with the credit beside it and help text above", dpi)
		}
		title := g.Controls[idTitle]
		if title.H < 44 || g.Controls[idSubtitle].Y < title.Y+title.H || g.Controls[idSubtitle].Y+g.Controls[idSubtitle].H > g.Header.H {
			t.Fatal("wordmark or subtitle clipped")
		}
	}
}

func TestLeadChoiceFollowsTheTarget(t *testing.T) {
	s := defaults()
	s.Lead = model.LeadHigher
	s.setTarget(79, "90278C84", "")
	s.setTarget(79, "90278C84", "4D70CA42")
	s.setTarget(79, "0x90278c84", "4d70ca42")
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := writeSettings(path, s); err != nil {
		t.Fatal(err)
	}
	s = readSettings(path)
	if req, err := s.requestForTarget(0x90278C84, 0x4D70CA42, 6, 5); err != nil || req.Lead != model.LeadHigher {
		t.Fatal("lost the chosen lead while entering, formatting or reopening the same target")
	}
	for _, next := range []struct {
		dex       int
		seed, pid string
	}{
		{79, "90278C85", s.PID}, {79, s.Seed, "4D70CA43"}, {79, "", s.PID}, {119, s.Seed, s.PID},
	} {
		other := s
		other.setTarget(next.dex, next.seed, next.pid)
		if req, err := other.requestForTarget(1, 2, 6, 5); err == nil || req.Lead != "" {
			t.Fatalf("new target inherited old choice: %+v", next)
		}
	}
}

func TestEnglishLeadLabelsMatchTheTimingPresets(t *testing.T) {
	if i18n.Text(model.English, "lead") != "Lead level (required)" || i18n.Text(model.English, "lead_higher") != "Overleveled lead" || i18n.Text(model.English, "lead_lower") != "Same or underleveled lead" {
		t.Fatal("the equal-level lead must be grouped with the lower-level preset")
	}
}
func TestLanguageAndLeadSelectionUseTheCartridgeProfile(t *testing.T) {
	for _, game := range model.Languages() {
		profile, err := model.ProfileFor(game)
		if err != nil {
			t.Fatal(err)
		}
		for _, lead := range []model.Lead{model.LeadHigher, model.LeadSameOrLower} {
			for _, method := range []model.Method{model.SweetScent, model.Fishing} {
				s := defaults()
				s.AppLanguage = model.Spanish
				s.GameLanguage = game
				s.Lead = lead
				s.Mode = model.BallOnly
				s.Method = method
				s.SpeciesDex = 119
				seed, pid := uint32(0xC6259EC3), uint32(0x6AB5ED80)
				if method == model.SweetScent {
					s.SpeciesDex = 29
					seed, pid = 0x5DB1C7E4, 0x02F8AE1C
				}
				req, err := s.requestForTarget(seed, pid, 6, 3)
				if err != nil {
					t.Fatal(err)
				}
				req.SearchEnd = 12000
				got, err := planner.Search(context.Background(), req, nil)
				if err != nil {
					t.Fatal(err)
				}
				if got.Profile != profile || got.Request.Lead != lead || len(got.Routes) == 0 {
					t.Fatalf("lost game profile, lead, or routes for %s/%s/%s", game, method, lead)
				}
				for _, r := range got.Routes {
					if err := planner.ValidateResultRoute(got, r); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

func TestRC5HorizontalActionsAndHeaderWidths(t *testing.T) {
	for _, pixels := range [][2]int{{1224, 940}, {1024, 650}, {576, 390}, {1366, 720}, {1920, 1000}} {
		for _, dpi := range []float64{1, 1.25, 1.5, 2} {
			_, w, h := fitViewport(pixels[0], pixels[1], dpi)
			g := computeLayout(w, h, false)
			if g.Height != h || g.Controls[idResults].H < 154 {
				t.Fatalf("list or viewport too small at %v: %v", pixels, g.Controls[idResults])
			}
			for i := 0; i < 3; i++ {
				b := g.Controls[idCopy1+i]
				if b.Y != g.Controls[idCopy1].Y || b.Y <= g.Controls[idResults].Y+g.Controls[idResults].H || !g.Selected.contains(b.X, b.Y) || g.Info.contains(b.X, b.Y) {
					t.Fatal("phase buttons left their original row")
				}
			}
		}
	}
	for _, width := range []int{988, 1182, 1480} {
		preferred := []int{38, 125, 210, 210, 210, 145, 180}
		minimum := []int{27, 115, 148, 119, 116, 108, 162}
		fitColumnWidths(preferred, minimum, width)
		sum := 0
		for i, w := range preferred {
			if w < minimum[i] {
				t.Fatal("truncated header", i, w)
			}
			sum += w
		}
		if sum != width {
			t.Fatal("right edge moves outside table", sum, width)
		}
	}
	sample := "13380150 · 62 h 13 min 39.123 s"
	compact := fitRouteTime(sample, 24, func(s string) int { return len([]rune(s)) })
	if !strings.HasPrefix(compact, "13380150") || !strings.Contains(compact, "62h") || len([]rune(compact)) > 24 {
		t.Fatal(compact)
	}
}
