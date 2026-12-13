package planner

import (
	"context"
	"fmt"
	"math"
	"sort"

	"exeggscape/internal/model"
)

const unlimitedAim int64 = 1 << 62

// Search scans one bounded LCG orbit and joins complete guarded windows in
// chronological order. Every returned interval refers to its own before-A
// middle, rather than to a disconnected collection of successful states.
func Search(ctx context.Context, req Request, progress func(Progress)) (Result, error) {
	result := Result{Request: req}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if req.SearchEnd == 0 {
		req.SearchEnd = DefaultSearchEnd
	}
	if req.SearchEnd < 1 || req.SearchEnd > int64(math.MaxUint32) {
		return result, fmt.Errorf("search range must be between1 and4294967295 raw states")
	}
	if req.Results == 0 {
		req.Results = 5
	}
	if req.Results < 1 || req.Results > 100 {
		return result, fmt.Errorf("result count must be between1 and100")
	}
	if req.Minimum == 0 {
		req.Minimum = AbsoluteMinimum
	}
	if req.Minimum < AbsoluteMinimum || req.Minimum > 1000 {
		return result, fmt.Errorf("minimum window must be between6 and1000")
	}
	// Recommendations always search from the absolute safe floor. The user's
	// chosen minimum filters only the additional rows after the first three.
	minimum := AbsoluteMinimum
	if req.Mode != model.BallOnly && req.Mode != model.BaitRock {
		return result, fmt.Errorf("unknown catch mode")
	}
	profile, err := model.ProfileFor(req.GameLanguage)
	if err != nil {
		return result, err
	}
	species, ok := model.FindSpecies(req.SpeciesDex)
	if !ok {
		return result, fmt.Errorf("unknown Safari species")
	}
	if req.Method == "" {
		req.Method = species.DefaultMethod()
	}
	if !species.Supports(req.Method) {
		return result, fmt.Errorf("species does not support the selected encounter method")
	}
	if req.Lead == "" {
		req.Lead = model.LeadHigher
	}
	encounter, err := model.VerifyEncounter(ctx, req.EncounterSeed, req.PID)
	if err != nil {
		return result, err
	}
	clock, err := clockFor(req.Mode, req.Method, req.Lead, encounter.PIDRolls)
	if err != nil {
		return result, err
	}
	result.FirstPhaseAdjustment = clock.adjustment
	result.Request, result.Encounter, result.Profile = req, encounter, profile
	result.Math = model.MathFor(species, profile)
	text, bait, catches, scanned, err := collectSpans(ctx, encounter.BaseSeed, req, result.Math, minimum, progress)
	result.Scanned = scanned
	if err != nil {
		return result, err
	}
	result.Complete = true
	if req.Mode == model.BallOnly {
		var routes []Route
		bestWidth := 0
		aimLow := clock.earliestAim()
		for i, s := range catches {
			if i&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return result, err
				}
			}
			w, ok := constrainedWindow(s, profile.BallLag, minimum, aimLow, unlimitedAim)
			if !ok || w.Width <= bestWidth {
				continue
			}
			route, ok := routeFor([]Window{w}, clock)
			if ok {
				routes = append(routes, route)
				bestWidth = w.Width
			}
		}
		result.Routes = selectRoutes(routes, req)
		result.Recommendation = recommendationCode()
		return result, nil
	}
	firstAim := clock.earliestAim()
	texts := newTextIndex(text, profile.TextLag, minimum, firstAim)
	if len(texts.windows) == 0 || len(bait) == 0 || len(catches) == 0 {
		result.Recommendation = "no_complete_route_in_range"
		return result, nil
	}
	earliestText := earliestByWidth(text, profile.TextLag, minimum, firstAim)
	fullPrefixes := make([]prefix, 0, len(bait))
	maxText, maxBait := 0, 0
	for i, s := range bait {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return result, err
			}
		}
		for _, w := range baitCandidates(s, profile.BaitLag, minimum, earliestText, unlimitedAim) {
			tw, ok := texts.bestBefore(w.Aim - 2*minPhase2 - textToBaitExtra)
			if !ok {
				continue
			}
			fullPrefixes = append(fullPrefixes, prefix{text: tw, bait: w})
			if tw.Width > maxText {
				maxText = tw.Width
			}
			if w.Width > maxBait {
				maxBait = w.Width
			}
		}
	}
	if len(fullPrefixes) == 0 {
		result.Recommendation = "no_complete_route_in_range"
		return result, nil
	}
	sort.Slice(fullPrefixes, func(i, j int) bool { return fullPrefixes[i].bait.Aim < fullPrefixes[j].bait.Aim })
	earliestBait := earliestPrefixAims(bait, profile.BaitLag, minimum, earliestText)
	collector := newRouteCollector(maxText, maxBait)
	eligible := make([]prefix, 0, 32)
	pi := 0
	for i, s := range catches {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return result, err
			}
		}
		candidates := make([]Window, 0, 4)
		seen := make(map[[2]int64]bool)
		for width := minimum; width < len(earliestBait); width++ {
			if earliestBait[width] == unlimitedAim {
				continue
			}
			low := earliestBait[width] + 2*minPhase3 + baitToBallExtra
			w, ok := constrainedWindow(s, profile.BallLag, width, low, unlimitedAim)
			if ok && !seen[[2]int64{w.Aim, int64(w.Width)}] {
				candidates = append(candidates, w)
				seen[[2]int64{w.Aim, int64(w.Width)}] = true
			}
		}
		sort.Slice(candidates, func(i, j int) bool { return candidates[i].Aim < candidates[j].Aim })
		for _, cw := range candidates {
			cutoff := cw.Aim - 2*minPhase3 - baitToBallExtra
			for pi < len(fullPrefixes) && fullPrefixes[pi].bait.Aim <= cutoff {
				eligible = insertPrefix(eligible, fullPrefixes[pi])
				pi++
			}
			options := append([]prefix(nil), eligible...)
			// At most one natural Bait run crosses the legal middle boundary.
			// Recompute its largest usable windows rather than dropping it.
			boundary := sort.Search(len(bait), func(j int) bool { return bait[j].end >= cutoff+profile.BaitLag })
			if boundary < len(bait) && bait[boundary].start <= cutoff+profile.BaitLag {
				for _, bw := range baitCandidates(bait[boundary], profile.BaitLag, minimum, earliestText, cutoff) {
					if tw, ok := texts.bestBefore(bw.Aim - 2*minPhase2 - textToBaitExtra); ok {
						options = insertPrefix(options, prefix{text: tw, bait: bw})
					}
				}
			}
			for _, p := range options {
				if route, ok := routeFor([]Window{p.text, p.bait, cw}, clock); ok {
					collector.add(route)
				}
			}
		}
	}
	result.Routes = selectRoutes(collector.routes, req)
	result.Recommendation = recommendationCode()
	if len(result.Routes) == 0 {
		result.Recommendation = "no_complete_route_in_range"
	}
	return result, nil
}

func collectSpans(ctx context.Context, base uint32, req Request, mathInfo model.CatchMath, minimum int, progress func(Progress)) (text, bait, catches []span, scanned int64, err error) {
	threshold := mathInfo.FinalThreshold
	if req.Mode == model.BallOnly {
		threshold = mathInfo.BaseThreshold
	}
	needed := int64(2*minimum + 2)
	starts := [3]int64{-1, -1, -1}
	state := base
	if progress != nil {
		progress(Progress{Limit: req.SearchEnd})
	}
	for raw := int64(0); raw <= req.SearchEnd+3; raw++ {
		if raw&16383 == 0 {
			if e := ctx.Err(); e != nil {
				return text, bait, catches, scanned, e
			}
		}
		if raw <= req.SearchEnd {
			scanned = raw
			if progress != nil && raw&262143 == 0 {
				progress(Progress{Scanned: raw, Limit: req.SearchEnd})
			}
			if req.Mode == model.BaitRock {
				passes := [2]bool{int(model.High16(state))%100 >= mathInfo.TextFlee, int(model.High16(state))%100 >= mathInfo.BaitFlee}
				for k, pass := range passes {
					if pass {
						if starts[k] < 0 {
							starts[k] = raw
						}
					} else if starts[k] >= 0 {
						if raw-starts[k] >= needed {
							if k == 0 {
								text = append(text, span{starts[k], raw - 1})
							} else {
								bait = append(bait, span{starts[k], raw - 1})
							}
						}
						starts[k] = -1
					}
				}
			}
		}
		if int(model.High16(state)) < threshold {
			if starts[2] < 0 {
				starts[2] = raw
			}
		} else if starts[2] >= 0 {
			end := raw - 4
			if end > req.SearchEnd {
				end = req.SearchEnd
			}
			if end-starts[2]+1 >= needed {
				catches = append(catches, span{starts[2], end})
			}
			starts[2] = -1
		}
		state = model.Next(state)
	}
	for k := 0; k < 2; k++ {
		if starts[k] >= 0 && req.SearchEnd-starts[k]+1 >= needed {
			if k == 0 {
				text = append(text, span{starts[k], req.SearchEnd})
			} else {
				bait = append(bait, span{starts[k], req.SearchEnd})
			}
		}
	}
	if starts[2] >= 0 && req.SearchEnd-starts[2]+1 >= needed {
		catches = append(catches, span{starts[2], req.SearchEnd})
	}
	if progress != nil {
		progress(Progress{Scanned: req.SearchEnd, Limit: req.SearchEnd})
	}
	return
}

type textIndex struct {
	spans         []span
	windows, best []Window
	lag, earliest int64
	minimum       int
}

func newTextIndex(spans []span, lag int64, minimum int, earliest int64) textIndex {
	x := textIndex{spans: spans, lag: lag, minimum: minimum, earliest: earliest}
	for _, s := range spans {
		if w, ok := constrainedWindow(s, lag, minimum, earliest, unlimitedAim); ok {
			x.windows = append(x.windows, w)
			best := w
			if len(x.best) > 0 && betterText(x.best[len(x.best)-1], best) {
				best = x.best[len(x.best)-1]
			}
			x.best = append(x.best, best)
		}
	}
	return x
}

func betterText(a, b Window) bool { return a.Width > b.Width || a.Width == b.Width && a.Aim < b.Aim }

func (x textIndex) bestBefore(cutoff int64) (Window, bool) {
	index := sort.Search(len(x.windows), func(i int) bool { return x.windows[i].Aim > cutoff })
	var best Window
	ok := false
	if index > 0 {
		best = x.best[index-1]
		ok = true
	}
	boundary := sort.Search(len(x.spans), func(i int) bool { return x.spans[i].end >= cutoff+x.lag })
	if boundary < len(x.spans) && x.spans[boundary].start <= cutoff+x.lag {
		if w, yes := constrainedWindow(x.spans[boundary], x.lag, x.minimum, x.earliest, cutoff); yes && (!ok || betterText(w, best)) {
			best = w
			ok = true
		}
	}
	return best, ok
}

func earliestByWidth(spans []span, lag int64, minimum int, low int64) []int64 {
	maxWidth := 0
	for _, s := range spans {
		if w, ok := constrainedWindow(s, lag, minimum, low, unlimitedAim); ok && w.Width > maxWidth {
			maxWidth = w.Width
		}
	}
	out := make([]int64, maxWidth+1)
	for i := range out {
		out[i] = unlimitedAim
	}
	for _, s := range spans {
		for width := minimum; width <= maxWidth; width++ {
			if out[width] != unlimitedAim {
				continue
			}
			if aim, ok := earliestMiddle(s, lag, width, low); ok {
				out[width] = aim
			}
		}
	}
	return out
}

func baitCandidates(s span, lag int64, minimum int, earliestText []int64, upper int64) []Window {
	out := make([]Window, 0, 2)
	seen := make(map[[2]int64]bool)
	for width := minimum; width < len(earliestText); width++ {
		if earliestText[width] == unlimitedAim {
			continue
		}
		low := earliestText[width] + 2*minPhase2 + textToBaitExtra
		if low > upper {
			continue
		}
		if w, ok := constrainedWindow(s, lag, minimum, low, upper); ok {
			key := [2]int64{w.Aim, int64(w.Width)}
			if !seen[key] {
				out = append(out, w)
				seen[key] = true
			}
		}
	}
	return out
}

func earliestPrefixAims(bait []span, lag int64, minimum int, earliestText []int64) []int64 {
	out := make([]int64, len(earliestText))
	for i := range out {
		out[i] = unlimitedAim
	}
	for width := minimum; width < len(out); width++ {
		if earliestText[width] == unlimitedAim {
			continue
		}
		low := earliestText[width] + 2*minPhase2 + textToBaitExtra
		_, right := guardOffsets(width)
		first := sort.Search(len(bait), func(i int) bool { return bait[i].end >= low+lag+right })
		for _, s := range bait[first:] {
			if aim, ok := earliestMiddle(s, lag, width, low); ok {
				out[width] = aim
				break
			}
		}
	}
	return out
}

type prefix struct{ text, bait Window }

func insertPrefix(frontier []prefix, p prefix) []prefix {
	for _, old := range frontier {
		if old.text.Width >= p.text.Width && old.bait.Width >= p.bait.Width {
			return frontier
		}
	}
	kept := frontier[:0]
	for _, old := range frontier {
		if p.text.Width >= old.text.Width && p.bait.Width >= old.bait.Width {
			continue
		}
		kept = append(kept, old)
	}
	return append(kept, p)
}

// Earlier catch middles have no greater total time. A two-dimensional Fenwick
// maximum rejects routes already matched in all three widths by an earlier one.
type routeCollector struct {
	maxT, maxB int
	tree       []int
	routes     []Route
}

func newRouteCollector(t, b int) *routeCollector {
	return &routeCollector{maxT: t, maxB: b, tree: make([]int, (t+1)*(b+1))}
}

func (c *routeCollector) add(r Route) {
	t, b, ball := r.Windows[0].Width, r.Windows[1].Width, r.Windows[2].Width
	x, y := c.maxT-t+1, c.maxB-b+1
	best := 0
	for i := x; i > 0; i -= i & -i {
		for j := y; j > 0; j -= j & -j {
			if v := c.tree[i*(c.maxB+1)+j]; v > best {
				best = v
			}
		}
	}
	if best >= ball {
		return
	}
	for i := x; i <= c.maxT; i += i & -i {
		for j := y; j <= c.maxB; j += j & -j {
			at := i*(c.maxB+1) + j
			if c.tree[at] < ball {
				c.tree[at] = ball
			}
		}
	}
	c.routes = append(c.routes, r)
}

func recommendationCode() string {
	return "balanced_120_seconds_per_weakest_position"
}

func selectRoutes(routes []Route, req Request) []Route {
	if len(routes) == 0 {
		return nil
	}
	// Remove same-time candidates superseded by a wider candidate encountered
	// later in that catch run. Different-time dominance was rejected on insertion.
	kept := make([]Route, 0, len(routes))
	for i, r := range routes {
		if r.Weakest < AbsoluteMinimum {
			continue
		}
		dominated := false
		for j, other := range routes {
			if i == j || other.Total > r.Total {
				continue
			}
			all, strict := true, other.Total < r.Total
			for k, w := range r.Windows {
				if other.Windows[k].Width < w.Width {
					all = false
					break
				}
				if other.Windows[k].Width > w.Width {
					strict = true
				}
			}
			if all && strict {
				dominated = true
				break
			}
		}
		if !dominated {
			kept = append(kept, r)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool {
		a, b := kept[i], kept[j]
		sa, sb := float64(a.Weakest)*120-float64(a.Total)/59.6555, float64(b.Weakest)*120-float64(b.Total)/59.6555
		if sa != sb {
			return sa > sb
		}
		if a.Total != b.Total {
			return a.Total < b.Total
		}
		if a.Weakest != b.Weakest {
			return a.Weakest > b.Weakest
		}
		for k, w := range a.Windows {
			if w.Width != b.Windows[k].Width {
				return w.Width > b.Windows[k].Width
			}
		}
		return a.Windows[0].Aim < b.Windows[0].Aim
	})
	minimum := req.Minimum
	if minimum == 0 {
		minimum = AbsoluteMinimum
	}
	selected := make([]Route, 0, req.Results)
	seen := make(map[routeIdentity]bool)
	// First, best recommendation, then second best, then third best. No
	// faster/wider category overrides or minimum filter affects these rows.
	for _, r := range kept {
		if len(selected) >= RecommendationCount || len(selected) >= req.Results {
			break
		}
		key := identity(r)
		if seen[key] {
			continue
		}
		r.Recommended = true
		r.Alternative = ""
		selected = append(selected, r)
		seen[key] = true
	}
	// Further rows honor the selected minimum in EVERY phase while retaining
	// the same recommendation order and excluding already displayed routes.
	for _, r := range kept {
		if len(selected) >= req.Results {
			break
		}
		key := identity(r)
		if seen[key] || widthMinimum(r.Windows) < minimum {
			continue
		}
		r.Recommended = false
		r.Alternative = ""
		selected = append(selected, r)
		seen[key] = true
	}
	return selected
}

type routeIdentity struct {
	Count  int
	Phases [3]int
	Aims   [3]int64
	Widths [3]int
}

func identity(r Route) routeIdentity {
	key := routeIdentity{Count: len(r.Windows)}
	for i, w := range r.Windows {
		if i < 3 {
			key.Aims[i] = w.Aim
			key.Widths[i] = w.Width
		}
	}
	for i, p := range r.Phases {
		if i < 3 {
			key.Phases[i] = p
		}
	}
	return key
}
