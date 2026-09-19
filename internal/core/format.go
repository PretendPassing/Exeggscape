package core

import (
	"fmt"
	"strconv"
	"strings"
)

func PlainAdvance(v int) string {
	return strconv.Itoa(v)
}

func PlainRaw(v uint64) string {
	return strconv.FormatUint(v, 10)
}

func FormatDurationFromAdvances(advances int) string {
	seconds := AdvancesToSeconds(advances)
	if seconds < 60 {
		return fmt.Sprintf("%.3f s", seconds)
	}
	totalMillis := int64(seconds*1000 + 0.5)
	h := totalMillis / 3_600_000
	totalMillis %= 3_600_000
	m := totalMillis / 60_000
	totalMillis %= 60_000
	s := float64(totalMillis) / 1000
	if h > 0 {
		return fmt.Sprintf("%d h %d min %06.3f s", h, m, s)
	}
	return fmt.Sprintf("%d min %06.3f s", m, s)
}

// NormalRouteTotalAdvances is the real post-manipulation wait shown to the
// user for a Ball-only proposal. It deliberately includes the real-time
// first-phase correction and does not alter the nominal RNG target.
func NormalRouteTotalAdvances(cluster CatchCluster, pidRolls int) int {
	return NormalRouteTotalAdvancesWithMethod(cluster, pidRolls, EncounterMethodSweetScent)
}

func NormalRouteTotalAdvancesWithMethod(cluster CatchCluster, pidRolls int, method EncounterMethod) int {
	return RealtimeFirstPhaseTimerForRawAimWithMethod(cluster.Aim, pidRolls, method)
}

func NormalRouteText(species Species, encounter EncounterInfo, cluster CatchCluster, german bool) string {
	return NormalRouteTextWithMethod(species, encounter, cluster, EncounterMethodSweetScent, german)
}

func NormalRouteTextWithMethod(species Species, encounter EncounterInfo, cluster CatchCluster, method EncounterMethod, german bool) string {
	timer := NormalRouteTotalAdvancesWithMethod(cluster, encounter.PIDRolls, method)
	if german {
		return fmt.Sprintf("Exeggscape — %s — %s\r\nEncounter-Methode: %s\r\nCatch-Cluster: %s – %s\r\nZiel-Advance: %s\r\nEonTimer-Intervall: %d Advances\r\nGesamtzeit: %s\r\nSicherer Cluster: %d Advances",
			species.German, encounter.Nature(true), method.Name(true), PlainRaw(cluster.Start), PlainRaw(cluster.End), PlainRaw(cluster.Aim), timer, FormatDurationFromAdvances(timer), cluster.Safe)
	}
	return fmt.Sprintf("Exeggscape — %s — %s\r\nEncounter method: %s\r\nCatch cluster: %s – %s\r\nAim advance: %s\r\nEonTimer interval: %d advances\r\nTotal time: %s\r\nSafe cluster: %d advances",
		species.English, encounter.Nature(false), method.Name(false), PlainRaw(cluster.Start), PlainRaw(cluster.End), PlainRaw(cluster.Aim), timer, FormatDurationFromAdvances(timer), cluster.Safe)
}

func BaitRouteText(index int, route BaitRockRoute, german bool) string {
	if german {
		return fmt.Sprintf("Exeggscape — Köder + Stein Route %d\r\nEncounter-Methode: %s\r\nRegelset: %s\r\nPhase 1 — Wild-Text A: %d Advances • %s (sicher %d Advances)\r\nPhase 2 — Köder A: %d Advances • %s (sicher %d Advances)\r\nPhase 3 — Stein ohne Timing, Safari-Ball A beim letzten Piepton: %d Advances • %s\r\nGesamtzeit: %d Advances • %s\r\nCatch-Cluster: %s – %s\r\nZiel-Advance: %s\r\nSicherer Catch-Cluster: %d Advances\r\nFlucht: %d%% → %d%%\r\nFangfaktor: %d → %d → %d\r\nFinaler Schwellenwert: %d",
			index, route.Method.Name(true), route.Rules.Name(true), route.Phase1, FormatDurationFromAdvances(route.Phase1), route.FleeSafe,
			route.Phase2, FormatDurationFromAdvances(route.Phase2), route.BaitSafe,
			route.Phase3, FormatDurationFromAdvances(route.Phase3),
			route.TotalAdvances(), FormatDurationFromAdvances(route.TotalAdvances()),
			PlainRaw(route.Catch.Start), PlainRaw(route.Catch.End), PlainRaw(route.Catch.Aim), route.Catch.Safe,
			route.Math.BaseFleePercent, route.Stage2FleePercent(),
			route.Math.BaseFactor, route.Math.BaitFactor, route.Math.FinalFactor, route.Math.FinalThreshold)
	}
	return fmt.Sprintf("Exeggscape — Bait + Rock Route %d\r\nEncounter method: %s\r\nRule set: %s\r\nPhase 1 — Wild text A: %d advances • %s (safe %d advances)\r\nPhase 2 — Bait A: %d advances • %s (safe %d advances)\r\nPhase 3 — Rock untimed, Safari Ball A at the final beep: %d advances • %s\r\nTotal time: %d advances • %s\r\nCatch cluster: %s – %s\r\nAim advance: %s\r\nSafe catch cluster: %d advances\r\nFlee: %d%% → %d%%\r\nCatch factor: %d → %d → %d\r\nFinal threshold: %d",
		index, route.Method.Name(false), route.Rules.Name(false), route.Phase1, FormatDurationFromAdvances(route.Phase1), route.FleeSafe,
		route.Phase2, FormatDurationFromAdvances(route.Phase2), route.BaitSafe,
		route.Phase3, FormatDurationFromAdvances(route.Phase3),
		route.TotalAdvances(), FormatDurationFromAdvances(route.TotalAdvances()),
		PlainRaw(route.Catch.Start), PlainRaw(route.Catch.End), PlainRaw(route.Catch.Aim), route.Catch.Safe,
		route.Math.BaseFleePercent, route.Stage2FleePercent(),
		route.Math.BaseFactor, route.Math.BaitFactor, route.Math.FinalFactor, route.Math.FinalThreshold)
}

func NormalClipboardValue(cluster CatchCluster, pidRolls int) string {
	return NormalClipboardValueWithMethod(cluster, pidRolls, EncounterMethodSweetScent)
}

func NormalClipboardValueWithMethod(cluster CatchCluster, pidRolls int, method EncounterMethod) string {
	return PlainAdvance(NormalRouteTotalAdvancesWithMethod(cluster, pidRolls, method))
}

func PhaseClipboardValue(route BaitRockRoute, index int) string {
	return PlainAdvance(route.PhaseValue(index))
}

func IsBareAdvance(text string) bool {
	if text == "" || strings.ContainsAny(text, " \t\r\n'´,.") {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
