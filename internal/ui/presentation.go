package ui

import (
	"errors"
	"fmt"
	"strings"

	"exeggscape/internal/i18n"
	"exeggscape/internal/model"
	"exeggscape/internal/planner"
)

// duration is an approximate wait-time display only. EonTimer converts the
// unchanged Advances values using its own external configuration.
func duration(advances int) string {
	ms := int64(float64(advances)/59.7275*1000 + 0.5)
	if ms < 0 {
		ms = 0
	}
	h := ms / 3600000
	m := ms / 60000 % 60
	sec := ms / 1000 % 60
	fraction := ms % 1000
	if h > 0 {
		return fmt.Sprintf("%d h %d min %d.%03d s", h, m, sec, fraction)
	}
	if m > 0 {
		return fmt.Sprintf("%d min %d.%03d s", m, sec, fraction)
	}
	return fmt.Sprintf("%d.%03d s", sec, fraction)
}

func phaseKeys(mode model.Mode) []string {
	if mode == model.BallOnly {
		return []string{"ball_a"}
	}
	return []string{"text_a", "bait_a", "ball_a"}
}

func phaseName(lang model.Language, mode model.Mode, index int) string {
	keys := phaseKeys(mode)
	if index < 0 || index >= len(keys) {
		return ""
	}
	return i18n.Text(lang, keys[index])
}

func phaseClipboard(route planner.Route, index int) (string, bool) {
	if index < 0 || index >= len(route.Phases) {
		return "", false
	}
	return fmt.Sprint(route.Phases[index]), true
}

func routeWidth(r planner.Route) string { return fmt.Sprint(r.Weakest) }

func widthCaption(lang model.Language, width int, compact bool) string {
	early, late := width/2, width-1-width/2
	if compact {
		return fmt.Sprintf("%d f  ·  −%d / +%d", width, early, late)
	}
	return fmt.Sprintf("%d f  ·  %d %s / %d %s", width, early, i18n.Text(lang, "early"), late, i18n.Text(lang, "late"))
}

func anchorKey(method model.Method) string {
	if method == model.Fishing {
		return "start_fish"
	}
	return "start_scent"
}

func sequenceKey(mode model.Mode) string {
	if mode == model.BaitRock {
		return "sequence_bait_rock"
	}
	return "sequence_ball_only"
}

func catchModeName(lang model.Language, mode model.Mode) string {
	if mode == model.BaitRock {
		return i18n.Text(lang, "bait_rock")
	}
	return i18n.Text(lang, "ball_only")
}

func phaseHint(mode model.Mode, index int) string {
	keys := phaseKeys(mode)
	if index < 0 || index >= len(keys) {
		return "info_idle"
	}
	switch keys[index] {
	case "text_a":
		return "action_text"
	case "bait_a":
		return "action_bait"
	default:
		return sequenceKey(mode)
	}
}

func timerHint(key string) bool {
	switch key {
	case "timer_add_ball", "timer_add_bait_rock":
		return true
	}
	return false
}

func timerSetupKey(mode model.Mode) string {
	if mode == model.BaitRock {
		return "timer_add_bait_rock"
	}
	return "timer_add_ball"
}

func infoViewText(lang model.Language, key string) string {
	// Set up the added phases before explaining the in-game input.
	if phase := illustratedPhase(key); phase != "" {
		mode := model.BaitRock
		action := "sequence_bait_rock"
		switch phase {
		case "text_a":
			action = "action_text"
		case "bait_a":
			action = "action_bait"
		case "ball_a":
			if key == "copy_ball_a" || key == "sequence_ball_only" {
				mode = model.BallOnly
				action = "sequence_ball_only"
			}
		}
		if phase == "rock" {
			return i18n.Text(lang, action)
		}
		key := "timer_phase_three"
		if mode == model.BallOnly {
			key = "timer_phase_one"
		}
		return i18n.Text(lang, key) + "\r\n" + i18n.Text(lang, action)
	}
	text := i18n.Text(lang, key)
	if key == "info_bait" {
		return i18n.Text(lang, "why_bait_rock") + "\r\n" + text
	}
	if timerHint(key) {
		return "1. " + i18n.Text(lang, "timer_setup") + "\r\n2. " + text + "\r\n3. " + i18n.Text(lang, "timer_fields")
	}

	return text
}

func quickGuide(s Settings) string {
	t := func(key string) string { return i18n.Text(s.AppLanguage, key) }
	setup := strings.NewReplacer("{mode}", t("mode"), "{find}", t("find"), "{lead}", t("info_lead")).Replace(t("guide_setup"))
	timer := strings.Join([]string{
		"EonTimer", t("timer_setup"),
		t("ball_only") + " · " + t("timer_add_ball"),
		t("bait_rock") + " · " + t("timer_add_bait_rock"),
		t("timer_fields"), t(anchorKey(s.Method)),
	}, "\r\n")
	ball := strings.Join([]string{t("ball_only"), t("sequence_ball_only")}, "\r\n")
	baitRock := []string{t("bait_rock"), t("why_bait_rock")}
	for i := range phaseKeys(model.BaitRock) {
		baitRock = append(baitRock, fmt.Sprintf("%d. %s", i+1, t(phaseHint(model.BaitRock, i))))
	}
	return strings.Join([]string{setup, timer, ball, strings.Join(baitRock, "\r\n")}, "\r\n\r\n")
}

func searchFailureMessage(lang model.Language, err error) string {
	var mismatch *model.PIDMismatchError
	if errors.As(err, &mismatch) {
		return strings.ReplaceAll(i18n.Text(lang, "pid_mismatch"), "{pid}", model.Hex(mismatch.Expected))
	}
	return i18n.Text(lang, "search_failed")
}

func modeHint(mode model.Mode) string {
	if mode == model.BaitRock {
		return "info_bait"
	}
	return "info_ball"
}

func controlHint(id int, s Settings) string {
	switch id {
	case idAppLabel, idApp:
		return "info_app"
	case idGameLabel, idGame:
		return "info_game"
	case idSpeciesLabel, idSpecies:
		return "info_species"
	case idSeedLabel, idSeed:
		return "info_seed"
	case idPIDLabel, idPID:
		return "info_pid"
	case idMethodLabel, idMethod:
		return anchorKey(s.Method)
	case idLeadLabel, idLead, idLeadLower:
		return "info_lead"
	case idModeLabel, idMode:
		return modeHint(s.Mode)
	case idMinimumLabel, idMinimum:
		return "minimum_hint"
	case idCountLabel, idCount:
		return "info_count"
	case idInfoTitle:
		return "info_toggle"
	case idHelp:
		return "info_guide"
	case idSearch, idStatus:
		return "info_search"
	case idResultsTitle, idResults:
		return "recommendation_hint"
	case idCopy1:
		if s.Mode == model.BallOnly {
			return "copy_ball_a"
		}
		return "copy_text_a"
	case idCopy2:
		if s.Mode == model.BaitRock {
			return "copy_bait_a"
		}
	case idCopy3:
		if s.Mode == model.BaitRock {
			return "copy_ball_after_bait"
		}
	case idWindow1, idWindow2, idWindow3:
		return "info_width"
	case idInstruction:
		if s.Mode == model.BaitRock {
			return "untimed_rock"
		}
		return sequenceKey(s.Mode)
	case idDetails:
		return anchorKey(s.Method)
	case idPreviousPage, idNextPage, idPageRange:
		return "info_pages"
	case idSelectedTitle:
		return timerSetupKey(s.Mode)
	}
	return "info_idle"
}

type column struct {
	name, hint string
	width      int
}

func resultColumns(s Settings, width int) []column {
	t := func(key string) string { return i18n.Text(s.AppLanguage, key) }
	c := []column{{"#", "info_search", 38}, {t("route"), "recommendation_hint", max(107, width/10)}}
	added, window := max(130, width/8), max(165, width/6)
	keys := phaseKeys(s.Mode)
	remain := max(len(keys)*148, width-22-c[0].width-c[1].width-added-window)
	for i, k := range keys {
		name := t(k)
		if len(keys) > 1 {
			name = fmt.Sprintf("%d. %s", i+1, name)
		}
		c = append(c, column{name, phaseHint(s.Mode, i), remain / len(keys)})
	}
	return append(c, column{t("total"), "info_total", added}, column{t("width"), "info_width", window})
}

func routeCells(s Settings, index int, r planner.Route) []string {
	kind := ""
	if r.Recommended {
		kind = i18n.Text(s.AppLanguage, "recommended")
	}
	c := []string{fmt.Sprint(index + 1), kind}
	for _, p := range r.Phases {
		c = append(c, fmt.Sprintf("%d · %s", p, duration(p)))
	}
	return append(c, duration(r.Total), routeWidth(r))
}

func routePage(total, capacity, selected int) (start, end int) {
	if total <= 0 || capacity <= 0 {
		return 0, 0
	}
	start = max(0, min(selected, total-1)) / capacity * capacity
	return start, min(total, start+capacity)
}

// Preserve the preferred proportions while reserving the space each native
// header actually needs. The last right edge stays within the report client.
func fitColumnWidths(widths, minimum []int, available int) {
	baseline, extra := 0, 0
	for i, w := range widths {
		baseline += minimum[i]
		extra += max(0, w-minimum[i])
	}
	spare := max(0, available-baseline)
	used := 0
	for i, w := range widths {
		switch {
		case i == len(widths)-1:
			widths[i] = available - used
		case baseline > available:
			widths[i] = available * minimum[i] / baseline
		case extra > 0:
			widths[i] = minimum[i] + spare*max(0, w-minimum[i])/extra
		default:
			widths[i] = minimum[i] + spare/len(widths)
		}
		used += widths[i]
	}
}

var compactTimeUnits = strings.NewReplacer(" h ", "h ", " min ", "m ", " s", "s")

func fitRouteTime(value string, room int, measure func(string) int) string {
	if measure(value) <= room {
		return value
	}
	compact := compactTimeUnits.Replace(value)
	if measure(compact) <= room {
		return compact
	}
	// Whole seconds suffice for a long wait. The advance count is exact.
	if dot := strings.LastIndexByte(compact, '.'); dot >= 0 {
		compact = compact[:dot] + "s"
	}
	if measure(compact) <= room {
		return compact
	}
	return strings.ReplaceAll(compact, " ", "")
}
