// Package model contains the game data and deterministic Generation III rules.
package model

type Language string

const (
	English  Language = "en"
	German   Language = "de"
	Japanese Language = "ja"
	Spanish  Language = "es"
	French   Language = "fr"
	Italian  Language = "it"
)

type Mode string

const (
	BallOnly Mode = "ball"
	BaitRock Mode = "bait-rock"
)

type Method string

const (
	SweetScent Method = "sweet-scent"
	Fishing    Method = "fishing"
)

// Lead is the level of the first conscious, non-Egg party member relative to the target.
type Lead string

const (
	LeadHigher      Lead = "higher"
	LeadSameOrLower Lead = "same-or-lower"
)

type Species struct {
	Dex          int                 `json:"dex"`
	Names        map[Language]string `json:"names"`
	CatchRate    int                 `json:"catch_rate"`
	FleeRate     int                 `json:"flee_rate"`
	Availability string              `json:"availability"` // land, fishing, both
}

type Profile struct {
	Language           Language `json:"language"`
	TextLag            int64    `json:"text_lag"`
	BaitLag            int64    `json:"bait_lag"`
	BallLag            int64    `json:"ball_lag"`
	JapaneseFlee       bool     `json:"japanese_flee"`
	ValidationEdition  string   `json:"validation_edition"`
	ValidationRevision string   `json:"validation_revision,omitempty"`
}

type Encounter struct {
	EncounterSeed   uint32 `json:"encounter_seed"`
	BaseSeed        uint32 `json:"base_seed"`
	PID             uint32 `json:"pid"`
	NatureIndex     int    `json:"nature_index"`
	PIDRolls        int    `json:"pid_rolls"`
	GenerationCalls int    `json:"generation_calls"`
	SlotRoll        int    `json:"slot_roll"`
	LevelRoll       int    `json:"level_roll"`
}

type CatchMath struct {
	BaseFactor     int `json:"base_factor"`
	BaitFactor     int `json:"bait_factor"`
	FinalFactor    int `json:"final_factor"`
	BaseThreshold  int `json:"base_threshold"`
	BaitThreshold  int `json:"bait_threshold"`
	FinalThreshold int `json:"final_threshold"`
	TextFlee       int `json:"text_flee"`
	BaitFlee       int `json:"bait_flee"`
}
