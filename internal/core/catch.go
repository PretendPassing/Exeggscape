package core

import (
	"math"
	"sort"
)

const (
	GBAFPS                     = 16777216.0 / 280896.0
	FRLGSweetScentLeadAdvances = 259.0
	// Fishing is anchored at A on the "Pokémon is on the hook" text. Retail
	// Dragonair validation measured this lead 207 timing advances earlier than
	// the existing Sweet Scent lead: 259 - 207 = 52.
	FRLGFishingLeadAdvances = 52.0
	FishingLeadReduction    = 207
	// Real-time EonTimer needs this reduction only on the first interval after
	// the main RNG manipulation. Raw/TAS/injection coordinates and every later
	// EonTimer phase remain unchanged.
	RealtimeFirstPhaseReduction = 7
)

type CatchMath struct {
	BaseFactor      int
	BaitFactor      int
	FinalFactor     int
	BaseThreshold   int
	FinalThreshold  int
	BaseFleePercent int
	BaitFleePercent int
}

func SafariCatchFactor(catchRate int) int {
	return catchRate * 100 / 1275
}

func BaitCatchFactor(factor int) int {
	factor /= 2
	if factor < 3 {
		factor = 3
	}
	return factor
}

func RockCatchFactor(factor int) int {
	factor *= 2
	if factor > 20 {
		factor = 20
	}
	return factor
}

func safariEscapeFactor(fleeRate int) int {
	factor := fleeRate * 100 / 1275
	if factor < 2 {
		factor = 2
	}
	return factor
}

func ShakeThresholdFromFactor(factor int) int {
	if factor <= 0 {
		return 0
	}
	effectiveCatchRate := factor * 1275 / 100
	odds := (effectiveCatchRate * 15 / 10) / 3
	if odds <= 0 {
		return 0
	}
	first := isqrt(16711680 / odds)
	second := isqrt(first)
	if second <= 0 {
		return 65536
	}
	threshold := 1048560 / second
	if threshold > 65536 {
		threshold = 65536
	}
	return threshold
}

func SpeciesCatchMath(species Species) CatchMath {
	base := SafariCatchFactor(species.CatchRate)
	bait := BaitCatchFactor(base)
	final := RockCatchFactor(bait)
	escape := safariEscapeFactor(species.FleeRate)
	baitEscape := escape / 4
	if baitEscape < 1 {
		baitEscape = 1
	}
	return CatchMath{
		BaseFactor:      base,
		BaitFactor:      bait,
		FinalFactor:     final,
		BaseThreshold:   ShakeThresholdFromFactor(base),
		FinalThreshold:  ShakeThresholdFromFactor(final),
		BaseFleePercent: escape * 5,
		BaitFleePercent: baitEscape * 5,
	}
}

func isqrt(n int) int {
	if n <= 0 {
		return 0
	}
	x := int(math.Sqrt(float64(n)))
	for (x+1)*(x+1) <= n {
		x++
	}
	for x*x > n {
		x--
	}
	return x
}

type CatchCluster struct {
	Start uint64
	End   uint64
	Aim   uint64
	Safe  int
}

func parityCounts(start, end uint64) (even, odd int) {
	if end < start {
		return 0, 0
	}
	total := int(end - start + 1)
	even = total / 2
	odd = total / 2
	if total%2 == 1 {
		if start%2 == 0 {
			even++
		} else {
			odd++
		}
	}
	return
}

func clusterSafe(start, end uint64) int {
	e, o := parityCounts(start, end)
	if e < o {
		return e
	}
	return o
}

func TimerForRawAim(rawAim uint64, pidRolls int) int {
	return TimerForRawAimWithMethod(rawAim, pidRolls, EncounterMethodSweetScent)
}

func TimerForRawAimWithMethod(rawAim uint64, pidRolls int, method EncounterMethod) int {
	generationCalls := 5 + 2*pidRolls
	wait := float64(rawAim)/2.0 + method.LeadAdvances() - float64(generationCalls)/2.0
	return int(math.Floor(wait + 0.5))
}

// RealtimeFirstPhaseTimerForRawAim converts the nominal raw target into the
// first user-facing EonTimer interval. Do not use this for TAS, RAM injection,
// Phase 2, or Phase 3.
func RealtimeFirstPhaseTimerForRawAim(rawAim uint64, pidRolls int) int {
	return RealtimeFirstPhaseTimerForRawAimWithMethod(rawAim, pidRolls, EncounterMethodSweetScent)
}

func RealtimeFirstPhaseTimerForRawAimWithMethod(rawAim uint64, pidRolls int, method EncounterMethod) int {
	return TimerForRawAimWithMethod(rawAim, pidRolls, method) - RealtimeFirstPhaseReduction
}

func AdvancesToSeconds(advances int) float64 {
	return float64(advances) / GBAFPS
}

// FindCatchClusters scans valid four-shake starts in [searchStart, searchEnd].
// earliestLimit == 0 collects every matching cluster; otherwise it may stop
// after enough early clusters have been found.
func FindCatchClusters(baseSeed uint32, threshold int, searchStart, searchEnd uint64, minSafe, earliestLimit int) []CatchCluster {
	if searchEnd < searchStart || threshold <= 0 {
		return nil
	}

	state := Advance(baseSeed, searchStart)
	passes := [4]bool{}
	inRun := false
	var runStart, runEnd uint64
	clusters := make([]CatchCluster, 0, max(earliestLimit, 16))

	finalize := func() {
		if !inRun {
			return
		}
		safe := clusterSafe(runStart, runEnd)
		if safe >= minSafe {
			clusters = append(clusters, CatchCluster{
				Start: runStart,
				End:   runEnd,
				Aim:   (runStart + runEnd + 1) / 2,
				Safe:  safe,
			})
		}
		inRun = false
	}

	for i := searchStart; i <= searchEnd+3; i++ {
		pass := int(High16(state)) < threshold
		passes[i%4] = pass
		if i >= searchStart+3 {
			start := i - 3
			valid := passes[start%4] && passes[(start+1)%4] && passes[(start+2)%4] && passes[(start+3)%4]
			if valid && start <= searchEnd {
				if !inRun {
					inRun = true
					runStart = start
				}
				runEnd = start
			} else if inRun {
				finalize()
				if earliestLimit > 0 && len(clusters) >= earliestLimit {
					break
				}
			}
		}
		state = Next(state)
	}
	finalize()
	return clusters
}

func RankCatchClusters(clusters []CatchCluster, pidRolls int) {
	RankCatchClustersWithMethod(clusters, pidRolls, EncounterMethodSweetScent)
}

func RankCatchClustersWithMethod(clusters []CatchCluster, pidRolls int, method EncounterMethod) {
	sort.SliceStable(clusters, func(i, j int) bool {
		ti := TimerForRawAimWithMethod(clusters[i].Aim, pidRolls, method)
		tj := TimerForRawAimWithMethod(clusters[j].Aim, pidRolls, method)
		// One extra safe timing advance is worth roughly two minutes, but
		// the planner still strongly prefers practical early routes.
		si := clusters[i].Safe*120 - int(AdvancesToSeconds(ti))
		sj := clusters[j].Safe*120 - int(AdvancesToSeconds(tj))
		if si != sj {
			return si > sj
		}
		if ti != tj {
			return ti < tj
		}
		return clusters[i].Start < clusters[j].Start
	})
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
