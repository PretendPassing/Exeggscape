package core

// SafariRules selects the regional FRLG Safari flee behavior. Catch-factor
// changes from Bait and Rock are identical in both rule sets.
type SafariRules uint8

const (
	SafariRulesInternational SafariRules = iota
	SafariRulesJapanese
)

func (r SafariRules) Valid() bool {
	return r == SafariRulesInternational || r == SafariRulesJapanese
}

func (r SafariRules) Name(german bool) string {
	switch r {
	case SafariRulesJapanese:
		if german {
			return "Japanische FRLG-Regeln"
		}
		return "Japanese FRLG rules"
	default:
		if german {
			return "Internationale FRLG-Regeln"
		}
		return "International FRLG rules"
	}
}

// FleePercentAfterBait returns the flee threshold used by the Stage 2 safe
// window. International FRLG applies the eating modifier. Japanese FRLG has
// the original bug where Bait and Rock change catch factors but never flee
// factors, so Stage 2 keeps the species' base flee percentage.
func (r SafariRules) FleePercentAfterBait(mathInfo CatchMath) int {
	if r == SafariRulesJapanese {
		return mathInfo.BaseFleePercent
	}
	return mathInfo.BaitFleePercent
}
