package model

import "fmt"

var languageOrder = [...]Language{English, German, Japanese, Spanish, French, Italian}

func Languages() []Language {
	return append([]Language(nil), languageOrder[:]...)
}

func (language Language) NativeName() string {
	switch language {
	case English:
		return "English"
	case German:
		return "Deutsch"
	case Japanese:
		return "日本語"
	case Spanish:
		return "Español"
	case French:
		return "Français"
	case Italian:
		return "Italiano"
	default:
		return string(language)
	}
}

// These are operational pre-A-to-check mappings measured and retail-validated
// with the dummy Chansey. Edition/revision describe the validation evidence,
// rather than claiming that every language/edition/revision pair was tested.
var profiles = [...]Profile{
	{Language: English, TextLag: 76, BaitLag: 763, BallLag: 69, ValidationEdition: "LeafGreen", ValidationRevision: "1"},
	{Language: German, TextLag: 76, BaitLag: 767, BallLag: 77, ValidationEdition: "FireRed"},
	{Language: Japanese, TextLag: 74, BaitLag: 721, BallLag: 63, JapaneseFlee: true, ValidationEdition: "FireRed", ValidationRevision: "1.0"},
	{Language: Spanish, TextLag: 76, BaitLag: 771, BallLag: 69, ValidationEdition: "LeafGreen"},
	{Language: French, TextLag: 76, BaitLag: 753, BallLag: 75, ValidationEdition: "FireRed"},
	{Language: Italian, TextLag: 76, BaitLag: 743, BallLag: 69, ValidationEdition: "LeafGreen"},
}

func Profiles() []Profile { return append([]Profile(nil), profiles[:]...) }

func ProfileFor(language Language) (Profile, error) {
	for _, profile := range profiles {
		if profile.Language == language {
			return profile, nil
		}
	}
	return Profile{}, fmt.Errorf("unsupported game language: %q", language)
}
