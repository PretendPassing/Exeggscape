package core

// EncounterMethod selects the encounter lead between the main manipulation
// input and the shared in-battle Safari catch route.
type EncounterMethod uint8

const (
	EncounterMethodSweetScent EncounterMethod = iota
	EncounterMethodFishing
)

func (m EncounterMethod) Valid() bool {
	return m == EncounterMethodSweetScent || m == EncounterMethodFishing
}

func (m EncounterMethod) Name(german bool) string {
	if m == EncounterMethodFishing {
		if german {
			return "Angeln"
		}
		return "Fishing"
	}
	if german {
		return "Lockduft"
	}
	return "Sweet Scent"
}

func (m EncounterMethod) LeadAdvances() float64 {
	if m == EncounterMethodFishing {
		return FRLGFishingLeadAdvances
	}
	return FRLGSweetScentLeadAdvances
}

// EncounterAvailability describes which encounter methods can produce a
// species inside the FRLG Safari Zone encounter tables.
type EncounterAvailability uint8

const (
	EncounterSweetScentOnly EncounterAvailability = iota
	EncounterFishingOnly
	EncounterSweetScentOrFishing
)

func (s Species) SupportsEncounterMethod(method EncounterMethod) bool {
	switch s.EncounterAvailability {
	case EncounterFishingOnly:
		return method == EncounterMethodFishing
	case EncounterSweetScentOrFishing:
		return method.Valid()
	default:
		return method == EncounterMethodSweetScent
	}
}

func (s Species) DefaultEncounterMethod() EncounterMethod {
	if s.EncounterAvailability == EncounterFishingOnly {
		return EncounterMethodFishing
	}
	return EncounterMethodSweetScent
}

func (s Species) HasEncounterMethodChoice() bool {
	return s.EncounterAvailability == EncounterSweetScentOrFishing
}
