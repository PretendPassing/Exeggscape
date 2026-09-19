package core

import "testing"

func TestAdvanceAndPrevious(t *testing.T) {
	seed := uint32(0xA58A0FBF)
	if got := Next(Previous(seed)); got != seed {
		t.Fatalf("inverse mismatch: %08X", got)
	}
	manual := seed
	for i := 0; i < 258; i++ {
		manual = Next(manual)
	}
	if got := Advance(seed, 258); got != manual {
		t.Fatalf("jump mismatch: %08X vs %08X", got, manual)
	}
}

func TestPerfectModestFixture(t *testing.T) {
	info, err := VerifyEncounter(0xA58A0FBF, 0x6937DA48)
	if err != nil {
		t.Fatal(err)
	}
	if info.PreviousSeed != 0x0928ECFC || info.PIDRolls != 15 || info.NatureIndex != 15 {
		t.Fatalf("fixture mismatch: %+v", info)
	}
	clusters := FindCatchClusters(info.PreviousSeed, 45589, 0, 500000, 12, 5)
	if len(clusters) == 0 {
		t.Fatal("no clusters")
	}
	c := clusters[0]
	if c.Start != 7274 || c.End != 7304 || c.Aim != 7289 || c.Safe != 15 {
		t.Fatalf("cluster mismatch: %+v", c)
	}
	if got := TimerForRawAim(c.Aim, info.PIDRolls); got != 3886 {
		t.Fatalf("nominal timer mismatch: %d", got)
	}
	if got := RealtimeFirstPhaseTimerForRawAim(c.Aim, info.PIDRolls); got != 3879 {
		t.Fatalf("real-time first-phase timer mismatch: %d", got)
	}
	if len(clusters) >= 3 {
		if clusters[1].Aim != 122220 || clusters[2].Aim != 153472 {
			t.Fatalf("half-up center mismatch: %+v %+v", clusters[1], clusters[2])
		}
	}
}

func TestThresholds(t *testing.T) {
	cases := map[int]int{2: 30840, 3: 34952, 5: 38835, 6: 41942, 8: 45589, 14: 52428, 20: 55187}
	for factor, want := range cases {
		if got := ShakeThresholdFromFactor(factor); got != want {
			t.Fatalf("factor %d: got %d want %d", factor, got, want)
		}
	}
}

func TestBaitRockFactors(t *testing.T) {
	var chansey, parasect, nidorino Species
	for _, s := range SpeciesList() {
		switch s.Dex {
		case 113:
			chansey = s
		case 47:
			parasect = s
		case 33:
			nidorino = s
		}
	}
	cm := SpeciesCatchMath(chansey)
	if cm.BaseFactor != 2 || cm.BaitFactor != 3 || cm.FinalFactor != 6 || cm.FinalThreshold != 41942 || cm.BaseFleePercent != 45 || cm.BaitFleePercent != 10 {
		t.Fatalf("chansey math: %+v", cm)
	}
	if got := SafariRulesInternational.FleePercentAfterBait(cm); got != 10 {
		t.Fatalf("international Chansey Stage 2 flee: got %d want 10", got)
	}
	if got := SafariRulesJapanese.FleePercentAfterBait(cm); got != 45 {
		t.Fatalf("Japanese Chansey Stage 2 flee: got %d want 45", got)
	}
	pm := SpeciesCatchMath(parasect)
	if pm.FinalFactor != 6 || pm.FinalThreshold != 41942 || pm.BaseFleePercent != 25 || pm.BaitFleePercent != 5 {
		t.Fatalf("parasect math: %+v", pm)
	}
	nm := SpeciesCatchMath(nidorino)
	if nm.BaseFactor != 9 || nm.BaitFactor != 4 || nm.FinalFactor != 8 || nm.FinalThreshold != 45589 || nm.BaseFleePercent != 25 || nm.BaitFleePercent != 5 {
		t.Fatalf("nidorino math: %+v", nm)
	}
}

func TestBaitRockPlannerAndPhaseCopy(t *testing.T) {
	var nidorino Species
	for _, s := range SpeciesList() {
		if s.Dex == 33 {
			nidorino = s
		}
	}
	info, err := VerifyEncounter(0xA58A0FBF, 0x6937DA48)
	if err != nil {
		t.Fatal(err)
	}
	routes := FindBaitRockRoutes(info.PreviousSeed, nidorino, info.PIDRolls, 0, 500000, 12, 5)
	if len(routes) != 5 {
		t.Fatalf("expected routes, got %d", len(routes))
	}
	want := [][3]int{
		{1001, 607, 2263},
		{799, 607, 2465},
		{862, 619, 2390},
		{921, 617, 2333},
		{727, 607, 2537},
	}
	for i, r := range routes {
		if r.Catch.Safe < 12 || r.FleeSafe < 12 || r.BaitSafe < 12 {
			t.Fatalf("unsafe route: %+v", r)
		}
		if r.Rules != SafariRulesInternational || r.Stage2FleePercent() != 5 {
			t.Fatalf("wrong international rules: %+v", r)
		}
		if got := [3]int{r.Phase1, r.Phase2, r.Phase3}; got != want[i] {
			t.Fatalf("route %d phases: got %v want %v", i+1, got, want[i])
		}
		if r.Phase3 < DefaultMinPhase3Advances {
			t.Fatalf("phase3 too short: %+v", r)
		}
		if r.TotalAdvances() != TimerForRawAim(r.Catch.Aim, info.PIDRolls)-BaitRockExtraRawCalls/2-RealtimeFirstPhaseReduction {
			t.Fatalf("phase sum mismatch: %+v", r)
		}
		if nominal := TimerForRawAim(r.FleeAimRaw, info.PIDRolls); nominal-r.Phase1 != RealtimeFirstPhaseReduction {
			t.Fatalf("Phase 1 correction leaked or is missing: nominal=%d route=%+v", nominal, r)
		}
		for i := 0; i < 3; i++ {
			v := PhaseClipboardValue(r, i)
			if !IsBareAdvance(v) {
				t.Fatalf("phase copy is not bare: %q", v)
			}
		}
	}
}

func TestJapaneseBaitRockPlanner(t *testing.T) {
	var nidorino Species
	for _, s := range SpeciesList() {
		if s.Dex == 33 {
			nidorino = s
			break
		}
	}
	info, err := VerifyEncounter(0xA58A0FBF, 0x6937DA48)
	if err != nil {
		t.Fatal(err)
	}
	routes := FindBaitRockRoutesWithRules(info.PreviousSeed, nidorino, info.PIDRolls, 0, 500000, 12, 5, SafariRulesJapanese)
	if len(routes) != 5 {
		t.Fatalf("expected 5 Japanese routes, got %d", len(routes))
	}
	want := [][3]int{
		{1001, 649, 2221},
		{799, 645, 2427},
		{1046, 614, 2211},
		{921, 739, 2211},
		{758, 686, 2427},
	}
	for i, r := range routes {
		if r.Rules != SafariRulesJapanese {
			t.Fatalf("route %d lost Japanese rules: %+v", i+1, r)
		}
		if r.Stage2FleePercent() != r.Math.BaseFleePercent || r.Stage2FleePercent() != 25 {
			t.Fatalf("route %d modified Japanese flee factor: %+v", i+1, r)
		}
		if r.Catch.Safe < 12 || r.FleeSafe < 12 || r.BaitSafe < 12 {
			t.Fatalf("unsafe Japanese route: %+v", r)
		}
		if got := [3]int{r.Phase1, r.Phase2, r.Phase3}; got != want[i] {
			t.Fatalf("Japanese route %d phases: got %v want %v", i+1, got, want[i])
		}
		if r.TotalAdvances() != TimerForRawAim(r.Catch.Aim, info.PIDRolls)-BaitRockExtraRawCalls/2-RealtimeFirstPhaseReduction {
			t.Fatalf("Japanese phase sum mismatch: %+v", r)
		}
	}
}

func TestUserSelectedMinimumSafeAppliesToEveryStage(t *testing.T) {
	var nidorino Species
	for _, s := range SpeciesList() {
		if s.Dex == 33 {
			nidorino = s
			break
		}
	}
	info, err := VerifyEncounter(0xA58A0FBF, 0x6937DA48)
	if err != nil {
		t.Fatal(err)
	}
	for _, minSafe := range []int{5, 12, 16} {
		routes := FindBaitRockRoutesWithRules(info.PreviousSeed, nidorino, info.PIDRolls, 0, 5000000, minSafe, 3, SafariRulesJapanese)
		if len(routes) == 0 {
			t.Fatalf("no Japanese routes for user-selected minimum %d", minSafe)
		}
		for _, r := range routes {
			if r.FleeSafe < minSafe || r.BaitSafe < minSafe || r.Catch.Safe < minSafe {
				t.Fatalf("minimum %d not independently enforced: %+v", minSafe, r)
			}
		}
	}
}

func TestPhaseClipboardExactValues(t *testing.T) {
	r := BaitRockRoute{Phase1: 1291, Phase2: 605, Phase3: 1982}
	want := []string{"1291", "605", "1982"}
	for i := range want {
		if got := PhaseClipboardValue(r, i); got != want[i] {
			t.Fatalf("phase %d clipboard: got %q want %q", i+1, got, want[i])
		}
	}
}

func TestNormalClipboardExactValue(t *testing.T) {
	c := CatchCluster{Aim: 7289}
	if got := NormalClipboardValue(c, 15); got != "3879" {
		t.Fatalf("normal clipboard: got %q want %q", got, "3879")
	}
	if !IsBareAdvance(NormalClipboardValue(c, 15)) {
		t.Fatal("normal clipboard is not a bare advance")
	}
}

func TestDisplayedTotalTimes(t *testing.T) {
	info, err := VerifyEncounter(0xA58A0FBF, 0x6937DA48)
	if err != nil {
		t.Fatal(err)
	}
	clusters := FindCatchClusters(info.PreviousSeed, 45589, 0, 500000, 12, 1)
	if len(clusters) != 1 {
		t.Fatalf("expected one normal proposal, got %d", len(clusters))
	}
	normalTotal := NormalRouteTotalAdvances(clusters[0], info.PIDRolls)
	if normalTotal != 3879 || FormatDurationFromAdvances(normalTotal) != "1 min 04.945 s" {
		t.Fatalf("normal total display mismatch: %d / %s", normalTotal, FormatDurationFromAdvances(normalTotal))
	}

	var nidorino Species
	for _, s := range SpeciesList() {
		if s.Dex == 33 {
			nidorino = s
			break
		}
	}
	routes := FindBaitRockRoutesWithRules(info.PreviousSeed, nidorino, info.PIDRolls, 0, 500000, 12, 1, SafariRulesJapanese)
	if len(routes) != 1 {
		t.Fatalf("expected one Bait + Rock proposal, got %d", len(routes))
	}
	baitTotal := routes[0].TotalAdvances()
	if baitTotal != 3871 || FormatDurationFromAdvances(baitTotal) != "1 min 04.811 s" {
		t.Fatalf("Bait + Rock total display mismatch: %d / %s", baitTotal, FormatDurationFromAdvances(baitTotal))
	}
}

func TestSafariEncounterMethodClassification(t *testing.T) {
	fishingOnly := map[int]bool{60: true, 118: true, 119: true, 129: true, 147: true, 148: true}
	choice := map[int]bool{54: true, 79: true}
	for _, species := range SpeciesList() {
		switch {
		case fishingOnly[species.Dex]:
			if species.DefaultEncounterMethod() != EncounterMethodFishing || !species.SupportsEncounterMethod(EncounterMethodFishing) || species.SupportsEncounterMethod(EncounterMethodSweetScent) {
				t.Fatalf("species %d is not Fishing-only: %+v", species.Dex, species)
			}
		case choice[species.Dex]:
			if !species.HasEncounterMethodChoice() || !species.SupportsEncounterMethod(EncounterMethodSweetScent) || !species.SupportsEncounterMethod(EncounterMethodFishing) {
				t.Fatalf("species %d lost its Surf/Fishing choice: %+v", species.Dex, species)
			}
		default:
			if species.DefaultEncounterMethod() != EncounterMethodSweetScent || !species.SupportsEncounterMethod(EncounterMethodSweetScent) || species.SupportsEncounterMethod(EncounterMethodFishing) {
				t.Fatalf("species %d is not Sweet Scent-only: %+v", species.Dex, species)
			}
		}
	}
}

func TestRetailDragonairFishingTimingRegression(t *testing.T) {
	info, err := VerifyEncounter(0x6FEFA0E3, 0x207903DC)
	if err != nil {
		t.Fatal(err)
	}
	if info.PreviousSeed != 0x7A7B3C30 || info.PIDRolls != 3 || info.GenerationCalls != 11 {
		t.Fatalf("Dragonair encounter fixture mismatch: %+v", info)
	}

	const (
		fleeAim  = uint64(14664)
		baitAim  = uint64(16509)
		catchAim = uint64(27291)
	)
	sweetPhase1Nominal := TimerForRawAimWithMethod(fleeAim, info.PIDRolls, EncounterMethodSweetScent)
	fishingPhase1Nominal := TimerForRawAimWithMethod(fleeAim, info.PIDRolls, EncounterMethodFishing)
	if sweetPhase1Nominal != 7586 || fishingPhase1Nominal != 7379 || sweetPhase1Nominal-fishingPhase1Nominal != FishingLeadReduction {
		t.Fatalf("encounter lead mismatch: Sweet Scent %d, Fishing %d", sweetPhase1Nominal, fishingPhase1Nominal)
	}
	if got := RealtimeFirstPhaseTimerForRawAimWithMethod(fleeAim, info.PIDRolls, EncounterMethodFishing); got != 7372 {
		t.Fatalf("retail Fishing Phase 1: got %d want 7372", got)
	}

	phase2 := int((baitAim-fleeAim-FirstAToStableRaw)/2) - BaitToNextFleeAdvances
	if phase2 != 605 {
		t.Fatalf("Dragonair Phase 2: got %d want 605", phase2)
	}
	fishingTotalNominal := TimerForRawAimWithMethod(catchAim, info.PIDRolls, EncounterMethodFishing) - BaitRockExtraRawCalls/2
	phase3 := fishingTotalNominal - fishingPhase1Nominal - phase2
	if phase3 != 5700 {
		t.Fatalf("Dragonair Phase 3: got %d want 5700", phase3)
	}
	if got := [3]int{fishingPhase1Nominal - RealtimeFirstPhaseReduction, phase2, phase3}; got != [3]int{7372, 605, 5700} {
		t.Fatalf("retail Dragonair phases: got %v want [7372 605 5700]", got)
	}

	cluster := CatchCluster{Start: 27284, End: 27297, Aim: catchAim, Safe: 7}
	sweetBallOnly := NormalRouteTotalAdvancesWithMethod(cluster, info.PIDRolls, EncounterMethodSweetScent)
	fishingBallOnly := NormalRouteTotalAdvancesWithMethod(cluster, info.PIDRolls, EncounterMethodFishing)
	if sweetBallOnly-fishingBallOnly != FishingLeadReduction {
		t.Fatalf("Ball-only method shift: Sweet Scent %d, Fishing %d", sweetBallOnly, fishingBallOnly)
	}

	var dragonair Species
	for _, species := range SpeciesList() {
		if species.Dex == 148 {
			dragonair = species
			break
		}
	}
	routes := FindBaitRockRoutesWithRulesAndMethod(info.PreviousSeed, dragonair, info.PIDRolls, 0, 30000, 7, 50, SafariRulesInternational, EncounterMethodFishing)
	found := false
	for _, route := range routes {
		if route.FleeAimRaw == fleeAim && route.BaitCheckRaw == baitAim && route.Catch.Start == cluster.Start && route.Catch.End == cluster.End {
			found = true
			if route.Method != EncounterMethodFishing || [3]int{route.Phase1, route.Phase2, route.Phase3} != [3]int{7372, 605, 5700} {
				t.Fatalf("planner changed the validated Dragonair route: %+v", route)
			}
			break
		}
	}
	if !found {
		t.Fatalf("validated Dragonair route not found among %d Fishing routes", len(routes))
	}
}
