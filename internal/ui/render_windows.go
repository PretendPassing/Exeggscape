//go:build windows

package ui

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"syscall"
	"unsafe"

	"exeggscape/internal/i18n"
	"exeggscape/internal/model"
)

func (a *app) t(key string) string { return i18n.Text(a.settings.AppLanguage, key) }
func (a *app) px(n int) int32      { return int32(math.Round(float64(n) * a.scale)) }

func (a *app) createResources() {
	a.brushCanvas, _, _ = pCreateSolidBrush.Call(color(7, 18, 12))
	a.brushPanel, _, _ = pCreateSolidBrush.Call(color(14, 31, 21))
	a.brushHeader, _, _ = pCreateSolidBrush.Call(color(27, 62, 39))
	a.brushEdit, _, _ = pCreateSolidBrush.Call(color(7, 18, 12))
	a.brushBorder, _, _ = pCreateSolidBrush.Call(color(50, 81, 56))
	a.brushExample, _, _ = pCreateSolidBrush.Call(color(168, 225, 147))
	a.brushLead, _, _ = pCreateSolidBrush.Call(color(45, 104, 67))
	pics := guidePictures()
	a.searcherPicture, a.targetPicture = pics.searcher, pics.target
	a.timerTabsPicture, a.timerPanelPicture = pics.tabs, pics.editor
	a.phasePictures = pics.phases
	a.replaceFonts()
	a.resizeBadge()
}

func (a *app) resizeBadge() {
	pixels, w, h := headerBadge(int(a.px(48)))
	a.badgePixels = pixels
	a.badgeInfo.Header = bitmapHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
}

func (a *app) replaceFonts() {
	old := a.fonts
	for i, spec := range [][2]int{{16, 400}, {13, 400}, {29, 700}, {17, 600}, {15, 400}, {14, 400}} {
		a.fonts[i], _, _ = pCreateFont.Call(uintptr(-a.px(spec[0])), 0, 0, 0, uintptr(spec[1]), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf("Segoe UI"))))
	}
	a.applyFonts()
	for _, f := range old {
		if f != 0 {
			pDeleteObject.Call(f)
		}
	}
}

func (a *app) applyFonts() {
	for id, w := range a.controls {
		font := a.fonts[0]
		switch id {
		case idTitle:
			font = a.fonts[2]
		case idResultsTitle, idSelectedTitle, idInfoTitle:
			font = a.fonts[3]
		case idSubtitle, idCredits, idInstruction, idWindow1, idWindow2, idWindow3:
			font = a.fonts[1]
		}
		send(w, wmSetFont, font, 0) // the batched layout repaints once
	}
}

func (a *app) freeResources() {
	for _, h := range append(a.fonts[:], a.brushCanvas, a.brushPanel, a.brushHeader, a.brushEdit, a.brushBorder, a.brushExample, a.brushLead) {
		if h != 0 {
			pDeleteObject.Call(h)
		}
	}
}

// Explicit changes such as switching catch mode still require layout
// even when the window has not changed size.
func (a *app) resize() { a.syncViewport(true) }

func (a *app) syncViewport(force bool) {
	if a.resizing || a.controls[idResults] == 0 {
		return
	}
	var r rect
	pGetClientRect.Call(a.window, uintptr(unsafe.Pointer(&r)))
	next := viewportSize{r.Right, r.Bottom, a.dpiScale}
	if !next.needsLayout(a.viewport, force) {
		return
	}
	a.viewport = next
	a.stopFold()
	a.resizing = true
	defer func() { a.resizing = false }()
	scale, width, height := fitViewport(int(r.Right), int(r.Bottom), a.dpiScale)
	if scale != a.scale {
		a.scale = scale
		a.replaceFonts()
		a.resizeBadge()
	}
	a.hintFonts = nil
	a.layout = computeLayout(width, height, a.infoCollapsed)
	a.fitTitle()
	if a.settings.Mode == model.BallOnly {
		arrangePhaseButtons(&a.layout, 1)
	}
	a.positionControls()
	if !a.infoCollapsed {
		a.lastInfo = ""
		a.setHint(a.infoKey)
	} else {
		setLabel(a.controls[idInfoTitle], a.t("info"))
	}
	a.renderRoutes()
	if !a.starting {
		// Let Windows combine rapid resize messages before painting.
		pRedrawWindow.Call(a.window, 0, 0, 0x0485) // INVALIDATE | ERASE | ALLCHILDREN | FRAME
	}
}

func (a *app) fitTitle() {
	// Win32 measures the selected title font at this monitor's actual DPI.
	dc, _, _ := pGetDC.Call(a.window)
	if dc == 0 {
		return
	}
	defer pReleaseDC.Call(a.window, dc)
	old, _, _ := pSelectObject.Call(dc, a.fonts[2])
	defer pSelectObject.Call(dc, old)
	var size point
	title := a.t("app_title")
	if ok, _, _ := pTextExtent.Call(dc, uintptr(unsafe.Pointer(utf(title))), uintptr(len([]rune(title))), uintptr(unsafe.Pointer(&size))); ok != 0 {
		b := a.layout.Controls[idTitle]
		b.H = max(b.H, int(float64(size.Y)/a.scale+1)+4)
		a.layout.Controls[idTitle] = b
		sub := a.layout.Controls[idSubtitle]
		sub.Y = max(sub.Y, b.Y+b.H)
		a.layout.Controls[idSubtitle] = sub
	}
}

func (a *app) positionControls() {
	ids := make([]int, 0, len(a.controls))
	for id := range a.controls {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	moves := make([]placement, 0, len(ids))
	example := a.hintExample()
	for _, id := range ids {
		b, ok := a.layout.Controls[id]
		if !ok {
			moves = append(moves, a.place(id, box{}, hideChild|noCopy|3)) // NOSIZE | NOMOVE
			continue
		}
		switch id {
		case idInfo:
			b = example.text
		case idInfoTitle:
			b = example.titleBox(b)
		case idApp, idGame, idSpecies, idMode, idMethod:
			b.H = 250
		}
		moves = append(moves, a.place(id, b, showChild|noCopy))
	}
	placeTogether(moves)
}

func (a *app) redrawAll() {
	// Parent-only invalidation cannot clear a child STATIC/list surface under
	// WS_CLIPCHILDREN. Erase and repaint all descendants after the final layout.
	pRedrawWindow.Call(a.window, 0, 0, 0x0585) // INVALIDATE|ERASE|ALLCHILDREN|UPDATENOW|FRAME
}

var (
	bufferedPaintInit   = uxtheme.NewProc("BufferedPaintInit")
	bufferedPaintUninit = uxtheme.NewProc("BufferedPaintUnInit")
	beginBufferedPaint  = uxtheme.NewProc("BeginBufferedPaint")
	endBufferedPaint    = uxtheme.NewProc("EndBufferedPaint")
)

func (a *app) paint(window uintptr) {
	var ps paintStruct
	a.beginningPaint = true
	dc, _, _ := pBeginPaint.Call(window, uintptr(unsafe.Pointer(&ps)))
	a.beginningPaint = false
	defer pEndPaint.Call(window, uintptr(unsafe.Pointer(&ps)))
	if ps.Paint.Right <= ps.Paint.Left || ps.Paint.Bottom <= ps.Paint.Top {
		return
	}
	// Composite the changing background and the reference pictures into
	// one frame. The list already has its own native double buffer.
	if a.buffered {
		var back uintptr
		buffer, _, _ := beginBufferedPaint.Call(dc, uintptr(unsafe.Pointer(&ps.Paint)), 0, 0, uintptr(unsafe.Pointer(&back)))
		if buffer != 0 {
			a.paintRegion(back, window, ps.Paint)
			endBufferedPaint.Call(buffer, 1)
			return
		}
	}
	a.paintRegion(dc, window, ps.Paint)
}

func (a *app) paintRegion(dc, window uintptr, dirty rect) {
	// The hover update is wholly inside the panel. Paint its background
	// and illustrations in a single buffered pass without drawing the
	// window header, badge, field outlines or unrelated panels.
	b := a.layout.Info
	if dirty.Right > dirty.Left && dirty.Left > a.px(b.X) && dirty.Top > a.px(b.Y) && dirty.Right < a.px(b.X+b.W) && dirty.Bottom < a.px(b.Y+b.H) {
		pFillRect.Call(dc, uintptr(unsafe.Pointer(&dirty)), a.brushPanel)
		a.paintHintExample(dc)
		return
	}
	if dirty.Right <= dirty.Left || dirty.Bottom <= dirty.Top {
		pGetClientRect.Call(window, uintptr(unsafe.Pointer(&dirty)))
	}
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&dirty)), a.brushCanvas)
	touches := func(b box) bool {
		return a.px(b.Y) < dirty.Bottom && a.px(b.Y+b.H) > dirty.Top &&
			a.px(b.X) < dirty.Right && a.px(b.X+b.W) > dirty.Left
	}
	fill := func(b box, brush uintptr) {
		r := rect{a.px(b.X), a.px(b.Y), a.px(b.X + b.W), a.px(b.Y + b.H)}
		pFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), brush)
	}
	if touches(a.layout.Header) {
		fill(a.layout.Header, a.brushHeader)
	}
	panel := func(b box) {
		if !touches(b) {
			return
		}
		fill(b, a.brushBorder)
		fill(box{b.X + 1, b.Y + 1, b.W - 2, b.H - 2}, a.brushPanel)
	}
	for _, b := range []box{a.layout.Target, a.layout.Results, a.layout.Selected} {
		panel(b)
	}
	if len(a.badgePixels) > 0 && touches(a.layout.Badge) {
		b := a.layout.Badge
		w, h := a.badgeInfo.Header.Width, -a.badgeInfo.Header.Height
		x := a.px(b.X) + (a.px(b.W)-w)/2
		y := a.px(b.Y) + (a.px(b.H)-h)/2
		pStretchDIBits.Call(dc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0,
			uintptr(a.badgeInfo.Header.Width), uintptr(-a.badgeInfo.Header.Height), uintptr(unsafe.Pointer(&a.badgePixels[0])), uintptr(unsafe.Pointer(&a.badgeInfo)), 0, 0x00CC0020)
	}
	panel(a.layout.Info)
	if touches(a.layout.Target) {
		a.paintEditFocus(dc)
	}
	if touches(a.layout.Info) {
		a.paintHintExample(dc)
	}
}

func (a *app) loadControls() {
	previous := a.suppress
	a.suppress = true
	defer func() { a.suppress = previous }()
	setText(a.window, a.t("app_title")+" 1.0")
	setText(a.controls[idTitle], a.t("app_title"))
	labels := map[int]string{idSubtitle: "app_subtitle", idAppLabel: "app_language", idGameLabel: "game_language", idSpeciesLabel: "species", idSeedLabel: "encounter_seed", idPIDLabel: "pid", idModeLabel: "mode", idMethodLabel: "encounter_method", idLeadLabel: "lead", idInfoTitle: "info", idMinimumLabel: "minimum", idCountLabel: "result_limit", idResultsTitle: "results", idSelectedTitle: "selected_route", idHelp: "help", idPreviousPage: "previous_page", idNextPage: "next_page"}
	for id, key := range labels {
		setText(a.controls[id], a.t(key))
	}
	setText(a.controls[idCredits], a.t("credits"))
	if a.searching {
		setText(a.controls[idSearch], a.t("cancel"))
	} else {
		setText(a.controls[idSearch], a.t("find"))
	}
	languageNames := []string{}
	appIndex, gameIndex := 0, 0
	for i, l := range model.Languages() {
		languageNames = append(languageNames, l.NativeName())
		if l == a.settings.AppLanguage {
			appIndex = i
		}
		if l == a.settings.GameLanguage {
			gameIndex = i
		}
	}
	addCombo(a.controls[idApp], languageNames, appIndex)
	addCombo(a.controls[idGame], languageNames, gameIndex)
	speciesNames := make([]string, len(a.species))
	speciesIndex := 0
	for i, s := range a.species {
		speciesNames[i] = fmt.Sprintf("#%03d  %s", s.Dex, s.Name(a.settings.AppLanguage))
		if s.Dex == a.settings.SpeciesDex {
			speciesIndex = i
		}
	}
	addCombo(a.controls[idSpecies], speciesNames, speciesIndex)
	modeIndex := 0
	if a.settings.Mode == model.BaitRock {
		modeIndex = 1
	}
	addCombo(a.controls[idMode], []string{catchModeName(a.settings.AppLanguage, model.BallOnly), catchModeName(a.settings.AppLanguage, model.BaitRock)}, modeIndex)
	a.populateMethods()
	setText(a.controls[idLead], a.t("lead_higher"))
	setText(a.controls[idLeadLower], a.t("lead_lower"))
	a.syncLeadButtons()
	a.lastInfo = ""
	a.hintFonts = nil
	if !a.starting {
		a.setHint(a.infoKey)
	}
	setText(a.controls[idSeed], a.settings.Seed)
	setText(a.controls[idPID], a.settings.PID)
	setText(a.controls[idCount], strconv.Itoa(a.settings.Results))
	setText(a.controls[idMinimum], strconv.Itoa(a.settings.Minimum))
	enable(a.controls[idMinimum], true)
	a.renderSelection()
}

func (a *app) populateMethods() {
	s, ok := model.FindSpecies(a.settings.SpeciesDex)
	if !ok {
		return
	}
	a.methods = nil
	names := []string{}
	selected := 0
	for _, method := range []model.Method{model.SweetScent, model.Fishing} {
		if s.Supports(method) {
			if method == a.settings.Method {
				selected = len(a.methods)
			}
			a.methods = append(a.methods, method)
			key := "sweet_scent"
			if method == model.Fishing {
				key = "fishing"
			}
			names = append(names, a.t(key))
		}
	}
	if !s.Supports(a.settings.Method) {
		a.settings.Method = s.DefaultMethod()
		for i, m := range a.methods {
			if m == a.settings.Method {
				selected = i
			}
		}
	}
	addCombo(a.controls[idMethod], names, selected)
	enable(a.controls[idMethod], len(names) > 1)
}

func (a *app) setStatus(s string) { setLabel(a.controls[idStatus], s) }

// The native control owns selection and keyboard focus. Keep existing
// columns and cells alive when a new page shares their contents.
type reportView struct {
	columns []string
	hints   []column
	widths  []int
	rows    [][]string
}

func (a *app) renderRoutes() {
	if a.controls[idResults] == 0 {
		return
	}
	previous := a.suppress
	a.suppress = true
	defer func() { a.suppress = previous }()
	list := a.controls[idResults]
	var client rect
	pGetClientRect.Call(list, uintptr(unsafe.Pointer(&client)))
	if client.Right <= 0 || a.layout.Controls[idResults].W == 0 {
		return
	}
	cols := resultColumns(a.settings, int(float64(client.Right)/a.scale))
	names := make([]string, len(cols))
	widths := make([]int, len(cols))
	dc, _, _ := pGetDC.Call(list)
	old, _, _ := pSelectObject.Call(dc, a.fonts[0])
	defer func() { pSelectObject.Call(dc, old); pReleaseDC.Call(list, dc) }()
	measure := func(value string) int {
		if value == "" {
			return 0
		}
		var size point
		u, _ := syscall.UTF16FromString(value)
		pTextExtent.Call(dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&size)))
		return int(size.X)
	}
	minWidths := make([]int, len(cols))
	for i, c := range cols {
		names[i] = c.name
		widths[i] = int(a.px(c.width))
		minWidths[i] = measure(c.name) + int(a.px(15))
	}
	minWidths[1] = max(minWidths[1], measure(a.t("recommended"))+int(a.px(13)))
	fitColumnWidths(widths, minWidths, int(client.Right)-1)
	cellsFor := func(i int) []string {
		cells := routeCells(a.settings, i, a.result.Routes[i])
		for j := 2; j < len(cells)-1; j++ {
			cells[j] = fitRouteTime(cells[j], widths[j]-int(a.px(14)), measure)
		}
		return cells
	}
	// Suppress intermediate paints only if a visible cell actually changes.
	const wmSetRedraw = 0x000b
	updating := false
	begin := func() {
		if !updating {
			send(list, wmSetRedraw, 0, 0)
			updating = true
		}
	}
	defer func() {
		if updating {
			send(list, wmSetRedraw, 1, 0)
			fitReportHeader(list)
			pRedrawWindow.Call(list, 0, 0, 0x0485)
		}
	}()
	view := &a.report
	view.hints = cols
	if !slices.Equal(names, view.columns) || !slices.Equal(widths, view.widths) {
		begin()
		if len(view.rows) > 0 {
			clearList(list)
			view.rows = nil
		}
		setListColumns(list, names, widths)
		view.columns, view.widths = names, widths
	}
	fitReportHeader(list)
	total := 0
	if a.result != nil {
		total = len(a.result.Routes)
	}
	a.pageStart, a.pageCapacity = 0, 0
	start, end := 0, 0
	if total > 0 {
		a.selected = max(0, min(a.selected, total-1))
		if len(view.rows) == 0 {
			// Read theme-specific row height from a real row. Reuse it.
			begin()
			row := cellsFor(0)
			setListRow(list, 0, row, true)
			view.rows = append(view.rows, row)
		}
		a.pageCapacity = a.rowsPerPage(list)
		start, end = routePage(total, a.pageCapacity, a.selected)
		a.pageStart = start
	}
	if len(view.rows) > end-start {
		begin()
		if end == start {
			clearList(list)
			view.rows = nil
		} else {
			for len(view.rows) > end-start {
				i := len(view.rows) - 1
				send(list, lvmFirst+8, uintptr(i), 0) // LVM_DELETEITEM
				view.rows = view.rows[:i]
			}
		}
	}
	for i := start; i < end; i++ {
		index := i - start
		row := cellsFor(i)
		insert := index == len(view.rows)
		if !insert && slices.Equal(row, view.rows[index]) {
			continue
		}
		begin()
		setListRow(list, index, row, insert)
		if insert {
			view.rows = append(view.rows, row)
		} else {
			view.rows[index] = row
		}
	}
	if total > 0 {
		selectListRow(list, a.selected-start)
		setLabel(a.controls[idPageRange], fmt.Sprintf("%d–%d / %d", start+1, end, total))
		enable(a.controls[idPreviousPage], start > 0)
		enable(a.controls[idNextPage], end < total)
	}
	show := uintptr(0) // SW_HIDE
	if a.pageCapacity > 0 && total > a.pageCapacity {
		show = 5
	}
	for _, id := range []int{idPreviousPage, idPageRange, idNextPage} {
		pShowWindow.Call(a.controls[id], show)
	}
	a.renderSelection()
}

func (a *app) renderSelection() {
	valid := a.result != nil && a.selected >= 0 && a.selected < len(a.result.Routes)
	s := a.settings
	for i, key := range phaseKeys(s.Mode) {
		button, caption := a.controls[idCopy1+i], a.controls[idWindow1+i]
		label := a.t("copy_" + key)
		if s.Mode == model.BaitRock {
			label = fmt.Sprintf("%d. %s", i+1, label)
		}
		window := ""
		if valid {
			r := a.result.Routes[a.selected]
			label += " · " + strconv.Itoa(r.Phases[i])
			window = widthCaption(s.AppLanguage, r.Windows[i].Width, a.layout.Controls[idWindow1+i].W < 230)
		}
		enable(button, valid)
		setLabel(button, label)
		setLabel(caption, window)
	}
	setLabel(a.controls[idDetails], a.t(anchorKey(s.Method)))
	setLabel(a.controls[idInstruction], a.t(sequenceKey(s.Mode)))
}

func (a *app) rowsPerPage(list uintptr) int {
	var area, header, item rect
	pGetClientRect.Call(list, uintptr(unsafe.Pointer(&area)))
	h := send(list, lvmFirst+31, 0, 0) // LVM_GETHEADER
	pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&header)))
	rowH := a.px(23)
	top := header.Bottom - header.Top
	if send(list, lvmFirst+14, 0, uintptr(unsafe.Pointer(&item))) != 0 && item.Bottom > item.Top {
		rowH = item.Bottom - item.Top
		top = max(top, item.Top)
	}
	// Paginate before shrinking the table so a scrollbar never flashes
	// during expansion of the Info View.
	if a.fold.active() && a.fold.to > a.layout.Footer.H {
		listHeight := a.layout.Controls[idResults].H
		remaining := a.fold.to - a.layout.Footer.H
		area.Bottom -= a.px(listHeight) - a.px(listHeight-remaining)
	}
	return max(1, int((area.Bottom-top)/max(1, rowH)))
}
