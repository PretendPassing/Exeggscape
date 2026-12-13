package planner

import (
	"fmt"

	"exeggscape/internal/model"
)

const (
	minPhase1Nominal     = 700
	minPhase2            = 500
	minPhase3            = 1792
	textToBaitExtra      = int64(6)
	baitToBallExtra      = int64(14)
	firstRetailReduction = 7
)

// encounterClock maps the first BEFORE-A target to an interval measured from
// Sweet Scent A or Hook A. Later intervals are differences between battle inputs.
type encounterClock struct {
	mode       model.Mode
	origin     int
	adjustment int
}

func clockFor(mode model.Mode, method model.Method, lead model.Lead, rolls int) (encounterClock, error) {
	c := encounterClock{mode: mode}
	if rolls < 1 {
		return c, fmt.Errorf("PID rolls must be positive")
	}
	switch mode {
	case model.BallOnly:
		c.origin = 288 - rolls
	case model.BaitRock:
		c.origin = 291 - rolls
	default:
		return c, fmt.Errorf("unknown catch mode %q", mode)
	}
	// The origin already includes the shared retail correction of -7.
	switch method {
	case model.SweetScent:
	case model.Fishing:
		c.origin -= 207
		c.adjustment = -44
	default:
		return c, fmt.Errorf("unknown encounter method %q", method)
	}
	switch lead {
	case "", model.LeadHigher:
	case model.LeadSameOrLower:
		c.adjustment += 6
	default:
		return c, fmt.Errorf("unknown lead level relation %q", lead)
	}
	return c, nil
}

func (c encounterClock) earliestAim() int64 {
	interval := 1
	if c.mode == model.BaitRock {
		interval = minPhase1Nominal - firstRetailReduction
	}
	return 2 * int64(max(0, interval-c.origin-c.adjustment))
}

func (c encounterClock) phases(aims []int64) ([]int, error) {
	count := 1
	if c.mode == model.BaitRock {
		count = 3
	}
	if len(aims) != count {
		return nil, fmt.Errorf("expected %d before-A middles", count)
	}
	for _, aim := range aims {
		if aim < 0 || aim&1 != 0 {
			return nil, fmt.Errorf("before-A upper middles must be nonnegative even raw indices")
		}
	}
	first := int(aims[0]/2) + c.origin + c.adjustment
	if first <= 0 {
		return nil, fmt.Errorf("first interval must be positive")
	}
	if c.mode == model.BallOnly {
		return []int{first}, nil
	}
	bait, ball := aims[1]-aims[0]-textToBaitExtra, aims[2]-aims[1]-baitToBallExtra
	if bait < 0 || ball < 0 {
		return nil, fmt.Errorf("middles do not form a forward continuous route")
	}
	return []int{first, int(bait / 2), int(ball / 2)}, nil
}

// RetailPhases returns intervals for the default higher-level lead.
func RetailPhases(aims []int64, rolls int, mode model.Mode, method model.Method) ([]int, error) {
	c, err := clockFor(mode, method, model.LeadHigher, rolls)
	if err != nil {
		return nil, err
	}
	return c.phases(aims)
}

func routeFor(windows []Window, clock encounterClock) (Route, bool) {
	aims := make([]int64, len(windows))
	for i, w := range windows {
		aims[i] = w.Aim
	}
	phases, err := clock.phases(aims)
	if err != nil || aims[0] < clock.earliestAim() {
		return Route{}, false
	}
	if clock.mode == model.BaitRock && (phases[1] < minPhase2 || phases[2] < minPhase3) {
		return Route{}, false
	}
	total := 0
	for _, p := range phases {
		total += p
	}
	return Route{Phases: phases, Windows: append([]Window(nil), windows...), Total: total, Weakest: widthMinimum(windows)}, true
}
