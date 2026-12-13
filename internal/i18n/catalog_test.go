package i18n

import (
	"strings"
	"testing"
	"unicode/utf8"

	"exeggscape/internal/model"
)

func TestCatalogsAreComplete(t *testing.T) {
	baseline := catalogs[model.English]
	languages := []model.Language{model.English, model.German, model.Japanese, model.Spanish, model.French, model.Italian}
	if len(catalogs) != len(languages) {
		t.Fatalf("got %d catalogs, want six", len(catalogs))
	}
	for _, language := range languages {
		t.Run(string(language), func(t *testing.T) {
			catalog, exists := catalogs[language]
			if !exists {
				t.Fatal("missing catalog")
			}
			if len(catalog) != len(baseline) {
				t.Errorf("got %d keys, English has %d", len(catalog), len(baseline))
			}
			for key := range baseline {
				value, found := catalog[key]
				if !found || strings.TrimSpace(value) == "" {
					t.Errorf("missing or empty translation: %s", key)
				}
				if !utf8.ValidString(value) {
					t.Errorf("invalid UTF-8: %s", key)
				}
				if strings.Contains(value, "%") {
					t.Errorf("numeric formatting must remain outside catalogs: %s", key)
				}
			}
			for key := range catalog {
				if _, found := baseline[key]; !found {
					t.Errorf("key exists only in this catalog: %s", key)
				}
			}
		})
	}
}

func TestDistinctSelectorsAndTimingInstructions(t *testing.T) {
	for language := range catalogs {
		if Text(language, "app_language") == Text(language, "game_language") {
			t.Errorf("%s conflates interface and game language", language)
		}
		for _, key := range []string{"timer_setup", "sequence_bait_rock", "minimum_hint", "start_fish"} {
			if len([]rune(Text(language, key))) < 25 {
				t.Errorf("%s/%s is missing its substantive instruction", language, key)
			}
		}
		setup := strings.NewReplacer("（", "(", "）", ")", " ", "").Replace(Text(language, "timer_setup"))
		for _, label := range []string{"EonTimerRC6", "EonTimerRC8", "Custom", "(ms)", "(Advances)"} {
			if !strings.Contains(setup, label) {
				t.Errorf("%s does not identify EonTimer control %q", language, label)
			}
		}
		first, second, found := strings.Cut(Text(language, "timer_setup"), "Target Advance")
		if !found || !strings.Contains(first, "Seed ms") || strings.Contains(second, "Seed ms") {
			t.Errorf("%s: Seed ms must precede Target Advance in step one", language)
		}
		for _, label := range []string{"Unit", "ms", "Advances"} {
			if !strings.Contains(Text(language, "timer_unit"), label) {
				t.Errorf("%s does not identify EonTimer unit option %q", language, label)
			}
		}
		for _, label := range []string{"Unit", "ms", "Advances", "Target"} {
			if !strings.Contains(Text(language, "timer_fields"), label) {
				t.Errorf("%s: missing setup field %s", language, label)
			}
		}
	}
}

func TestUnsupportedLanguageAndKey(t *testing.T) {
	if got := Text(model.Language("xx"), "find"); got != Text(model.English, "find") {
		t.Fatalf("unsupported language fallback = %q", got)
	}
	if got := Text(model.Italian, "deliberately_unknown_key"); got != "deliberately_unknown_key" {
		t.Fatalf("unknown key should be visible, got %q", got)
	}
}

func TestLocalizedInstructionsIdentifyTheFinalBeepOfEachPhase(t *testing.T) {
	for _, c := range []struct {
		lang                model.Language
		first, second, last string
	}{
		{model.English, "phase 1", "phase 2", "final beep"},
		{model.German, "Phase 1", "Phase 2", "letzten Signal"},
		{model.Spanish, "fase 1", "fase 2", "última señal"},
		{model.French, "phase 1", "phase 2", "dernier bip"},
		{model.Italian, "fase 1", "fase 2", "ultimo segnale"},
		{model.Japanese, "第1フェーズ", "第2フェーズ", "最後の合図"},
	} {
		for key, phase := range map[string]string{"action_text": c.first, "action_bait": c.second} {
			instruction := Text(c.lang, key)
			if !strings.Contains(instruction, phase) || !strings.Contains(instruction, c.last) {
				t.Errorf("%s/%s does not identify the input cue within its phase: %s", c.lang, key, instruction)
			}
		}
		for _, key := range []string{"lead_higher", "lead_lower"} {
			if !strings.Contains(Text(c.lang, "info_lead"), Text(c.lang, key)) {
				t.Errorf("%s/%s: lead explanation does not match its button", c.lang, key)
			}
		}
	}
}

func TestCatchModeTermsAndAddedPhaseCountsMatchTheGuide(t *testing.T) {
	for _, c := range []struct {
		lang                    model.Language
		once, three, bait, rock string
	}{
		{model.English, "once", "three times", "bait", "rock"},
		{model.German, "einmal", "dreimal", "köder", "stein"},
		{model.Spanish, "una vez", "tres veces", "cebo", "roca"},
		{model.French, "une fois", "trois fois", "appât", "caillou"},
		{model.Italian, "una volta", "tre volte", "esca", "sasso"},
		{model.Japanese, "1回", "3回", "エサだま", "いしころ"},
	} {
		for key, words := range map[string][]string{
			"timer_add_ball": {c.once}, "timer_add_bait_rock": {c.three, c.bait},
			"bait_rock": {c.bait, c.rock}, "sequence_bait_rock": {c.bait, c.rock},
			"info_bait": {c.bait, c.rock},
		} {
			for _, word := range words {
				if !strings.Contains(strings.ToLower(Text(c.lang, key)), word) {
					t.Errorf("%s/%s: missing %s", c.lang, key, word)
				}
			}
		}
	}
}

func TestGuideAndInputErrorsUseTheActualLabels(t *testing.T) {
	for language, catalog := range catalogs {
		for key, tokens := range map[string][]string{"guide_setup": {"{mode}", "{lead}", "{find}"}, "pid_mismatch": {"{pid}"}} {
			for _, token := range tokens {
				if strings.Count(catalog[key], token) != 1 {
					t.Errorf("%s/%s must use %s once", language, key, token)
				}
			}
		}
		for _, key := range []string{"no_routes", "search_partial", "copy_failed", "search_failed"} {
			if catalog[key] == "" {
				t.Errorf("%s: missing player message %s", language, key)
			}
		}
	}
}
