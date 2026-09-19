package core

// Species contains only values used by FRLG Safari catch/flee calculations.
type Species struct {
	Dex                   int
	English               string
	German                string
	CatchRate             int
	FleeRate              int
	EncounterAvailability EncounterAvailability
}

var speciesList = []Species{
	{29, "Nidoran♀", "Nidoran♀", 235, 50, EncounterSweetScentOnly},
	{30, "Nidorina", "Nidorina", 120, 75, EncounterSweetScentOnly},
	{32, "Nidoran♂", "Nidoran♂", 235, 50, EncounterSweetScentOnly},
	{33, "Nidorino", "Nidorino", 120, 75, EncounterSweetScentOnly},
	{46, "Paras", "Paras", 190, 50, EncounterSweetScentOnly},
	{47, "Parasect", "Parasek", 75, 75, EncounterSweetScentOnly},
	{48, "Venonat", "Bluzuk", 190, 50, EncounterSweetScentOnly},
	{49, "Venomoth", "Omot", 75, 75, EncounterSweetScentOnly},
	{54, "Psyduck", "Enton", 190, 50, EncounterSweetScentOrFishing},
	{60, "Poliwag", "Quapsel", 255, 50, EncounterFishingOnly},
	{79, "Slowpoke", "Flegmon", 190, 50, EncounterSweetScentOrFishing},
	{84, "Doduo", "Dodu", 190, 50, EncounterSweetScentOnly},
	{102, "Exeggcute", "Owei", 90, 75, EncounterSweetScentOnly},
	{111, "Rhyhorn", "Rihorn", 120, 75, EncounterSweetScentOnly},
	{113, "Chansey", "Chaneira", 30, 125, EncounterSweetScentOnly},
	{115, "Kangaskhan", "Kangama", 45, 125, EncounterSweetScentOnly},
	{118, "Goldeen", "Goldini", 225, 50, EncounterFishingOnly},
	{119, "Seaking", "Golking", 60, 75, EncounterFishingOnly},
	{123, "Scyther", "Sichlor", 45, 125, EncounterSweetScentOnly},
	{127, "Pinsir", "Pinsir", 45, 125, EncounterSweetScentOnly},
	{128, "Tauros", "Tauros", 45, 125, EncounterSweetScentOnly},
	{129, "Magikarp", "Karpador", 255, 25, EncounterFishingOnly},
	{147, "Dratini", "Dratini", 45, 100, EncounterFishingOnly},
	{148, "Dragonair", "Dragonir", 45, 125, EncounterFishingOnly},
}

func SpeciesList() []Species {
	out := make([]Species, len(speciesList))
	copy(out, speciesList)
	return out
}

func (s Species) Name(german bool) string {
	if german {
		return s.German
	}
	return s.English
}
