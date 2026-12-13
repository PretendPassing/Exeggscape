package planner

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"exeggscape/internal/model"
)

func TestGuardedWindowAgainstExhaustiveGeometry(t *testing.T) {
	for lag := int64(0); lag < 6; lag++ {
		for start := int64(0); start < 13; start++ {
			for length := int64(14); length <= 32; length++ {
				end := start + length - 1
				for lower := int64(0); lower < 25; lower += 4 {
					for upper := lower; upper < 45; upper += 7 {
						maxWidth := 0
						for aim := lower; aim <= upper; aim++ {
							if aim&1 != 0 {
								continue
							}
							for k := 6; k < 20; k++ {
								lo, hi := guardOffsets(k)
								if aim+lo >= 0 && aim+lo+lag >= start && aim+hi+lag <= end && k > maxWidth {
									maxWidth = k
								}
							}
						}
						got, ok := constrainedWindow(span{start, end}, lag, 6, lower, upper)
						if ok != (maxWidth >= 6) || ok && got.Width != maxWidth {
							t.Fatalf("lag%d span%d..%d bounds%d..%d got%+v,%t max%d", lag, start, end, lower, upper, got, ok, maxWidth)
						}
					}
				}
			}
		}
	}
}

func TestSpansAgainstIndependentBooleanScan(t *testing.T) {
	const end int64 = 12000
	base := uint32(0x5707C576)
	values := make([]uint32, end+4)
	s := base
	for i := range values {
		values[i] = s
		s = model.Next(s)
	}
	mathInfo := model.CatchMath{TextFlee: 20, BaitFlee: 10, FinalThreshold: 56000}
	req := Request{Mode: model.BaitRock, SearchEnd: end}
	a, b, c, scanned, err := collectSpans(context.Background(), base, req, mathInfo, 6, nil)
	if err != nil || scanned != end {
		t.Fatal(scanned, err)
	}
	checks := []func(int64) bool{
		func(i int64) bool { return int(values[i]>>16)%100 >= 20 },
		func(i int64) bool { return int(values[i]>>16)%100 >= 10 },
		func(i int64) bool {
			for j := int64(0); j < 4; j++ {
				if int(values[i+j]>>16) >= 56000 {
					return false
				}
			}
			return true
		},
	}
	for stage, test := range checks {
		var want []span
		start := int64(-1)
		for i := int64(0); i <= end+1; i++ {
			pass := i <= end && test(i)
			if pass {
				if start < 0 {
					start = i
				}
			} else if start >= 0 {
				if i-start >= 14 {
					want = append(want, span{start, i - 1})
				}
				start = -1
			}
		}
		got := [][]span{a, b, c}[stage]
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("stage%d spans mismatch\ngot%v\nwant%v", stage, got, want)
		}
	}
}

func TestSearchAllSixProfilesReturnsValidatedContinuousRoutes(t *testing.T) {
	for _, language := range model.Languages() {
		t.Run(string(language), func(t *testing.T) {
			req := Request{SpeciesDex: 113, EncounterSeed: 0x1BBD67B1, PID: 0x6ECAE9F8, GameLanguage: language, Mode: model.BaitRock, Method: model.SweetScent, Minimum: 7, SearchEnd: 250000, Results: 5}
			result, err := Search(context.Background(), req, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !result.Complete || result.Scanned != req.SearchEnd || len(result.Routes) == 0 {
				t.Fatalf("incomplete or no routes: %+v", result)
			}
			for index, route := range result.Routes {
				if err := ValidateResultRoute(result, route); err != nil {
					t.Fatalf("route%+v: %v", route, err)
				}
				if index < 3 && !route.Recommended || index >= 3 && route.Recommended {
					t.Fatal("recommendation partition lost", index, route)
				}
				for _, w := range route.Windows {
					if w.Width < 6 || !route.Recommended && w.Width < 7 {
						t.Fatal("phase minimum lost", index, route)
					}
				}
			}
			for i := 1; i < len(result.Routes); i++ {
				previous, current := result.Routes[i-1], result.Routes[i]
				priorScore := 120*float64(previous.Weakest) - float64(previous.Total)/59.6555
				currentScore := 120*float64(current.Weakest) - float64(current.Total)/59.6555
				if currentScore > priorScore {
					t.Fatal("explicit minimum7 changed recommendation order", result.Routes)
				}
			}
			if result.Recommendation != "balanced_120_seconds_per_weakest_position" {
				t.Fatal("minimum7 selected another ranking mode", result.Recommendation)
			}
			if len(result.Routes) > 0 && !result.Routes[0].Recommended {
				t.Fatal("missing recommendation")
			}
		})
	}
}

func TestSearchCancellationAndInvalidRequests(t *testing.T) {
	req := Request{SpeciesDex: 113, EncounterSeed: 0x1BBD67B1, PID: 0x6ECAE9F8, GameLanguage: model.German, Mode: model.BaitRock, Method: model.SweetScent, Minimum: 7, SearchEnd: 50000000, Results: 5}
	ctx, cancel := context.WithCancel(context.Background())
	result, err := Search(ctx, req, func(p Progress) {
		if p.Scanned >= 262144 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || result.Complete {
		t.Fatalf("cancel result=%+v err%v", result, err)
	}
	for _, change := range []func(*Request){func(r *Request) { r.Minimum = 5 }, func(r *Request) { r.Minimum = 1001 }, func(r *Request) { r.Results = 101 }, func(r *Request) { r.SearchEnd = 1 << 32 }, func(r *Request) { r.SearchEnd = -1 }, func(r *Request) { r.Method = model.Fishing }, func(r *Request) { r.PID = 0 }} {
		bad := req
		change(&bad)
		if _, err := Search(context.Background(), bad, nil); err == nil {
			t.Fatalf("invalid request accepted: %+v", bad)
		}
	}
}

func TestDefaultMinimumAndFullWidths(t *testing.T) {
	req := Request{SpeciesDex: 113, EncounterSeed: 0x1BBD67B1, PID: 0x6ECAE9F8, GameLanguage: model.German, Mode: model.BaitRock, Method: model.SweetScent, SearchEnd: 250000, Results: 10}
	r, err := Search(context.Background(), req, nil)
	if err != nil || len(r.Routes) == 0 {
		t.Fatal(err, len(r.Routes))
	}
	freeWidth := false
	for _, route := range r.Routes {
		if err := ValidateResultRoute(r, route); err != nil {
			t.Fatal(err)
		}
		for _, w := range route.Windows {
			if w.Width > 6 {
				freeWidth = true
			}
		}
	}
	if !freeWidth {
		t.Fatal("route capped all phase widths at floor")
	}
	if r.Request.Minimum != 6 {
		t.Fatal("default minimum is not6", r.Request.Minimum)
	}
	firstThree := append([]Route(nil), r.Routes[:3]...)
	req.Minimum = 1000
	r, err = Search(context.Background(), req, nil)
	if err != nil || len(r.Routes) != 3 || !r.Complete {
		t.Fatalf("minimum1000 should filter only additional rows: result%+v err%v", r, err)
	}
	for _, route := range r.Routes {
		if !route.Recommended {
			t.Fatal("route below additional minimum lacks recommendation status", route)
		}
		if err := ValidateResultRoute(r, route); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(firstThree, r.Routes) {
		t.Fatal("chosen additional minimum changed top3recommendations", firstThree, r.Routes)
	}
	additional := r.Routes[0]
	additional.Recommended = false
	if err := ValidateResultRoute(r, additional); err == nil {
		t.Fatal("additional-route minimum was not enforced")
	}
}

func TestTextIndexBoundaryPreservesUsablePartOfNaturalRun(t *testing.T) {
	x := newTextIndex([]span{{100, 141}, {200, 219}}, 0, 6, 0)
	w, ok := x.bestBefore(112)
	if !ok || w.Aim > 112 || w.Width < 6 {
		t.Fatalf("boundary part discarded %+v %t", w, ok)
	}
	if w.Start != 100 || w.End != 141 {
		t.Fatal("natural range hidden", w)
	}
	for k := w.Width + 1; k < 30; k++ {
		lo, hi := guardOffsets(k)
		if w.Aim+lo >= w.Start && w.Aim+hi <= w.End {
			t.Fatal("free width was truncated", w, k)
		}
	}
}

func TestTextPrefixQueriesAgainstEveryFeasibleRawMiddle(t *testing.T) {
	spans := []span{{9, 39}, {49, 91}, {102, 121}, {131, 172}, {181, 205}}
	x := newTextIndex(spans, 5, 6, 12)
	for cutoff := int64(0); cutoff < 220; cutoff++ {
		best := 0
		for _, s := range spans {
			for aim := int64(12); aim <= cutoff; aim += 2 {
				for k := 6; k < 30; k++ {
					lo, hi := guardOffsets(k)
					if aim+lo >= 0 && aim+lo+5 >= s.start && aim+hi+5 <= s.end && k > best {
						best = k
					}
				}
			}
		}
		w, ok := x.bestBefore(cutoff)
		if ok != (best >= 6) || ok && w.Width != best {
			t.Fatalf("cutoff%d got%+v,%t wantWidth%d", cutoff, w, ok, best)
		}
	}
}

func TestRecommendationsAreStrictlyRankedWithoutReservedSlots(t *testing.T) {
	mk := func(total, width int) Route {
		return Route{Total: total, Weakest: width, Windows: []Window{{Width: width}}}
	}
	// The absolute fastest and widest possibilities must not be injected into
	// the list ahead of the second and third best recommendations.
	routes := []Route{mk(50, 6), mk(100, 9), mk(110, 10), mk(130, 11), mk(150, 12), mk(900000, 20)}
	out := selectRoutes(routes, Request{Results: 3})
	if len(out) != 3 || out[0].Total != 150 || out[1].Total != 130 || out[2].Total != 110 {
		t.Fatalf("recommendations not in strict utility order: %+v", out)
	}
	for _, r := range out {
		if !r.Recommended || r.Alternative != "" {
			t.Fatal("unexpected reserved-category classification", out)
		}
	}
}

func TestThreeRecommendationsThenMinimumMatchingExtras(t *testing.T) {
	mk := func(total, width int) Route {
		return Route{Total: total, Weakest: width, Windows: []Window{{Aim: int64(total), Width: width}}}
	}
	// Narrow but prompt recommendations remain visible even with a large
	// additional-route minimum. The following matches keep their utility rank.
	routes := []Route{mk(50, 6), mk(10000, 7), mk(20000, 8), mk(30000, 9), mk(40000, 10), mk(50000, 11), mk(60000, 12)}
	out := selectRoutes(routes, Request{Minimum: 10, Results: 5})
	if len(out) != 5 {
		t.Fatal("expected3recommendationsand2matches", out)
	}
	if out[0].Total != 50 || out[1].Total != 10000 || out[2].Total != 20000 || out[3].Total != 40000 || out[4].Total != 50000 {
		t.Fatal("incorrect recommendation/minimum partition", out)
	}
	for i, r := range out {
		if r.Recommended != (i < 3) || i >= 3 && r.Weakest < 10 {
			t.Fatal("incorrect recommendation flag or additional minimum", i, r)
		}
	}
	// Duplicate input candidates cannot occupy both a recommendation and an
	// additional slot, or consume two of the first three recommendation rows.
	routes = append(routes, routes[0], routes[1])
	out = selectRoutes(routes, Request{Minimum: 7, Results: 5})
	seen := map[routeIdentity]bool{}
	for _, r := range out {
		key := identity(r)
		if seen[key] {
			t.Fatal("duplicate selected route", out)
		}
		seen[key] = true
	}
	for count := 1; count <= 2; count++ {
		out = selectRoutes(routes, Request{Minimum: 1000, Results: count})
		if len(out) != count {
			t.Fatal("short result limit lost recommendations", count, out)
		}
	}
}

func BenchmarkChanseyFiftyMillion(b *testing.B) {
	req := Request{SpeciesDex: 113, EncounterSeed: 0x1BBD67B1, PID: 0x6ECAE9F8, GameLanguage: model.German, Mode: model.BaitRock, Method: model.SweetScent, Minimum: 7, SearchEnd: 50000000, Results: 5}
	for i := 0; i < b.N; i++ {
		r, err := Search(context.Background(), req, nil)
		if err != nil || len(r.Routes) == 0 {
			b.Fatal(err)
		}
	}
}

func BenchmarkNidorinoFiftyMillion(b *testing.B) {
	req := Request{SpeciesDex: 33, EncounterSeed: 0xA58A0FBF, PID: 0x6937DA48, GameLanguage: model.German, Mode: model.BaitRock, Method: model.SweetScent, Minimum: 7, SearchEnd: 50000000, Results: 5}
	for i := 0; i < b.N; i++ {
		r, err := Search(context.Background(), req, nil)
		if err != nil || len(r.Routes) == 0 {
			b.Fatal(err)
		}
	}
}
