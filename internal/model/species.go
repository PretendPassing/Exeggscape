package model

// Species data are the FRLG Safari base catch and escape rates. Spanish and
// Italian retain the English species names; their interface translations are
// independent of the names written by the game.
var safariSpecies = []Species{
	species(29, "Nidoran♀", "Nidoran♀", "ニドラン♀", "Nidoran♀", 235, 50, "land"),
	species(30, "Nidorina", "Nidorina", "ニドリーナ", "Nidorina", 120, 75, "land"),
	species(32, "Nidoran♂", "Nidoran♂", "ニドラン♂", "Nidoran♂", 235, 50, "land"),
	species(33, "Nidorino", "Nidorino", "ニドリーノ", "Nidorino", 120, 75, "land"),
	species(46, "Paras", "Paras", "パラス", "Paras", 190, 50, "land"),
	species(47, "Parasect", "Parasek", "パラセクト", "Parasect", 75, 75, "land"),
	species(48, "Venonat", "Bluzuk", "コンパン", "Mimitoss", 190, 50, "land"),
	species(49, "Venomoth", "Omot", "モルフォン", "Aéromite", 75, 75, "land"),
	species(54, "Psyduck", "Enton", "コダック", "Psykokwak", 190, 50, "both"),
	species(60, "Poliwag", "Quapsel", "ニョロモ", "Ptitard", 255, 50, "fishing"),
	species(79, "Slowpoke", "Flegmon", "ヤドン", "Ramoloss", 190, 50, "both"),
	species(84, "Doduo", "Dodu", "ドードー", "Doduo", 190, 50, "land"),
	species(102, "Exeggcute", "Owei", "タマタマ", "Noeunoeuf", 90, 75, "land"),
	species(111, "Rhyhorn", "Rihorn", "サイホーン", "Rhinocorne", 120, 75, "land"),
	species(113, "Chansey", "Chaneira", "ラッキー", "Leveinard", 30, 125, "land"),
	species(115, "Kangaskhan", "Kangama", "ガルーラ", "Kangourex", 45, 125, "land"),
	species(118, "Goldeen", "Goldini", "トサキント", "Poissirène", 225, 50, "fishing"),
	species(119, "Seaking", "Golking", "アズマオウ", "Poissoroy", 60, 75, "fishing"),
	species(123, "Scyther", "Sichlor", "ストライク", "Insécateur", 45, 125, "land"),
	species(127, "Pinsir", "Pinsir", "カイロス", "Scarabrute", 45, 125, "land"),
	species(128, "Tauros", "Tauros", "ケンタロス", "Tauros", 45, 125, "land"),
	species(129, "Magikarp", "Karpador", "コイキング", "Magicarpe", 255, 25, "fishing"),
	species(147, "Dratini", "Dratini", "ミニリュウ", "Minidraco", 45, 100, "fishing"),
	species(148, "Dragonair", "Dragonir", "ハクリュー", "Draco", 45, 125, "fishing"),
}

func species(dex int, en, de, ja, fr string, catch, flee int, availability string) Species {
	return Species{Dex: dex, Names: map[Language]string{
		English: en, German: de, Japanese: ja, Spanish: en, French: fr, Italian: en,
	}, CatchRate: catch, FleeRate: flee, Availability: availability}
}

func cloneSpecies(value Species) Species {
	names := make(map[Language]string, len(value.Names))
	for language, name := range value.Names {
		names[language] = name
	}
	value.Names = names
	return value
}

func SpeciesList() []Species {
	out := make([]Species, len(safariSpecies))
	for i, value := range safariSpecies {
		out[i] = cloneSpecies(value)
	}
	return out
}

func FindSpecies(dex int) (Species, bool) {
	for _, value := range safariSpecies {
		if value.Dex == dex {
			return cloneSpecies(value), true
		}
	}
	return Species{}, false
}

func (species Species) Name(language Language) string {
	if name := species.Names[language]; name != "" {
		return name
	}
	return species.Names[English]
}

func (species Species) Supports(method Method) bool {
	switch method {
	case SweetScent:
		return species.Availability == "land" || species.Availability == "both"
	case Fishing:
		return species.Availability == "fishing" || species.Availability == "both"
	default:
		return false
	}
}

func (species Species) DefaultMethod() Method {
	if species.Availability == "fishing" {
		return Fishing
	}
	return SweetScent
}
