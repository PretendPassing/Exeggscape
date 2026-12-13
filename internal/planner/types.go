// Package planner builds continuous retail routes from complete guarded windows.
package planner

import "exeggscape/internal/model"

const DefaultSearchEnd int64 = 50_000_000
const AbsoluteMinimum = 6
const RecommendationCount = 3

type Request struct {
	SpeciesDex    int            `json:"species_dex"`
	EncounterSeed uint32         `json:"encounter_seed"`
	PID           uint32         `json:"pid"`
	GameLanguage  model.Language `json:"game_language"`
	Mode          model.Mode     `json:"mode"`
	Method        model.Method   `json:"method"`
	Lead          model.Lead     `json:"lead"`
	Minimum       int            `json:"minimum"` // Additional-route floor; first3 recommendations always use absolute6.
	SearchEnd     int64          `json:"search_end"`
	Results       int            `json:"results"` // Total rows: up to3 recommendations, then minimum-matching extras.
}

type Window struct {
	Start      int64 `json:"start"` // Full natural passing check-start run, inclusive.
	End        int64 `json:"end"`
	Aim        int64 `json:"aim"`         // Upper-middle BEFORE-A raw index, always even.
	Width      int   `json:"width"`       // Timing positions per parity, exterior guards reserved.
	GuardStart int64 `json:"guard_start"` // BEFORE-A indexes covered incl exterior guards.
	GuardEnd   int64 `json:"guard_end"`
	Lag        int64 `json:"lag"`
}

type Route struct {
	Phases      []int    `json:"phases"`
	Windows     []Window `json:"windows"` // Text/Bait/Ball, or just Ball.
	Total       int      `json:"total"`
	Weakest     int      `json:"weakest"`
	Recommended bool     `json:"recommended"`           // First up to3 unrestricted recommendations.
	Alternative string   `json:"alternative,omitempty"` // Reserved; results are recommendation-ranked.
}

type Result struct {
	Request              Request         `json:"request"`
	Encounter            model.Encounter `json:"encounter"`
	Profile              model.Profile   `json:"profile"`
	FirstPhaseAdjustment int             `json:"first_phase_adjustment"`
	Math                 model.CatchMath `json:"math"`
	Routes               []Route         `json:"routes"`
	Scanned              int64           `json:"scanned"`
	Complete             bool            `json:"complete"`
	Recommendation       string          `json:"recommendation"`
}

type Progress struct {
	Scanned int64
	Limit   int64
}
