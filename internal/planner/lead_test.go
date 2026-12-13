package planner

import (
	"context"
	"slices"
	"testing"

	"exeggscape/internal/model"
)

func TestFirstPhaseAgainstEncounterRecords(t *testing.T) {
	cases := []struct {
		name   string
		req    Request
		higher []int
		widths []int
	}{
		{"IT Seaking fishing ball", Request{SpeciesDex: 119, EncounterSeed: 0xC6259EC3, PID: 0x6AB5ED80, GameLanguage: model.Italian, Mode: model.BallOnly, Method: model.Fishing, SearchEnd: 3500}, []int{933}, []int{8}},
		{"IT Chansey Sweet Scent three phases", Request{SpeciesDex: 113, EncounterSeed: 0xC171B5BE, PID: 0xFF407871, GameLanguage: model.Italian, Mode: model.BaitRock, Method: model.SweetScent, SearchEnd: 12000}, []int{780, 680, 1809}, []int{10, 21, 8}},
		{"IT Dragonair fishing three phases", Request{SpeciesDex: 148, EncounterSeed: 0x78ED014E, PID: 0x782DFF18, GameLanguage: model.Italian, Mode: model.BaitRock, Method: model.Fishing, SearchEnd: 175000, Results: 12}, []int{75414, 873, 4789}, []int{7, 33, 8}},
		{"ES Nidoran Sweet Scent ball", Request{SpeciesDex: 29, EncounterSeed: 0x5DB1C7E4, PID: 0x02F8AE1C, GameLanguage: model.Spanish, Mode: model.BallOnly, Method: model.SweetScent, SearchEnd: 24000}, []int{10705}, []int{21}},
		// The retail report identifies the higher lead and the
		// encounter. The particular Dratini window here is a computed fixture.
		{"IT Dratini fishing ball", Request{SpeciesDex: 147, EncounterSeed: 0x7C321365, PID: 0xB4103324, GameLanguage: model.Italian, Mode: model.BallOnly, Method: model.Fishing, SearchEnd: 230000}, []int{112459}, []int{7}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var high []Window
			for _, lead := range []model.Lead{model.LeadHigher, model.LeadSameOrLower} {
				req := tc.req
				req.Lead = lead
				result, err := Search(context.Background(), req, nil)
				if err != nil {
					t.Fatal(err)
				}
				want := slices.Clone(tc.higher)
				offset := 0
				if req.Method == model.Fishing {
					offset = -44
				}
				if lead == model.LeadSameOrLower {
					want[0] += 6
					offset += 6
				}
				if result.FirstPhaseAdjustment != offset || result.Request.Lead != lead {
					t.Fatalf("incorrect first-phase metadata %+v", result.Request)
				}
				found := false
				for _, r := range result.Routes {
					if err := ValidateResultRoute(result, r); err != nil {
						t.Fatal(err)
					}
					if !slices.Equal(r.Phases, want) {
						continue
					}
					found = true
					widths := make([]int, len(r.Windows))
					for i, w := range r.Windows {
						widths[i] = w.Width
					}
					if !slices.Equal(widths, tc.widths) {
						t.Fatalf("windows %v, want %v", widths, tc.widths)
					}
					if lead == model.LeadHigher {
						high = slices.Clone(r.Windows)
					} else if !slices.Equal(high, r.Windows) {
						t.Fatal("lead changed the protected raw states of the reference route")
					}
				}
				if !found {
					t.Fatalf("%s: missing %v", lead, want)
				}
			}
		})
	}
}

func TestFirstInputBoundaryUsesTheSameClockAsTheRoute(t *testing.T) {
	for _, mode := range []model.Mode{model.BaitRock, model.BallOnly} {
		for _, method := range []model.Method{model.SweetScent, model.Fishing} {
			for _, lead := range []model.Lead{model.LeadHigher, model.LeadSameOrLower} {
				c, err := clockFor(mode, method, lead, 600)
				if err != nil {
					t.Fatal(err)
				}
				first := c.earliestAim()
				makeWindows := func(raw int64) []Window {
					w := []Window{{Aim: raw, Width: 6}}
					if mode == model.BaitRock {
						b := raw + 2*minPhase2 + textToBaitExtra
						w = append(w, Window{Aim: b, Width: 6}, Window{Aim: b + 2*minPhase3 + baitToBallExtra, Width: 6})
					}
					return w
				}
				if _, ok := routeFor(makeWindows(first), c); !ok {
					t.Fatal("first legal aim rejected", c)
				}
				if _, ok := routeFor(makeWindows(first-2), c); ok {
					t.Fatal("invalid earlier aim accepted", c)
				}
			}
		}
	}
	if _, err := clockFor(model.BallOnly, model.Fishing, "unrecognized", 4); err == nil {
		t.Fatal("invalid lead accepted")
	}
}
