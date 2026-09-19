package core

import (
	"sort"
)

const (
	FirstAToStableRaw        = 15
	BaitToNextFleeAdvances   = 310
	BaitRockExtraRawCalls    = 16
	DefaultMinPhase1Advances = 700
	DefaultMinPhase2Advances = 600
	DefaultMinPhase3Advances = 1792 // just over 30 seconds
)

type ParityWindow struct {
	Start  uint64 // candidates are Start, Start+2, ... End
	End    uint64
	Aim    uint64
	Count  int
	Parity int
}

type BaitRockRoute struct {
	Phase1       int
	Phase2       int
	Phase3       int
	Method       EncounterMethod
	Rules        SafariRules
	FleeAimRaw   uint64
	BaitCheckRaw uint64
	FleeSafe     int
	BaitSafe     int
	Catch        CatchCluster
	Math         CatchMath
	Score        int
}

func (r BaitRockRoute) TotalAdvances() int {
	return r.Phase1 + r.Phase2 + r.Phase3
}

func (r BaitRockRoute) PhaseValue(index int) int {
	switch index {
	case 0:
		return r.Phase1
	case 1:
		return r.Phase2
	case 2:
		return r.Phase3
	default:
		return 0
	}
}

func (r BaitRockRoute) Stage2FleePercent() int {
	return r.Rules.FleePercentAfterBait(r.Math)
}

// FindParitySafeWindows finds same-parity timing lanes. A candidate p is safe
// when high16(state[p+offset]) % 100 >= fleePercent.
func FindParitySafeWindows(baseSeed uint32, searchStart, searchEnd uint64, offset uint64, fleePercent, minCount, maxWindows int) []ParityWindow {
	if searchEnd < searchStart || minCount <= 0 {
		return nil
	}
	out := make([]ParityWindow, 0, maxWindows)
	for parity := 0; parity < 2; parity++ {
		p := searchStart
		if int(p&1) != parity {
			p++
		}
		if p > searchEnd {
			continue
		}
		state := Advance(baseSeed, p+offset)
		inRun := false
		var runStart, runEnd uint64
		count := 0
		finalize := func() {
			if inRun && count >= minCount {
				out = append(out, ParityWindow{
					Start:  runStart,
					End:    runEnd,
					Aim:    runStart + uint64(count-1), // +2*(count-1)/2
					Count:  count,
					Parity: parity,
				})
			}
			inRun = false
			count = 0
		}
		for ; p <= searchEnd; p += 2 {
			safe := int(High16(state)%100) >= fleePercent
			if safe {
				if !inRun {
					inRun = true
					runStart = p
					count = 0
				}
				runEnd = p
				count++
			} else if inRun {
				finalize()
			}
			state = Next(Next(state))
		}
		finalize()
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		return out[i].Parity < out[j].Parity
	})
	if maxWindows > 0 && len(out) > maxWindows {
		out = out[:maxWindows]
	}
	return out
}

func alignParityAtLeast(v uint64, parity int) uint64 {
	if int(v&1) != parity {
		return v + 1
	}
	return v
}

func alignParityAtMost(v uint64, parity int) uint64 {
	if int(v&1) != parity {
		if v == 0 {
			return 0
		}
		return v - 1
	}
	return v
}

func intersectParityWindow(w ParityWindow, lo, hi uint64, wantedCount int) (ParityWindow, bool) {
	if lo < w.Start {
		lo = w.Start
	}
	if hi > w.End {
		hi = w.End
	}
	lo = alignParityAtLeast(lo, w.Parity)
	hi = alignParityAtMost(hi, w.Parity)
	if hi < lo {
		return ParityWindow{}, false
	}
	count := int((hi-lo)/2 + 1)
	if count < wantedCount {
		return ParityWindow{}, false
	}
	// Use an intentionally human-sized subwindow rather than letting a huge
	// 95% bait run dominate the route score or display.
	if wantedCount > 0 && count > wantedCount {
		hi = lo + uint64(2*(wantedCount-1))
		count = wantedCount
	}
	aim := lo + uint64(2*((count-1)/2))
	return ParityWindow{Start: lo, End: hi, Aim: aim, Count: count, Parity: w.Parity}, true
}

func capCenteredWindow(w ParityWindow, capCount int) ParityWindow {
	if capCount <= 0 || w.Count <= capCount {
		return w
	}
	startIndex := (w.Count - capCount) / 2
	start := w.Start + uint64(2*startIndex)
	end := start + uint64(2*(capCount-1))
	aim := start + uint64(2*((capCount-1)/2))
	return ParityWindow{Start: start, End: end, Aim: aim, Count: capCount, Parity: w.Parity}
}

func FindBaitRockRoutes(baseSeed uint32, species Species, pidRolls int, searchStart, searchEnd uint64, minSafe, resultCount int) []BaitRockRoute {
	return FindBaitRockRoutesWithRulesAndMethod(baseSeed, species, pidRolls, searchStart, searchEnd, minSafe, resultCount, SafariRulesInternational, EncounterMethodSweetScent)
}

// FindBaitRockRoutesWithRules searches the same complete three-phase route in
// both regional rule sets. Japanese rules keep the Stage 2 flee threshold at
// the species' base value; all catch-factor math and timing offsets are shared.
func FindBaitRockRoutesWithRules(baseSeed uint32, species Species, pidRolls int, searchStart, searchEnd uint64, minSafe, resultCount int, rules SafariRules) []BaitRockRoute {
	return FindBaitRockRoutesWithRulesAndMethod(baseSeed, species, pidRolls, searchStart, searchEnd, minSafe, resultCount, rules, EncounterMethodSweetScent)
}

// FindBaitRockRoutesWithRulesAndMethod keeps the catch, flee, and bait route
// search shared while selecting the verified encounter-specific lead for the
// first timer interval. Changing the method shifts the total and Phase 1 by the
// same amount, so Phase 2 and Phase 3 keep their route-relative values.
func FindBaitRockRoutesWithRulesAndMethod(baseSeed uint32, species Species, pidRolls int, searchStart, searchEnd uint64, minSafe, resultCount int, rules SafariRules, method EncounterMethod) []BaitRockRoute {
	if resultCount <= 0 || searchEnd < searchStart {
		return nil
	}
	if !rules.Valid() || !method.Valid() || !species.SupportsEncounterMethod(method) {
		return nil
	}
	mathInfo := SpeciesCatchMath(species)

	// Gather a generous set of final catch candidates, then rank them with
	// practical time and final-ball safety as the dominant criteria.
	catchCandidates := FindCatchClusters(baseSeed, mathInfo.FinalThreshold, searchStart, searchEnd, minSafe, 600)
	if len(catchCandidates) == 0 {
		return nil
	}
	RankCatchClustersWithMethod(catchCandidates, pidRolls, method)
	if len(catchCandidates) > 160 {
		catchCandidates = catchCandidates[:160]
	}

	// Flee/Bait windows are frequent. Retaining the first several thousand is
	// enough for early complete routes while keeping combinations bounded.
	fleeWindows := FindParitySafeWindows(baseSeed, searchStart, searchEnd, 7, mathInfo.BaseFleePercent, minSafe, 5000)
	stage2FleePercent := rules.FleePercentAfterBait(mathInfo)
	baitWindows := FindParitySafeWindows(baseSeed, searchStart, searchEnd, 0, stage2FleePercent, minSafe, 8000)
	if len(fleeWindows) == 0 || len(baitWindows) == 0 {
		return nil
	}
	baitByParity := [2][]ParityWindow{}
	for _, w := range baitWindows {
		baitByParity[w.Parity] = append(baitByParity[w.Parity], w)
	}

	routes := make([]BaitRockRoute, 0, resultCount*12)
	seen := make(map[[4]uint64]struct{})
	for _, catchCluster := range catchCandidates {
		normalTotal := TimerForRawAimWithMethod(catchCluster.Aim, pidRolls, method)
		total := normalTotal - BaitRockExtraRawCalls/2
		if total < DefaultMinPhase1Advances+DefaultMinPhase2Advances+DefaultMinPhase3Advances {
			continue
		}

		for _, naturalFlee := range fleeWindows {
			flee := capCenteredWindow(naturalFlee, minSafe+8)
			p1Nominal := TimerForRawAimWithMethod(flee.Aim, pidRolls, method)
			p1 := p1Nominal - RealtimeFirstPhaseReduction
			if p1Nominal < DefaultMinPhase1Advances {
				continue
			}
			maxP2 := total - p1Nominal - DefaultMinPhase3Advances
			if maxP2 < DefaultMinPhase2Advances {
				continue
			}

			qLo := flee.Aim + FirstAToStableRaw + uint64(2*(DefaultMinPhase2Advances+BaitToNextFleeAdvances))
			qHi := flee.Aim + FirstAToStableRaw + uint64(2*(maxP2+BaitToNextFleeAdvances))
			wantedParity := 1 - flee.Parity
			for _, naturalBait := range baitByParity[wantedParity] {
				if naturalBait.End < qLo {
					continue
				}
				if naturalBait.Start > qHi {
					break
				}
				bait, ok := intersectParityWindow(naturalBait, qLo, qHi, minSafe+4)
				if !ok {
					// A run may have only the exact minimum left inside the legal
					// interval. Use that rather than discarding an otherwise safe route.
					bait, ok = intersectParityWindow(naturalBait, qLo, qHi, minSafe)
				}
				if !ok {
					continue
				}
				delta := int64(bait.Aim) - int64(flee.Aim) - FirstAToStableRaw
				if delta < 0 || delta%2 != 0 {
					continue
				}
				p2 := int(delta/2) - BaitToNextFleeAdvances
				// P1 is displayed seven advances earlier for real-time EonTimer,
				// but the route geometry remains anchored to the nominal P1 target.
				// Therefore P2 and P3 must not absorb the first-phase correction.
				p3 := total - p1Nominal - p2
				if p2 < DefaultMinPhase2Advances || p3 < DefaultMinPhase3Advances {
					continue
				}
				key := [4]uint64{flee.Aim, bait.Aim, catchCluster.Start, catchCluster.End}
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}

				// The final ball window is the priority. Extra flee/bait width is
				// useful but deliberately saturates so a gigantic bait run cannot
				// compensate for a weak final catch cluster.
				totalSeconds := int(AdvancesToSeconds(total))
				score := catchCluster.Safe*120 - totalSeconds
				score += minInt(flee.Count, minSafe+8) * 2
				score += minInt(bait.Count, minSafe+4)
				score -= (p2 - DefaultMinPhase2Advances) / 10
				routes = append(routes, BaitRockRoute{
					Phase1:       p1,
					Phase2:       p2,
					Phase3:       p3,
					Method:       method,
					Rules:        rules,
					FleeAimRaw:   flee.Aim,
					BaitCheckRaw: bait.Aim,
					FleeSafe:     flee.Count,
					BaitSafe:     bait.Count,
					Catch:        catchCluster,
					Math:         mathInfo,
					Score:        score,
				})
				break // one practical bait target per flee target
			}
			if len(routes) >= resultCount*80 {
				break
			}
		}
		if len(routes) >= resultCount*80 {
			break
		}
	}

	sort.SliceStable(routes, func(i, j int) bool {
		if routes[i].Score != routes[j].Score {
			return routes[i].Score > routes[j].Score
		}
		if routes[i].TotalAdvances() != routes[j].TotalAdvances() {
			return routes[i].TotalAdvances() < routes[j].TotalAdvances()
		}
		if routes[i].Catch.Safe != routes[j].Catch.Safe {
			return routes[i].Catch.Safe > routes[j].Catch.Safe
		}
		return routes[i].Phase1 < routes[j].Phase1
	})
	if len(routes) > resultCount {
		routes = routes[:resultCount]
	}
	return routes
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
