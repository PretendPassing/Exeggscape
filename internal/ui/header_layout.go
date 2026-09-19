package ui

// headerControls is deliberately platform-neutral so overlap regressions can
// be unit-tested without needing a Windows desktop.
type headerControls struct {
	BaitLeft, BaitRight                   int32
	LanguageLabelLeft, LanguageLabelRight int32
	LanguageComboLeft, LanguageComboRight int32
	ControlTop, ControlBottom             int32
	LanguageDropdownBottom, SubtitleRight int32
}

func computeHeaderControls(clientRight int32, scale float64) headerControls {
	px := func(v int32) int32 { return int32(float64(v)*scale + 0.5) }
	margin := px(20)
	comboW := px(160)
	controlTop := px(43)
	controlBottom := controlTop + px(33)
	comboRight := clientRight - margin
	comboLeft := comboRight - comboW
	labelRight := comboLeft - px(12)
	labelLeft := labelRight - px(82)
	baitRight := labelLeft - px(22)
	baitLeft := baitRight - px(158)
	subtitleRight := px(690)
	if limit := baitLeft - px(14); limit < subtitleRight {
		subtitleRight = limit
	}
	return headerControls{
		BaitLeft: baitLeft, BaitRight: baitRight,
		LanguageLabelLeft: labelLeft, LanguageLabelRight: labelRight,
		LanguageComboLeft: comboLeft, LanguageComboRight: comboRight,
		ControlTop: controlTop, ControlBottom: controlBottom,
		LanguageDropdownBottom: controlTop + px(92),
		SubtitleRight:          subtitleRight,
	}
}
