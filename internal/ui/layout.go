package ui

import "math"

const (
	idAppLabel      = 101
	idGameLabel     = 102
	idSpeciesLabel  = 110
	idSeedLabel     = 111
	idPIDLabel      = 112
	idModeLabel     = 113
	idMethodLabel   = 114
	idLeadLabel     = 115
	idMinimumLabel  = 117
	idCountLabel    = 118
	idApp           = 201
	idGame          = 202
	idSpecies       = 210
	idSeed          = 211
	idPID           = 212
	idMode          = 213
	idMethod        = 214
	idLead          = 215
	idLeadLower     = 225
	idMinimum       = 217
	idCount         = 218
	idSearch        = 220
	idStatus        = 230
	idTitle         = 240
	idSubtitle      = 241
	idResultsTitle  = 242
	idSelectedTitle = 243
	idDetails       = 244
	idCredits       = 245
	idInstruction   = 246
	idInfoTitle     = 247
	idInfo          = 248
	idResults       = 250
	idCopy1         = 260
	idCopy2         = 261
	idCopy3         = 262
	idHelp          = 264
	idPreviousPage  = 265
	idPageRange     = 266
	idNextPage      = 267
	idWindow1       = 270
	idWindow2       = 271
	idWindow3       = 272
)

const (
	guideButtonWidth = 152
	creditWidth      = 212
	footerGap        = 12
	guideArea        = creditWidth + footerGap + guideButtonWidth
	closedFooter     = 49
)

type box struct{ X, Y, W, H int }
type point struct{ X, Y int32 }

var editFields = [...]int{idSeed, idPID, idMinimum, idCount}

func (b box) contains(x, y int) bool { return x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H }

type geometry struct {
	Controls                                               map[int]box
	Header, Target, Results, Selected, Footer, Info, Badge box
	Height                                                 int
}

// A move changes screen coordinates, never the layout inputs. Keep
// them separate from logical dimensions, which may be rounded at high DPI.
type viewportSize struct {
	width, height int32
	dpi           float64
}

func (v viewportSize) needsLayout(previous viewportSize, force bool) bool {
	return v.width > 0 && v.height > 0 && (force || v != previous)
}

// Keep the original RC5 form at its normal size whenever the monitor permits.
func fitViewport(width, height int, dpi float64) (float64, int, int) {
	scale := min(dpi, float64(width)/1040, float64(height)/940)
	return scale, int(math.Floor(float64(width)/scale + 1e-7)), int(math.Floor(float64(height)/scale + 1e-7))
}

// The height stays fixed on hover. The game frame sits beside the timer
// controls and the footer actions, so the two no longer need separate rows.
func openFooter(width int) int {
	switch {
	case width-40 < infoNarrow:
		return 253
	case width-40 < infoWide:
		return 218
	}
	return 182
}

func computeLayout(width, height int, infoCollapsed bool) geometry {
	footer := openFooter(width)
	if infoCollapsed {
		footer = closedFooter
	}
	return layoutAtFooter(width, height, footer)
}

func layoutAtFooter(width, height, footerH int) geometry {
	width = max(width, 570)
	const margin, gap = 20, 16
	inner := width - 2*margin
	wide := width >= 850
	g := geometry{Controls: make(map[int]box)}
	set := func(id, x, y, w, h int) { g.Controls[id] = box{x, y, w, h} }
	const labelRise, labelHeight, inputOffset = 4, 24, 26
	caption := func(id, x, y, w int) { set(id, x, y-labelRise, w, labelHeight) }
	field := func(label, id, x, y, w int) {
		caption(label, x, y, w)
		set(id, x, y+inputOffset, w, 30)
	}
	headerH, langY := 78, 12
	g.Badge = box{margin, 15, 48, 48}
	langW := 180
	langX := width - margin - 2*langW - gap
	brandW := langX - 90
	if width < 800 {
		headerH, langY = 144, 82
		langW, langX = (inner-gap)/2, margin
		brandW = width - margin - 81
	}
	g.Header = box{0, 0, width, headerH}
	set(idTitle, 80, 4, brandW, 46)
	set(idSubtitle, 81, 50, brandW, 23)
	field(idAppLabel, idApp, langX, langY, langW)
	field(idGameLabel, idGame, langX+langW+gap, langY, langW)

	row1, row2 := headerH+14, headerH+78
	searchW := min(196, max(184, inner/5))
	searchX := width - margin - searchW
	hexW := (inner - 2*gap) * 29 / 100
	seedW := max(186, hexW)
	speciesW := inner - 2*gap - hexW - seedW
	field(idSpeciesLabel, idSpecies, margin, row1, speciesW)
	field(idSeedLabel, idSeed, margin+speciesW+gap, row1, seedW)
	field(idPIDLabel, idPID, margin+speciesW+gap+seedW+gap, row1, hexW)

	// Leave a clear horizontal gap to Find routes even when the form reflows.
	leadW := min(540, searchX-margin-32)
	if width >= 980 {
		leadW = min(540, max(452, inner*42/100))
	}
	const choiceGap = 6
	choiceW := (leadW - choiceGap) / 2
	choiceH := 32
	if choiceW < 215 {
		choiceH = 46
	}
	caption(idLeadLabel, margin, row2, leadW)
	set(idLead, margin, row2+inputOffset, choiceW, choiceH)
	set(idLeadLower, margin+choiceW+choiceGap, row2+inputOffset, choiceW, choiceH)
	leadBottom := row2 + inputOffset + choiceH
	modeX, modeY := margin, leadBottom+12
	if width >= 980 {
		modeX, modeY = margin+leadW+gap, row2
	}
	modeSpace := width - margin - modeX
	modeW := (modeSpace - gap) / 2
	field(idModeLabel, idMode, modeX, modeY, modeW)
	field(idMethodLabel, idMethod, modeX+modeW+gap, modeY, modeSpace-modeW-gap)
	limitY := max(leadBottom, modeY+inputOffset+30) + 13
	limitW := min(210, (searchX-margin-2*gap)/2)
	field(idMinimumLabel, idMinimum, margin, limitY, limitW)
	field(idCountLabel, idCount, margin+limitW+gap, limitY, limitW)
	searchY := limitY + inputOffset
	set(idSearch, searchX, searchY, searchW, 30)
	statusX := margin + 2*(limitW+gap)
	statusY, statusW, statusH := limitY+4, searchX-statusX-gap, 52
	if statusW < 260 {
		statusX, statusY, statusW, statusH = margin, searchY+36, inner, 44
	}
	set(idStatus, statusX, statusY, statusW, statusH)
	targetY := headerH + 4
	g.Target = box{10, targetY, width - 20, max(searchY+30, statusY+statusH) + 8 - targetY}

	resultY := g.Target.Y + g.Target.H + 8
	listY := resultY + 29
	selectedH, detailH := 151, 24
	if width < 1200 {
		selectedH, detailH = 171, 44
	}
	if !wide {
		selectedH = 199
	}
	if width < 700 {
		selectedH, detailH = 220, 65
	}
	actionX := width - margin - guideButtonWidth
	creditX := actionX - footerGap - creditWidth
	infoW := inner
	bottomSpace := 8 + selectedH + 8 + footerH
	g.Height = max(height, listY+98+bottomSpace)
	footerY := g.Height - footerH
	g.Footer = box{0, footerY, width, footerH}
	g.Info = box{10, footerY, width - 20, footerH - 6}
	helpY := g.Info.Y + g.Info.H - 8 - 29
	set(idCredits, creditX, helpY+6, creditWidth, 20)
	set(idHelp, actionX, helpY, guideButtonWidth, 29)
	if footerH < openFooter(width) {
		// Slide the label and its body together. Clip the text against
		// the bottom edge, keeping the fixed footer actions unobstructed.
		remaining := openFooter(width) - footerH
		distance := openFooter(width) - closedFooter
		y := 5 + (remaining+distance/2)/distance
		titleH := 24 + (5*remaining+distance/2)/distance
		leftW := creditX - margin - footerGap
		set(idInfoTitle, margin, footerY+y, leftW, titleH)
		if footerH > closedFooter {
			bodyH := min(footerH-closedFooter, openFooter(width)-81)
			set(idInfo, margin, footerY+y+titleH+4, leftW, bodyH)
		}
	} else {
		titleW := infoW - phaseScreenWidth - 12
		if infoW >= infoWide {
			titleW -= guideArea + footerGap
		}
		set(idInfoTitle, margin, footerY+5, titleW, 24)
		set(idInfo, margin, footerY+33, infoW, helpY-5-(footerY+33))
	}

	selectedY := footerY - 8 - selectedH
	g.Selected = box{10, selectedY, width - 20, selectedH}
	set(idSelectedTitle, margin, selectedY+5, inner, 22)
	set(idDetails, margin, selectedY+30, inner, detailH)
	buttonY := selectedY + 30 + detailH + 2
	buttonH := 30
	if !wide {
		buttonH = 40
	}
	set(idCopy1, margin, buttonY, inner, buttonH)
	set(idWindow1, margin, buttonY+buttonH+2, inner, 23)
	instructionY := buttonY + buttonH + 27
	set(idInstruction, margin, instructionY, inner, selectedY+selectedH-instructionY-3)
	g.Results = box{10, resultY, width - 20, selectedY - 8 - resultY}
	set(idResultsTitle, margin, resultY+4, inner-318, 23)
	set(idPreviousPage, width-margin-294, resultY+2, 94, 25)
	set(idPageRange, width-margin-196, resultY+4, 98, 22)
	set(idNextPage, width-margin-94, resultY+2, 94, 25)
	set(idResults, margin, listY, inner, selectedY-8-listY)
	arrangePhaseButtons(&g, 3)
	return g
}

func arrangePhaseButtons(g *geometry, count int) {
	first, caption := g.Controls[idCopy1], g.Controls[idWindow1]
	inner := g.Controls[idDetails].W
	const gap = 16
	w := (inner - (count-1)*gap) / count
	for i := 0; i < 3; i++ {
		if i >= count {
			delete(g.Controls, idCopy1+i)
			delete(g.Controls, idWindow1+i)
			continue
		}
		x := first.X + i*(w+gap)
		actual := w
		if i == count-1 {
			actual = first.X + inner - x
		}
		g.Controls[idCopy1+i] = box{x, first.Y, actual, first.H}
		g.Controls[idWindow1+i] = box{x, caption.Y, actual, caption.H}
	}
}
