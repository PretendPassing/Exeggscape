package planner

import (
	"exeggscape/internal/model"
	"fmt"
)

// ValidateRoute independently evaluates every protected raw state. It does not
// trust a search-run length, the injected state's own value, or a parity flag.
func ValidateRoute(base uint32, profile model.Profile, mathInfo model.CatchMath, mode model.Mode, route Route) error {
	wanted := 3
	if mode == model.BallOnly {
		wanted = 1
	} else if mode != model.BaitRock {
		return fmt.Errorf("unknown catch mode")
	}
	if len(route.Windows) != wanted || len(route.Phases) != wanted {
		return fmt.Errorf("route has the wrong number of phases")
	}
	if route.Weakest != widthMinimum(route.Windows) {
		return fmt.Errorf("incorrect weakest-window label")
	}
	total := 0
	for _, p := range route.Phases {
		if p <= 0 {
			return fmt.Errorf("nonpositive timer interval")
		}
		total += p
	}
	if total != route.Total {
		return fmt.Errorf("route total differs from its intervals")
	}
	for i, w := range route.Windows {
		lag := profile.BallLag
		flee := 0
		ball := mode == model.BallOnly || i == 2
		if !ball {
			if i == 0 {
				lag, flee = profile.TextLag, mathInfo.TextFlee
			} else {
				lag, flee = profile.BaitLag, mathInfo.BaitFlee
			}
		}
		if w.Lag != lag || w.Width < AbsoluteMinimum || w.Aim < 0 || w.Aim&1 != 0 {
			return fmt.Errorf("invalid phase %d window", i+1)
		}
		left, right := guardOffsets(w.Width)
		if w.GuardStart != w.Aim+left || w.GuardEnd != w.Aim+right || w.GuardStart < 0 {
			return fmt.Errorf("incorrect phase %d paired guards", i+1)
		}
		if w.Start > w.GuardStart+lag || w.End < w.GuardEnd+lag {
			return fmt.Errorf("phase %d guards fall outside passing run", i+1)
		}
		end := w.GuardEnd + lag
		threshold := mathInfo.FinalThreshold
		if mode == model.BallOnly {
			threshold = mathInfo.BaseThreshold
		}
		if ball {
			end += 3
		}
		state := model.Advance(base, uint64(w.GuardStart+lag))
		for raw := w.GuardStart + lag; raw <= end; raw++ {
			if ball {
				if int(model.High16(state)) >= threshold {
					return fmt.Errorf("phase %d fails shake check at raw %d", i+1, raw)
				}
			} else if int(model.High16(state))%100 < flee {
				return fmt.Errorf("phase %d flees at raw %d", i+1, raw)
			}
			state = model.Next(state)
		}
	}
	return nil
}

// ValidateResultRoute adds the exact method/PID-generation timing contract to
// the independent protected-state validation.
func ValidateResultRoute(result Result, route Route) error {
	if err := ValidateRoute(result.Encounter.BaseSeed, result.Profile, result.Math, result.Request.Mode, route); err != nil {
		return err
	}
	aims := make([]int64, len(route.Windows))
	for i, w := range route.Windows {
		aims[i] = w.Aim
	}
	clock, err := clockFor(result.Request.Mode, result.Request.Method, result.Request.Lead, result.Encounter.PIDRolls)
	if err != nil {
		return err
	}
	phases, err := clock.phases(aims)
	if err != nil {
		return err
	}
	for i, p := range phases {
		if p != route.Phases[i] {
			return fmt.Errorf("phase %d timer does not correspond to its raw middle", i+1)
		}
	}
	minimum := result.Request.Minimum
	if minimum == 0 {
		minimum = AbsoluteMinimum
	}
	if minimum < AbsoluteMinimum {
		return fmt.Errorf("minimum window must be at least6")
	}
	if route.Recommended {
		minimum = AbsoluteMinimum
	}
	for _, w := range route.Windows {
		if w.Width < minimum {
			return fmt.Errorf("route violates the requested minimum")
		}
	}
	if result.Request.Mode == model.BaitRock {
		if phases[0]+firstRetailReduction < minPhase1Nominal || phases[1] < minPhase2 || phases[2] < minPhase3 {
			return fmt.Errorf("route leaves insufficient navigation time")
		}
	}
	return nil
}
