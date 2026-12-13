package ui

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"exeggscape/internal/model"
	"exeggscape/internal/planner"
)

func TestLayoutsKeepInputsAndResultsVisible(t *testing.T) {
	for _, size := range [][2]int{{570, 465}, {680, 620}, {900, 620}, {999, 740}, {1000, 740}, {1240, 940}, {2048, 1113}} {
		g := computeLayout(size[0], size[1], false)
		for id, b := range g.Controls {
			if b.W <= 0 || b.H <= 0 || b.X < 0 || b.Y < 0 || b.X+b.W > size[0] || b.Y+b.H > g.Height {
				t.Errorf("%v: control %d outside layout: %+v", size, id, b)
			}
			for other, c := range g.Controls {
				if other > id && b.X < c.X+c.W && c.X < b.X+b.W && b.Y < c.Y+c.H && c.Y < b.Y+b.H {
					t.Errorf("%v: controls %d and %d overlap", size, id, other)
				}
			}
		}
		if g.Controls[idResults].H < 90 {
			t.Errorf("%v: results too short", size)
		}
	}
}

func TestFieldLabelsLeaveSpaceForDescenders(t *testing.T) {
	pairs := [][2]int{
		{idAppLabel, idApp}, {idGameLabel, idGame}, {idSpeciesLabel, idSpecies},
		{idSeedLabel, idSeed}, {idPIDLabel, idPID}, {idLeadLabel, idLead},
		{idModeLabel, idMode}, {idMethodLabel, idMethod},
		{idMinimumLabel, idMinimum}, {idCountLabel, idCount},
	}
	for _, width := range []int{570, 699, 700, 799, 800, 979, 980, 1226, 2048} {
		g := computeLayout(width, 940, false)
		for _, dpi := range []int{96, 120, 144, 192} {
			pixel := func(n int) int { return (n*dpi + 48) / 96 }
			for _, pair := range pairs {
				label, input := g.Controls[pair[0]], g.Controls[pair[1]]
				clearance := pixel(input.Y) - pixel(label.Y) - pixel(label.H)
				if label.H < 24 || clearance < 6*dpi/96 {
					t.Errorf("width %d DPI %d: field %d label height %d, clearance %d", width, dpi, pair[1], label.H, clearance)
				}
			}
		}
	}
}

func TestIndependentLanguageSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile", "settings.json")
	s := defaults()
	s.AppLanguage = model.German
	s.GameLanguage = model.Japanese
	s.Minimum = 9
	s.Seed = "1BBD67B1"
	s.PID = "6ECAE9F8"
	if err := writeSettings(path, s); err != nil {
		t.Fatal(err)
	}
	got := readSettings(path)
	if !reflect.DeepEqual(got, s) {
		t.Fatalf("settings changed: got%+v want%+v", got, s)
	}
	// Saving over an existing file must retain the new choice, not the first run.
	s.GameLanguage = model.Italian
	if err := writeSettings(path, s); err != nil {
		t.Fatal(err)
	}
	if got := readSettings(path); got.GameLanguage != model.Italian || got.AppLanguage != model.German {
		t.Fatalf("languages coupled: %+v", got)
	}
}

func TestCorruptSettingsRecoverAndInvalidFieldsAreBounded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"app_language":"de",`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := readSettings(path); !reflect.DeepEqual(got, defaults()) {
		t.Fatal("partial corrupt settings accepted")
	}
	bad := `{"app_language":"zz","game_language":"ja","species_dex":999,"mode":"invalid","method":"x","minimum":1,"search_end":4294967296,"results":0,"hardware":"unknown"}`
	if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
		t.Fatal(err)
	}
	s := readSettings(path)
	if s.AppLanguage != model.English || s.GameLanguage != model.Japanese || s.SpeciesDex != 113 || s.Minimum != 6 || s.Results != 5 {
		t.Fatalf("invalid settings not bounded: %+v", s)
	}
}

func TestDurationDisplayNeverChangesAdvanceValues(t *testing.T) {
	r := planner.Route{Phases: []int{3661, 590, 14138}, Total: 18389}
	want := []string{"3661", "590", "14138"}
	for index, expected := range want {
		got, ok := phaseClipboard(r, index)
		if !ok || got != expected {
			t.Fatalf("phase%d clipboard=%q, want literalAdvances%q", index, got, expected)
		}
		if strings.ContainsAny(got, "\r\n -") {
			t.Fatalf("extra text or arithmetic in phase clipboard: %q", got)
		}
	}
	if duration(r.Total) != "5 min 7.882 s" {
		t.Fatalf("incorrect display duration: %s", duration(r.Total))
	}
	for index, expected := range want {
		if got, ok := phaseClipboard(r, index); !ok || got != expected {
			t.Fatal("display conversion changed a phase")
		}
	}
	for _, invalid := range []int{-1, 3} {
		if _, ok := phaseClipboard(r, invalid); ok {
			t.Fatal("nonexistent phase can be copied")
		}
	}
	if r.Phases[0] != 3661 || r.Phases[1] != 590 || r.Phases[2] != 14138 {
		t.Fatal("copy subtracted another timing/injection adjustment")
	}
	if got, ok := phaseClipboard(planner.Route{Phases: []int{0}}, 0); !ok || got != "0" {
		t.Fatal("individual clipboard adds extra text")
	}
}

func TestDurationUsesExplicitUnitsAndRollsOverCorrectly(t *testing.T) {
	for _, tc := range []struct {
		advances int
		want     string
	}{
		{-1, "0.000 s"}, {0, "0.000 s"}, {744, "12.457 s"},
		{3583, "59.989 s"}, {3584, "1 min 0.006 s"},
		{215018, "59 min 59.983 s"}, {215019, "1 h 0 min 0.000 s"},
		{233355, "1 h 5 min 6.994 s"}, {430038, "2 h 0 min 0.000 s"},
	} {
		got := duration(tc.advances)
		if got != tc.want {
			t.Errorf("duration(%d)=%q,want%q", tc.advances, got, tc.want)
		}
		if strings.Contains(got, ":") || strings.Contains(got, "≈") {
			t.Errorf("clock/approximation notation remains: %q", got)
		}
	}
}

func TestLegacyHardwareSettingIsIgnoredAndRemovedOnSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	legacy := `{"app_language":"de","game_language":"ja","hardware":"nds-slot2"}`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	s := readSettings(path)
	if s.AppLanguage != model.German || s.GameLanguage != model.Japanese {
		t.Fatal("legacy field changed independent language selections")
	}
	if err := writeSettings(path, s); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"hardware"`) {
		t.Fatalf("obsolete setting persisted: %s", b)
	}
}

func TestSearchHasItsOwnRowAwayFromTheLeadHitAreas(t *testing.T) {
	for width := 570; width <= 2048; width++ {
		g := computeLayout(width, 800, false)
		mode, method, search := g.Controls[idMode], g.Controls[idMethod], g.Controls[idSearch]
		if method.X != mode.X+mode.W+16 || search.X+search.W != width-20 || search.Y-method.Y-method.H < 24 {
			t.Fatalf("width %d: search is not in its own action row", width)
		}
		for _, id := range []int{idLead, idLeadLower} {
			lead := g.Controls[id]
			if search.X-lead.X-lead.W < 32 || search.Y-lead.Y-lead.H < 24 {
				t.Fatalf("width %d: search %+v too close to lead %+v", width, search, lead)
			}
		}
	}
}

func TestLegacyRecommendationToggleMigratesEffectiveMinimumAndIsDropped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, tc := range []struct {
		name, input string
		want        int
	}{
		{"enabled", `{"app_language":"de","game_language":"ja","minimum":9,"recommend":true}`, 6},
		{"disabled9", `{"app_language":"de","game_language":"ja","minimum":9,"recommend":false}`, 9},
		{"disabled7", `{"app_language":"de","game_language":"ja","minimum":7,"recommend":false}`, 7},
		{"current8", `{"app_language":"de","game_language":"ja","minimum":8}`, 8},
		{"default6", `{"app_language":"de","game_language":"ja"}`, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.input), 0600); err != nil {
				t.Fatal(err)
			}
			s := readSettings(path)
			if s.Minimum != tc.want || s.AppLanguage != model.German || s.GameLanguage != model.Japanese {
				t.Fatalf("migration changed effective minimum or languages: %+v", s)
			}
			if err := writeSettings(path, s); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), `"recommend"`) {
				t.Fatalf("obsolete toggle persisted: %s", b)
			}
		})
	}
}

func TestLeadAndLimitsAreInTheTargetForm(t *testing.T) {
	for _, width := range []int{570, 760, 999, 1000, 1240, 2048} {
		g := computeLayout(width, 740, false)
		higher, lower := g.Controls[idLead], g.Controls[idLeadLower]
		if lower.X != higher.X+higher.W+6 || higher.W != lower.W || higher.H != lower.H || higher.Y != lower.Y {
			t.Fatalf("width %d: unequal choices: %+v %+v", width, higher, lower)
		}
		for _, id := range []int{idLeadLabel, idLead, idLeadLower} {
			b, ok := g.Controls[id]
			if !ok || !g.Target.contains(b.X, b.Y) || !g.Target.contains(b.X+b.W-1, b.Y+b.H-1) {
				t.Fatalf("width %d: lead field %d missing from target setup: %+v", width, id, b)
			}
		}
		for _, id := range []int{idMinimum, idCount} {
			b, ok := g.Controls[id]
			if !ok || !g.Target.contains(b.X, b.Y) || !g.Target.contains(b.X+b.W-1, b.Y+b.H-1) {
				t.Fatalf("width %d: field %d missing from search form: %+v", width, id, b)
			}
		}
		m, c := g.Controls[idMinimum], g.Controls[idCount]
		if m.W != c.W || m.Y != c.Y || m.X+m.W+16 != c.X {
			t.Fatalf("width %d: misplaced search limits: %+v %+v", width, m, c)
		}
		if _, exists := g.Controls[221]; exists {
			t.Fatal("obsolete Advanced toggle appears")
		}
	}
}

func TestRC1SavedLimitsSurviveRemovalOfTheAdvancedToggle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, flag := range []string{"false", "true"} {
		raw := `{"advanced":` + flag + `,"lead":"same-or-lower","minimum":9,"results":7}`
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		s := readSettings(path)
		if s.Minimum != 9 || s.Results != 7 || s.Lead != model.LeadSameOrLower {
			t.Fatal(s)
		}
		if err := writeSettings(path, s); err != nil {
			t.Fatal(err)
		}
		out, err := os.ReadFile(path)
		if err != nil || strings.Contains(string(out), `"advanced"`) {
			t.Fatal(string(out), err)
		}
	}
}

func TestGUIAlwaysSearchesFiftyMillionAndDropsLegacyLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	legacy := `{"app_language":"de","game_language":"ja","search_end":1000,"minimum":9,"results":7}`
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	s := readSettings(path)
	s.Lead = model.LeadHigher
	req, err := s.requestForTarget(0x1BBD67B1, 0x6ECAE9F8, s.Minimum, s.Results)
	if err != nil {
		t.Fatal(err)
	}
	if req.SearchEnd != 50_000_000 {
		t.Fatalf("legacy limit leaked into GUI search: %+v", req)
	}
	if req.Minimum != 9 || req.Results != 7 || req.GameLanguage != model.Japanese || s.AppLanguage != model.German {
		t.Fatalf("fixed horizon changed independent selections: %+v", req)
	}
	if err := writeSettings(path, s); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"search_end"`) {
		t.Fatalf("obsolete limit persisted: %s", b)
	}
}

func TestBallOnlyPresentationDoesNotInventAdditionalPhases(t *testing.T) {
	r := planner.Route{Phases: []int{1234}, Windows: []planner.Window{{Width: 12}}, Total: 1234, Weakest: 12}
	if got, ok := phaseClipboard(r, 0); !ok || got != "1234" {
		t.Fatal(got)
	}
	if _, ok := phaseClipboard(r, 1); ok {
		t.Fatal("Ball-only exposes an extra phase")
	}
	if got := routeWidth(r); got != "12" {
		t.Fatal(got)
	}
	if got := phaseName(model.German, model.BallOnly, 0); got == "" || strings.Contains(got, "Köder") {
		t.Fatal(got)
	}
}

func TestCopyButtonRowContainsOnlyIndividualPhases(t *testing.T) {
	for _, size := range [][2]int{{900, 620}, {1240, 940}} {
		g := computeLayout(size[0], size[1], false)
		first, second, third := g.Controls[idCopy1], g.Controls[idCopy2], g.Controls[idCopy3]
		if first.X != 20 || second.X != first.X+first.W+16 || third.X != second.X+second.W+16 || third.X+third.W != size[0]-20 {
			t.Fatal("three individual phase buttons do not fill row")
		}
		arrangePhaseButtons(&g, 1)
		if b := g.Controls[idCopy1]; b.X != 20 || b.W != size[0]-40 {
			t.Fatal("Ball-only button does not fill row")
		}
		if _, ok := g.Controls[idCopy2]; ok {
			t.Fatal("Ball-only second button remains")
		}
		if _, ok := g.Controls[idCopy3]; ok {
			t.Fatal("Ball-only third button remains")
		}
		if _, ok := g.Controls[263]; ok {
			t.Fatal("removed bulk-copy control remains")
		}
	}
}
