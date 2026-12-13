package ui

import (
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"sync"
)

//go:embed assets/tenlines-searcher.jpg
var tenLinesSearcherJPEG []byte

//go:embed assets/tenlines-target-seed.jpg
var tenLinesTargetJPEG []byte

//go:embed assets/eontimer-tabs.png
var timerTabsPNG []byte

//go:embed assets/eontimer-phase.png
var timerPhasePNG []byte

const (
	timerTabsWidth, timerTabsHeight   = 340, 26
	timerPanelWidth, timerPanelHeight = 332, 104
	infoNarrow                        = 700
	infoWide                          = 940
)

// The two screenshots show the same Exeggcute in Ten Lines.
var (
	searcherRow  = image.Rect(0, 0, 365, 90)
	seedColumn   = image.Rect(0, 0, 89, 90)
	pidColumn    = image.Rect(278, 0, 365, 90)
	initialField = image.Rect(0, 0, 155, 74)
)

type hintExample struct {
	text, row, target, highlight box
	timerTabs, timerPanel        box
	game                         box
	crop                         image.Rectangle
}

func illustratedHint(key string) bool { return key == "info_seed" || key == "info_pid" }

// Text keeps its native accessible control. The examples occupy the remaining
// space beside it or beneath it. Narrow windows crop the neighbouring columns
// before reducing the size of the requested value.
func arrangeHintExample(b box, key string) hintExample {
	e := hintExample{text: b}
	if b.W <= 0 || b.H <= 0 {
		return e
	}
	phase := illustratedPhase(key)
	if phase != "" || timerHint(key) || key == "info_ball" || key == "info_bait" {
		const gap = 14
		top := b.Y - 28
		right := b.X + b.W
		if b.W >= infoWide {
			// Keep both screenshots at native size, with the common editor
			// centered directly above the footer actions in every mode.
			mid := right - guideArea/2
			e.timerTabs = box{mid - timerTabsWidth/2, top, timerTabsWidth, timerTabsHeight}
			e.timerPanel = box{mid - timerPanelWidth/2, top + timerTabsHeight + 3, timerPanelWidth, timerPanelHeight}
			right -= guideArea
			if phase != "" {
				e.game = box{right - footerGap - phaseScreenWidth, top + 3, phaseScreenWidth, phaseScreenHeight}
				right = e.game.X
			}
			e.text = box{b.X, b.Y - 2, right - footerGap - b.X, b.H + 39}
			return e
		}
		if phase != "" {
			e.game = box{right - phaseScreenWidth, top, phaseScreenWidth, phaseScreenHeight}
			right = e.game.X - gap
		}
		available := right - b.X
		// Group both tab names above the one phase editor used in both versions.
		w := min(398, available*43/100)
		tabW := min(w, timerTabsWidth)
		tabH := tabW * timerTabsHeight / timerTabsWidth
		x := right - w
		e.timerTabs = box{x, top, tabW, tabH}
		e.timerPanel = box{x, top + tabH + 6, w, w * timerPanelHeight / timerPanelWidth}
		e.text.W = x - gap - b.X
		e.text.Y -= 2
		e.text.H += 2
		if e.text.W <= b.W-guideButtonWidth-creditWidth-2*footerGap {
			e.text.H += 37
		}
		return e
	}
	if !illustratedHint(key) {
		return e
	}
	seed := key == "info_seed"
	col := pidColumn
	if seed {
		col = seedColumn
	}
	const gap = 12
	stacked := b.W < 650
	available := b.W
	if !stacked {
		available -= 388 // leave a readable column for the localized directions
	}
	e.crop = searcherRow
	if seed {
		available -= initialField.Dx() + gap
	}
	if available < searcherRow.Dx() {
		e.crop = col
	}
	scale := 100
	if stacked && b.H < 190 {
		scale = 83
	}
	size := func(n int) int { return (n*scale + 50) / 100 }
	width := size(e.crop.Dx())
	if seed {
		width += gap + size(initialField.Dx())
	}
	x, y := b.X+b.W-width, b.Y
	if stacked {
		x, y = b.X, b.Y+b.H-size(searcherRow.Dy())
		e.text.H = y - b.Y - 6
	} else {
		e.text.W = x - b.X - gap
	}
	e.row = box{x, y, size(e.crop.Dx()), size(e.crop.Dy())}
	e.highlight = box{x + size(col.Min.X-e.crop.Min.X), y, size(col.Dx()), e.row.H}
	if seed {
		e.target = box{x + e.row.W + gap, y, size(initialField.Dx()), size(initialField.Dy())}
	}
	return e
}

// Keep the clickable heading clear of the adjacent reference images.
func (e hintExample) titleBox(title box) box {
	if e.timerTabs.W > 0 && e.timerTabs.Y < title.Y+title.H {
		title.W = min(title.W, e.timerTabs.X-title.X-8)
	}
	return title
}

type guideBitmap struct {
	width, height int
	pixels        []byte // 32-bit top-down BGRX for Win32
}

func readGuideBitmap(data []byte) (guideBitmap, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return guideBitmap{}, err
	}
	b := img.Bounds()
	// Decode into one contiguous buffer rather than allocating an
	// interface value for every pixel. Win32 expects blue first.
	rgba := image.NewRGBA(b)
	draw.Draw(rgba, b, img, b.Min, draw.Src)
	pixels := rgba.Pix
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+2], pixels[i+3] = pixels[i+2], pixels[i], 0
	}
	return guideBitmap{b.Dx(), b.Dy(), pixels}, nil
}

type pictureSet struct {
	searcher, target, tabs, editor guideBitmap
	phases                         map[string]guideBitmap
}

// Only immutable pixel data is prepared off the UI thread. All window
// handles, GDI objects and drawing stay on the owning thread.
var guidePictures = sync.OnceValue(func() pictureSet {
	var p pictureSet
	p.searcher, _ = readGuideBitmap(tenLinesSearcherJPEG)
	p.target, _ = readGuideBitmap(tenLinesTargetJPEG)
	p.tabs, _ = readGuideBitmap(timerTabsPNG)
	p.editor, _ = readGuideBitmap(timerPhasePNG)
	p.phases = loadPhasePictures()
	return p
})

// Native text controls paint their own contents. Only changes to the
// exposed edges or the actual illustrations need a parent repaint.
func hintDamage(old hintExample, oldKey string, next hintExample, newKey string) box {
	var dirty box
	add := func(b box) {
		if b.W <= 0 || b.H <= 0 {
			return
		}
		if dirty.W == 0 {
			dirty = b
			return
		}
		x, y := min(dirty.X, b.X), min(dirty.Y, b.Y)
		dirty = box{x, y, max(dirty.X+dirty.W, b.X+b.W) - x, max(dirty.Y+dirty.H, b.Y+b.H) - y}
	}
	if old.text != next.text {
		add(old.text)
	}
	if old.timerTabs != next.timerTabs || old.timerPanel != next.timerPanel {
		add(old.timerTabs)
		add(old.timerPanel)
		add(next.timerTabs)
		add(next.timerPanel)
	}
	if old.game != next.game || illustratedPhase(oldKey) != illustratedPhase(newKey) {
		add(old.game)
		add(next.game)
	}
	if old.row != next.row || old.crop != next.crop || old.highlight != next.highlight || old.target != next.target {
		add(old.row)
		add(old.target)
		add(next.row)
		add(next.target)
	}
	return dirty
}
