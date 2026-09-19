//go:build windows

package ui

import (
	"bytes"
	_ "embed"
	"exeggscape/internal/core"
	"fmt"
	"image/color"
	"image/png"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

//go:embed assets/exeggcute_badge_v06.png
var badgePNG []byte

const (
	idSpeciesCombo    = 1001
	idSeedEdit        = 1002
	idPIDEdit         = 1003
	idFind            = 1004
	idAdvanced        = 1005
	idSearchEnd       = 1007
	idMinSafe         = 1008
	idResultCount     = 1009
	idLanguage        = 1010
	idBaitToggle      = 1011
	idResults         = 1012
	idCopyResult      = 1013
	idCopyP1          = 1014
	idCopyP2          = 1015
	idCopyP3          = 1016
	idRulesCombo      = 1017
	idEncounterMethod = 1018
)

const (
	bgColor       = uint32(0x000D1511) // RGB 17,21,13-ish after COLORREF ordering helpers are used below
	panelColor    = uint32(0x00101D17)
	headerColor   = uint32(0x001D402A)
	borderColor   = uint32(0x003B5D49)
	textColor     = uint32(0x00F0F1E7)
	mutedColor    = uint32(0x00C3CDBE)
	accentColor   = uint32(0x0074D055)
	accentLight   = uint32(0x009BE060)
	rowColor      = uint32(0x0035512C)
	rowAltColor   = uint32(0x002D4827)
	selectedColor = uint32(0x00B76B0A)
	editColor     = uint32(0x0007100B)
)

var (
	activeApp       *App
	wndProcCallback uintptr
)

type nmListView struct {
	Hdr      nmhdr
	IItem    int32
	ISubItem int32
	NewState uint32
	OldState uint32
	Changed  uint32
	Action   point
	LParam   uintptr
}

type fontSet struct {
	Normal  uintptr
	Small   uintptr
	Heading uintptr
	Title   uintptr
	Bold    uintptr
}

type controlSet struct {
	SpeciesCombo   uintptr
	SeedEdit       uintptr
	PIDEdit        uintptr
	FindButton     uintptr
	AdvancedButton uintptr
	SearchEnd      uintptr
	MinSafe        uintptr
	ResultCount    uintptr
	LanguageCombo  uintptr
	BaitToggle     uintptr
	RulesCombo     uintptr
	EncounterCombo uintptr
	Results        uintptr
	CopyResult     uintptr
	CopyP1         uintptr
	CopyP2         uintptr
	CopyP3         uintptr
}

type layoutState struct {
	Client   rect
	Header   rect
	Target   rect
	Results  rect
	Selected rect
	Footer   rect
	Scale    float64
}

type searchResult struct {
	Normal   []core.CatchCluster
	Bait     []core.BaitRockRoute
	BaitMode bool
	Rules    core.SafariRules
	Method   core.EncounterMethod
	Token    uint64
	Err      error
}

type App struct {
	hwnd        uintptr
	instance    uintptr
	controls    controlSet
	fonts       fontSet
	brushBG     uintptr
	brushPanel  uintptr
	brushEdit   uintptr
	brushHeader uintptr
	brushBorder uintptr
	brushAccent uintptr
	badgeBitmap uintptr
	badgeIcon   uintptr
	badgeW      int32
	badgeH      int32

	species          []core.Species
	german           bool
	baitMode         bool
	rules            core.SafariRules
	encounterMethod  core.EncounterMethod
	advanced         bool
	searching        bool
	verified         bool
	encounter        core.EncounterInfo
	methodLikelihood core.MethodLikelihood
	status           string
	selected         int
	normalResults    []core.CatchCluster
	baitResults      []core.BaitRockRoute
	layout           layoutState

	pendingMu   sync.Mutex
	pending     *searchResult
	searchToken uint64
}

func Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Per-monitor-v2 DPI awareness. Failing on an older Windows build is harmless.
	pSetProcessDpiAwarenessContext.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4

	icc := initCommonControlsEx{Size: uint32(unsafe.Sizeof(initCommonControlsEx{})), ICC: iccListViewClasses}
	pInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))

	instance, _, _ := pGetModuleHandleW.Call(0)
	if instance == 0 {
		return fmt.Errorf("GetModuleHandleW failed")
	}

	app := &App{instance: instance, species: core.SpeciesList(), rules: core.SafariRulesInternational, selected: -1}
	activeApp = app
	defer func() { activeApp = nil }()

	if err := app.registerAndCreateWindow(); err != nil {
		return err
	}
	defer app.destroyResources()

	app.createControls()
	app.applyLanguage(false)
	app.setDefaults()
	app.layoutControls()
	app.tryVerify()

	// The window is not shown until every child is created and positioned. This
	// deliberately avoids the startup bounce/glitch of the old wrapper builds.
	pShowWindow.Call(app.hwnd, swShow)
	pUpdateWindow.Call(app.hwnd)

	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func (a *App) registerAndCreateWindow() error {
	wndProcCallback = syscall.NewCallback(mainWndProc)
	className := utf16Ptr("ExeggscapeSourceAppV086")
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	defaultIcon, _, _ := pLoadIconW.Call(0, idiApplication)
	wc := wndClassEx{
		Size:       uint32(unsafe.Sizeof(wndClassEx{})),
		Style:      0x0002 | 0x0001 | 0x0020, // redraw + own DC
		WndProc:    wndProcCallback,
		Instance:   a.instance,
		Icon:       defaultIcon,
		Cursor:     cursor,
		Background: 0,
		ClassName:  className,
		SmallIcon:  defaultIcon,
	}
	atom, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return fmt.Errorf("RegisterClassExW failed")
	}

	title := utf16Ptr("Exeggscape 0.8.6 Alpha — FRLG Safari Catch Planner")
	hwnd, _, _ := pCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsOverlappedWindow|wsClipChildren,
		100, 70, 1180, 890,
		0, 0, a.instance, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW failed")
	}
	a.hwnd = hwnd

	var dark int32 = 1
	pDwmSetWindowAttribute.Call(hwnd, dwmwaUseImmersiveDarkMode, uintptr(unsafe.Pointer(&dark)), unsafe.Sizeof(dark))

	a.initResources()
	if a.badgeIcon != 0 {
		sendMessage(hwnd, wmSetIcon, iconBig, a.badgeIcon)
		sendMessage(hwnd, wmSetIcon, iconSmall, a.badgeIcon)
	}
	return nil
}

func (a *App) initResources() {
	a.brushBG = colorBrush(rgb(7, 17, 13))
	a.brushPanel = colorBrush(rgb(15, 29, 23))
	a.brushEdit = colorBrush(rgb(4, 12, 9))
	a.brushHeader = colorBrush(rgb(29, 64, 42))
	a.brushBorder = colorBrush(rgb(59, 93, 73))
	a.brushAccent = colorBrush(rgb(116, 208, 85))

	dpi := uint32(96)
	if v, _, _ := pGetDpiForWindow.Call(a.hwnd); v != 0 {
		dpi = uint32(v)
	}
	a.fonts.Normal = createFont(dpi, 11, 400, "Segoe UI")
	a.fonts.Small = createFont(dpi, 9, 400, "Segoe UI")
	a.fonts.Heading = createFont(dpi, 14, 600, "Segoe UI")
	a.fonts.Title = createFont(dpi, 24, 600, "Segoe UI")
	a.fonts.Bold = createFont(dpi, 11, 600, "Segoe UI")

	a.badgeBitmap, a.badgeIcon, a.badgeW, a.badgeH = createBadgeBitmapAndIcon()
}

func createFont(dpi uint32, points int, weight int, face string) uintptr {
	height := -int32(float64(points) * float64(dpi) / 72.0)
	name := utf16Ptr(face)
	h, _, _ := pCreateFontW.Call(
		uintptr(height), 0, 0, 0, uintptr(weight),
		0, 0, 0, defaultCharset, 0, 0, cleartypeQuality, ffDontCare,
		uintptr(unsafe.Pointer(name)),
	)
	return h
}

func createBadgeBitmapAndIcon() (uintptr, uintptr, int32, int32) {
	img, err := png.Decode(bytes.NewReader(badgePNG))
	if err != nil {
		return 0, 0, 0, 0
	}
	b := img.Bounds()
	w, h := int32(b.Dx()), int32(b.Dy())
	bmi := bitmapInfo{Header: bitmapInfoHeader{
		Size: uint32(unsafe.Sizeof(bitmapInfoHeader{})), Width: w, Height: -h,
		Planes: 1, BitCount: 32, Compression: biRGB,
	}}
	var bits uintptr
	hbmp, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbmp == 0 || bits == 0 {
		return 0, 0, 0, 0
	}
	buf := unsafe.Slice((*byte)(unsafe.Pointer(bits)), int(w*h*4))
	for y := int32(0); y < h; y++ {
		for x := int32(0); x < w; x++ {
			c := color.NRGBAModel.Convert(img.At(b.Min.X+int(x), b.Min.Y+int(y))).(color.NRGBA)
			a := uint16(c.A)
			i := int((y*w + x) * 4)
			// AlphaBlend requires premultiplied BGRA. The same 32-bit bitmap also
			// gives Windows a real alpha-bearing title/taskbar icon.
			buf[i+0] = byte(uint16(c.B) * a / 255)
			buf[i+1] = byte(uint16(c.G) * a / 255)
			buf[i+2] = byte(uint16(c.R) * a / 255)
			buf[i+3] = c.A
		}
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	info := iconInfo{IsIcon: 1, Mask: mask, Color: hbmp}
	hicon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&info)))
	if mask != 0 {
		pDeleteObject.Call(mask)
	}
	return hbmp, hicon, w, h
}

func (a *App) destroyResources() {
	for _, h := range []uintptr{a.fonts.Normal, a.fonts.Small, a.fonts.Heading, a.fonts.Title, a.fonts.Bold,
		a.brushBG, a.brushPanel, a.brushEdit, a.brushHeader, a.brushBorder, a.brushAccent, a.badgeBitmap} {
		if h != 0 {
			pDeleteObject.Call(h)
		}
	}
	if a.badgeIcon != 0 {
		pDestroyIcon.Call(a.badgeIcon)
	}
}

func (a *App) createControls() {
	a.controls.LanguageCombo = a.createControl(0, "COMBOBOX", "", wsChild|wsTabStop|cbsDropDownList|cbsOwnerDrawFixed|cbsHasStrings, idLanguage)
	a.controls.BaitToggle = a.createControl(0, "BUTTON", "Bait + Rock", wsChild|wsTabStop|bsOwnerDraw, idBaitToggle)
	// This is a normal source-owned toggle, not a native white checkbox and not
	// an overlay. The click handler flips a.baitMode exactly once per BN_CLICKED.
	a.controls.SpeciesCombo = a.createControl(0, "COMBOBOX", "", wsChild|wsTabStop|cbsDropDownList|cbsOwnerDrawFixed|cbsHasStrings|wsVScroll, idSpeciesCombo)
	a.controls.SeedEdit = a.createControl(wsExClientEdge, "EDIT", "", wsChild|wsTabStop|esAutoHScroll|esUppercase, idSeedEdit)
	a.controls.PIDEdit = a.createControl(wsExClientEdge, "EDIT", "", wsChild|wsTabStop|esAutoHScroll|esUppercase, idPIDEdit)
	a.controls.FindButton = a.createControl(0, "BUTTON", "Find catch clusters", wsChild|wsTabStop|bsOwnerDraw, idFind)
	a.controls.AdvancedButton = a.createControl(0, "BUTTON", "Advanced options  ▾", wsChild|wsTabStop|bsOwnerDraw, idAdvanced)
	a.controls.SearchEnd = a.createControl(wsExClientEdge, "EDIT", "5000000", wsChild|wsTabStop|esAutoHScroll|esNumber, idSearchEnd)
	a.controls.MinSafe = a.createControl(wsExClientEdge, "EDIT", "12", wsChild|wsTabStop|esAutoHScroll|esNumber, idMinSafe)
	a.controls.ResultCount = a.createControl(wsExClientEdge, "EDIT", "5", wsChild|wsTabStop|esAutoHScroll|esNumber, idResultCount)
	a.controls.RulesCombo = a.createControl(0, "COMBOBOX", "", wsChild|wsTabStop|cbsDropDownList|cbsOwnerDrawFixed|cbsHasStrings, idRulesCombo)
	a.controls.EncounterCombo = a.createControl(0, "COMBOBOX", "", wsChild|wsTabStop|cbsDropDownList|cbsOwnerDrawFixed|cbsHasStrings, idEncounterMethod)
	a.controls.Results = a.createControl(wsExClientEdge, "SysListView32", "", wsChild|wsTabStop|lvsReport|lvsSingleSel|lvsShowSelAlways, idResults)
	a.controls.CopyResult = a.createControl(0, "BUTTON", "Copy result", wsChild|wsTabStop|bsOwnerDraw, idCopyResult)
	a.controls.CopyP1 = a.createControl(0, "BUTTON", "Copy Phase 1", wsChild|wsTabStop|bsOwnerDraw, idCopyP1)
	a.controls.CopyP2 = a.createControl(0, "BUTTON", "Copy Phase 2", wsChild|wsTabStop|bsOwnerDraw, idCopyP2)
	a.controls.CopyP3 = a.createControl(0, "BUTTON", "Copy Phase 3", wsChild|wsTabStop|bsOwnerDraw, idCopyP3)

	for _, h := range a.allControls() {
		if h != 0 {
			sendMessage(h, wmSetFont, a.fonts.Normal, 1)
		}
	}
	for _, h := range []uintptr{a.controls.SeedEdit, a.controls.PIDEdit} {
		sendMessage(h, emSetLimitText, 8, 0)
	}
	sendMessage(a.controls.SearchEnd, emSetLimitText, 10, 0)
	for _, h := range []uintptr{a.controls.MinSafe, a.controls.ResultCount} {
		sendMessage(h, emSetLimitText, 4, 0)
	}
	for _, h := range []uintptr{a.controls.LanguageCombo, a.controls.SpeciesCombo, a.controls.RulesCombo, a.controls.EncounterCombo} {
		sendMessage(h, cbSetItemHeight, ^uintptr(0), 27)
		sendMessage(h, cbSetItemHeight, 0, 27)
	}
	// The old rewrite sized each combo to only one row. Windows therefore had
	// effectively no dropdown area, so the mouse wheel merely cycled values.
	// Ask Windows to show the complete language list and the full 24-species
	// picker when possible; the OS clips to the work area if necessary.
	sendMessage(a.controls.LanguageCombo, cbSetMinVisible, 2, 0)
	sendMessage(a.controls.SpeciesCombo, cbSetMinVisible, uintptr(len(a.species)), 0)
	sendMessage(a.controls.RulesCombo, cbSetMinVisible, 2, 0)
	sendMessage(a.controls.EncounterCombo, cbSetMinVisible, 2, 0)

	sendMessage(a.controls.Results, lvmSetExtendedStyle, 0, lvsExFullRowSelect|lvsExDoubleBuffer)
	sendMessage(a.controls.Results, lvmSetBkColor, 0, uintptr(rgb(15, 29, 23)))
	sendMessage(a.controls.Results, lvmSetTextBkColor, 0, uintptr(rgb(15, 29, 23)))
	sendMessage(a.controls.Results, lvmSetTextColor, 0, uintptr(rgb(235, 241, 231)))
	pSetWindowTheme.Call(a.controls.Results, uintptr(unsafe.Pointer(utf16Ptr("Explorer"))), 0)

	a.showAdvanced(false)
	showWindow(a.controls.RulesCombo, false)
	a.updateCopyButtons()
}

func (a *App) allControls() []uintptr {
	c := a.controls
	return []uintptr{c.SpeciesCombo, c.SeedEdit, c.PIDEdit, c.FindButton, c.AdvancedButton,
		c.SearchEnd, c.MinSafe, c.ResultCount, c.LanguageCombo, c.BaitToggle, c.RulesCombo, c.EncounterCombo,
		c.Results, c.CopyResult, c.CopyP1, c.CopyP2, c.CopyP3}
}

func (a *App) createControl(exStyle uintptr, class, text string, style uintptr, id uintptr) uintptr {
	cl := utf16Ptr(class)
	tx := utf16Ptr(text)
	h, _, _ := pCreateWindowExW.Call(exStyle, uintptr(unsafe.Pointer(cl)), uintptr(unsafe.Pointer(tx)),
		style|wsVisible, 0, 0, 10, 10, a.hwnd, id, a.instance, 0)
	return h
}

func (a *App) setDefaults() {
	sendMessage(a.controls.SpeciesCombo, cbSetCurSel, 3, 0) // Nidorino
	setText(a.controls.SeedEdit, "A58A0FBF")
	setText(a.controls.PIDEdit, "6937DA48")
	setText(a.controls.SearchEnd, "5000000")
	setText(a.controls.MinSafe, "12")
	setText(a.controls.ResultCount, "5")
	a.rules = core.SafariRulesInternational
	sendMessage(a.controls.RulesCombo, cbSetCurSel, uintptr(a.rules), 0)
	a.refreshEncounterMethodControl(false)
}

func (a *App) applyLanguage(german bool) {
	a.german = german
	selectedSpecies := int(sendMessage(a.controls.SpeciesCombo, cbGetCurSel, 0, 0))
	if selectedSpecies < 0 || selectedSpecies >= len(a.species) {
		selectedSpecies = 3
	}

	sendMessage(a.controls.LanguageCombo, cbResetContent, 0, 0)
	comboAdd(a.controls.LanguageCombo, "English")
	comboAdd(a.controls.LanguageCombo, "Deutsch")
	if german {
		sendMessage(a.controls.LanguageCombo, cbSetCurSel, 1, 0)
	} else {
		sendMessage(a.controls.LanguageCombo, cbSetCurSel, 0, 0)
	}

	sendMessage(a.controls.SpeciesCombo, cbResetContent, 0, 0)
	for _, s := range a.species {
		comboAdd(a.controls.SpeciesCombo, fmt.Sprintf("#%03d  %s", s.Dex, s.Name(german)))
	}
	sendMessage(a.controls.SpeciesCombo, cbSetCurSel, uintptr(selectedSpecies), 0)
	a.refreshEncounterMethodControl(true)

	sendMessage(a.controls.RulesCombo, cbResetContent, 0, 0)
	comboAdd(a.controls.RulesCombo, a.tr("Rules: International FRLG", "Regeln: Internationales FRLG"))
	comboAdd(a.controls.RulesCombo, a.tr("Rules: Japanese FRLG", "Regeln: Japanisches FRLG"))
	sendMessage(a.controls.RulesCombo, cbSetCurSel, uintptr(a.rules), 0)

	if german {
		setText(a.controls.BaitToggle, "Köder + Stein")
	} else {
		setText(a.controls.BaitToggle, "Bait + Rock")
	}
	a.updateLocalizedControls()
	a.configureResultColumns()
	a.fillResults()
	a.tryVerify()
	invalidate(a.hwnd)
}

func (a *App) updateLocalizedControls() {
	if a.german {
		if a.baitMode {
			setText(a.controls.FindButton, "Beste Routen suchen")
		} else {
			setText(a.controls.FindButton, "Catch-Cluster suchen")
		}
		if a.advanced {
			setText(a.controls.AdvancedButton, "Erweiterte Optionen ausblenden  ▴")
		} else {
			setText(a.controls.AdvancedButton, "Erweiterte Optionen  ▾")
		}
		setText(a.controls.CopyResult, "EonTimer-Advance kopieren")
		setText(a.controls.CopyP1, "Phase 1 kopieren")
		setText(a.controls.CopyP2, "Phase 2 kopieren")
		setText(a.controls.CopyP3, "Phase 3 kopieren")
	} else {
		if a.baitMode {
			setText(a.controls.FindButton, "Find best routes")
		} else {
			setText(a.controls.FindButton, "Find catch clusters")
		}
		if a.advanced {
			setText(a.controls.AdvancedButton, "Hide advanced options  ▴")
		} else {
			setText(a.controls.AdvancedButton, "Advanced options  ▾")
		}
		setText(a.controls.CopyResult, "Copy EonTimer advance")
		setText(a.controls.CopyP1, "Copy Phase 1")
		setText(a.controls.CopyP2, "Copy Phase 2")
		setText(a.controls.CopyP3, "Copy Phase 3")
	}
	a.updateCopyButtonNumbers()
}

func comboAdd(hwnd uintptr, text string) {
	u := utf16Slice(text)
	sendMessage(hwnd, cbAddString, 0, uintptr(unsafe.Pointer(&u[0])))
}

func (a *App) selectedSpeciesIndex() int {
	i := int(sendMessage(a.controls.SpeciesCombo, cbGetCurSel, 0, 0))
	if i < 0 || i >= len(a.species) {
		return 0
	}
	return i
}

func (a *App) selectedSpecies() core.Species {
	return a.species[a.selectedSpeciesIndex()]
}

func (a *App) refreshEncounterMethodControl(preserve bool) {
	sp := a.selectedSpecies()
	method := a.encounterMethod
	if !preserve || !sp.SupportsEncounterMethod(method) {
		method = sp.DefaultEncounterMethod()
	}
	a.encounterMethod = method

	sendMessage(a.controls.EncounterCombo, cbResetContent, 0, 0)
	if sp.HasEncounterMethodChoice() {
		comboAdd(a.controls.EncounterCombo, a.tr("Encounter: Sweet Scent / Surf", "Encounter: Lockduft / Surfen"))
		comboAdd(a.controls.EncounterCombo, a.tr("Encounter: Fishing", "Encounter: Angeln"))
		sendMessage(a.controls.EncounterCombo, cbSetCurSel, uintptr(method), 0)
		pEnableWindow.Call(a.controls.EncounterCombo, 1)
		return
	}
	comboAdd(a.controls.EncounterCombo, fmt.Sprintf(a.tr("Encounter: %s (automatic)", "Encounter: %s (automatisch)"), method.Name(a.german)))
	sendMessage(a.controls.EncounterCombo, cbSetCurSel, 0, 0)
	pEnableWindow.Call(a.controls.EncounterCombo, 0)
}

func (a *App) setEncounterMethod(method core.EncounterMethod) {
	sp := a.selectedSpecies()
	if !method.Valid() || !sp.SupportsEncounterMethod(method) || a.encounterMethod == method {
		return
	}
	a.encounterMethod = method
	if a.searching {
		a.searchToken++
	}
	a.clearResults()
	if a.verified {
		a.status = fmt.Sprintf(a.tr("Encounter method: %s. Ready to search.", "Encounter-Methode: %s. Bereit zur Suche."), method.Name(a.german))
	}
	invalidate(a.hwnd)
}

func (a *App) tryVerify() {
	seedText := strings.TrimSpace(getText(a.controls.SeedEdit))
	pidText := strings.TrimSpace(getText(a.controls.PIDEdit))
	if len(seedText) != 8 || len(pidText) != 8 {
		a.verified = false
		if a.german {
			a.status = "Encounter-Seed und PID mit je 8 Hex-Ziffern eingeben."
		} else {
			a.status = "Enter an 8-digit Encounter Seed and PID."
		}
		invalidate(a.hwnd)
		return
	}
	seed, err := core.ParseHex32(seedText)
	if err != nil {
		a.verified = false
		a.status = err.Error()
		invalidate(a.hwnd)
		return
	}
	pid, err := core.ParseHex32(pidText)
	if err != nil {
		a.verified = false
		a.status = err.Error()
		invalidate(a.hwnd)
		return
	}
	info, err := core.VerifyEncounter(seed, pid)
	if err != nil {
		a.verified = false
		if a.german {
			a.status = "Seed/PID stimmen nicht überein: " + err.Error()
		} else {
			a.status = "Seed/PID mismatch: " + err.Error()
		}
		invalidate(a.hwnd)
		return
	}
	a.verified = true
	a.encounter = info
	a.methodLikelihood = core.MethodLikelihoodForRolls(info.PIDRolls)
	if a.german {
		a.status = fmt.Sprintf("Ziel bestätigt • %s. Catch-Cluster können gesucht werden.", a.encounterMethod.Name(true))
	} else {
		a.status = fmt.Sprintf("Target verified • %s. Ready to find catch clusters.", a.encounterMethod.Name(false))
	}
	invalidate(a.hwnd)
}

func (a *App) parseSearchOptions() (uint64, int, int, error) {
	parse := func(hwnd uintptr, name string) (uint64, error) {
		t := strings.TrimSpace(getText(hwnd))
		if t == "" {
			return 0, fmt.Errorf("%s is empty", name)
		}
		v, err := strconv.ParseUint(t, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%s must contain plain decimal digits", name)
		}
		return v, nil
	}
	end, err := parse(a.controls.SearchEnd, "Maximum advances")
	if err != nil {
		return 0, 0, 0, err
	}
	minSafe64, err := parse(a.controls.MinSafe, "Minimum safe cluster")
	if err != nil {
		return 0, 0, 0, err
	}
	count64, err := parse(a.controls.ResultCount, "Number of results")
	if err != nil {
		return 0, 0, 0, err
	}
	if end > 50_000_000 {
		return 0, 0, 0, fmt.Errorf("maximum search end is 50000000 advances")
	}
	if minSafe64 < 1 || minSafe64 > 1000 {
		return 0, 0, 0, fmt.Errorf("minimum safe cluster must be 1–1000")
	}
	if count64 < 1 || count64 > 50 {
		return 0, 0, 0, fmt.Errorf("number of results must be 1–50")
	}
	return end, int(minSafe64), int(count64), nil
}

func (a *App) setSearchControlsEnabled(enabled bool) {
	v := uintptr(0)
	if enabled {
		v = 1
	}
	for _, h := range []uintptr{a.controls.SpeciesCombo, a.controls.SeedEdit, a.controls.PIDEdit,
		a.controls.AdvancedButton, a.controls.SearchEnd, a.controls.MinSafe,
		a.controls.ResultCount, a.controls.LanguageCombo, a.controls.BaitToggle} {
		pEnableWindow.Call(h, v)
	}
	rulesEnabled := uintptr(0)
	if enabled && a.baitMode {
		rulesEnabled = 1
	}
	pEnableWindow.Call(a.controls.RulesCombo, rulesEnabled)
	methodEnabled := uintptr(0)
	if enabled && a.selectedSpecies().HasEncounterMethodChoice() {
		methodEnabled = 1
	}
	pEnableWindow.Call(a.controls.EncounterCombo, methodEnabled)
}

func (a *App) startSearch() {
	if a.searching {
		return
	}
	a.tryVerify()
	if !a.verified {
		messageBox(a.hwnd, "Exeggscape", a.status, 0x30)
		return
	}
	end, minSafe, count, err := a.parseSearchOptions()
	if err != nil {
		messageBox(a.hwnd, "Exeggscape", err.Error(), 0x30)
		return
	}
	base := a.encounter.PreviousSeed
	sp := a.selectedSpecies()
	rolls := a.encounter.PIDRolls
	bait := a.baitMode
	rules := a.rules
	method := a.encounterMethod
	a.searchToken++
	token := a.searchToken
	a.searching = true
	pEnableWindow.Call(a.controls.FindButton, 0)
	a.setSearchControlsEnabled(false)
	if a.german {
		setText(a.controls.FindButton, "Suche läuft …")
		a.status = "Suche läuft …"
	} else {
		setText(a.controls.FindButton, "Searching …")
		a.status = "Searching …"
	}
	invalidate(a.hwnd)

	go func() {
		res := &searchResult{BaitMode: bait, Rules: rules, Method: method, Token: token}
		if bait {
			res.Bait = core.FindBaitRockRoutesWithRulesAndMethod(base, sp, rolls, 0, end, minSafe, count, rules, method)
		} else {
			res.Normal = core.FindCatchClusters(base, core.SpeciesCatchMath(sp).BaseThreshold, 0, end, minSafe, count)
		}
		a.pendingMu.Lock()
		a.pending = res
		a.pendingMu.Unlock()
		pPostMessageW.Call(a.hwnd, wmSearchComplete, 0, 0)
	}()
}

func (a *App) finishSearch() {
	a.pendingMu.Lock()
	res := a.pending
	a.pending = nil
	a.pendingMu.Unlock()
	if res == nil {
		return
	}
	if res.Token != a.searchToken || res.BaitMode != a.baitMode || res.Rules != a.rules || res.Method != a.encounterMethod {
		// Never apply results calculated for a stale mode/state. Restore the UI
		// rather than leaving it permanently in the disabled Searching state.
		a.searching = false
		pEnableWindow.Call(a.controls.FindButton, 1)
		a.setSearchControlsEnabled(true)
		a.updateLocalizedControls()
		return
	}
	a.searching = false
	pEnableWindow.Call(a.controls.FindButton, 1)
	a.setSearchControlsEnabled(true)
	a.updateLocalizedControls()
	if res.Err != nil {
		messageBox(a.hwnd, "Exeggscape", res.Err.Error(), 0x10)
		return
	}
	a.normalResults = res.Normal
	a.baitResults = res.Bait
	a.selected = -1
	count := len(a.normalResults)
	if a.baitMode {
		count = len(a.baitResults)
	}
	if count > 0 {
		a.selected = 0
	}
	if a.german {
		if a.baitMode {
			a.status = fmt.Sprintf("%d vollständige Köder- und Stein-Routen gefunden • %s • %s.", count, a.encounterMethod.Name(true), a.rules.Name(true))
		} else {
			a.status = fmt.Sprintf("%d sichere Catch-Cluster gefunden • %s.", count, a.encounterMethod.Name(true))
		}
	} else {
		if a.baitMode {
			a.status = fmt.Sprintf("Found %d complete Bait + Rock routes • %s • %s.", count, a.encounterMethod.Name(false), a.rules.Name(false))
		} else {
			a.status = fmt.Sprintf("Found %d safe catch clusters • %s.", count, a.encounterMethod.Name(false))
		}
	}
	a.configureResultColumns()
	a.fillResults()
	a.updateCopyButtons()
	invalidate(a.hwnd)
}

func (a *App) clearResults() {
	a.normalResults = nil
	a.baitResults = nil
	a.selected = -1
	sendMessage(a.controls.Results, lvmDeleteAllItems, 0, 0)
	a.updateCopyButtons()
	invalidate(a.hwnd)
}

func (a *App) configureResultColumns() {
	if a.controls.Results == 0 {
		return
	}
	sendMessage(a.controls.Results, lvmDeleteAllItems, 0, 0)
	header := sendMessage(a.controls.Results, lvmGetHeader, 0, 0)
	count := int(sendMessage(header, hdmGetItemCount, 0, 0))
	for i := count - 1; i >= 0; i-- {
		sendMessage(a.controls.Results, lvmDeleteColumn, uintptr(i), 0)
	}
	if a.baitMode {
		labels := []string{"#", a.tr("Phase 1 — Wild text", "Phase 1 — Wild-Text"), a.tr("Phase 2 — Bait", "Phase 2 — Köder"), a.tr("Phase 3 — Rock + Ball", "Phase 3 — Stein + Ball"), a.tr("Total time", "Gesamtzeit"), a.tr("Catch cluster", "Catch-Cluster"), a.tr("Safe", "Sicher")}
		widths := []int32{42, 190, 190, 200, 155, 225, 130}
		for i := range labels {
			listInsertColumn(a.controls.Results, i, labels[i], widths[i])
		}
	} else {
		labels := []string{"#", a.tr("Catch cluster", "Catch-Cluster"), a.tr("Aim advance", "Ziel-Advance"), a.tr("EonTimer interval", "EonTimer-Intervall"), a.tr("Total time", "Gesamtzeit"), a.tr("Safe cluster", "Sicherer Cluster")}
		widths := []int32{42, 215, 145, 245, 155, 210}
		for i := range labels {
			listInsertColumn(a.controls.Results, i, labels[i], widths[i])
		}
	}
}

func listInsertColumn(hwnd uintptr, index int, text string, width int32) {
	u := utf16Slice(text)
	col := lvColumn{Mask: lvcfFmt | lvcfWidth | lvcfText, Fmt: lvcfmtLeft, Cx: width, Text: &u[0]}
	sendMessage(hwnd, lvmInsertColumnW, uintptr(index), uintptr(unsafe.Pointer(&col)))
}

func (a *App) fillResults() {
	if a.controls.Results == 0 {
		return
	}
	sendMessage(a.controls.Results, lvmDeleteAllItems, 0, 0)
	if a.baitMode {
		for i, r := range a.baitResults {
			total := r.TotalAdvances()
			row := []string{
				strconv.Itoa(i + 1),
				fmt.Sprintf("%d advances • %s", r.Phase1, core.FormatDurationFromAdvances(r.Phase1)),
				fmt.Sprintf("%d advances • %s", r.Phase2, core.FormatDurationFromAdvances(r.Phase2)),
				fmt.Sprintf("%d advances • %s", r.Phase3, core.FormatDurationFromAdvances(r.Phase3)),
				core.FormatDurationFromAdvances(total),
				fmt.Sprintf("%s – %s • aim %s", core.PlainRaw(r.Catch.Start), core.PlainRaw(r.Catch.End), core.PlainRaw(r.Catch.Aim)),
				fmt.Sprintf("%d / %d / %d", r.FleeSafe, r.BaitSafe, r.Catch.Safe),
			}
			listInsertRow(a.controls.Results, i, row)
		}
	} else {
		for i, c := range a.normalResults {
			timer := core.NormalRouteTotalAdvancesWithMethod(c, a.encounter.PIDRolls, a.encounterMethod)
			row := []string{
				strconv.Itoa(i + 1),
				fmt.Sprintf("%s – %s", core.PlainRaw(c.Start), core.PlainRaw(c.End)),
				core.PlainRaw(c.Aim),
				fmt.Sprintf("%d advances • %s", timer, core.FormatDurationFromAdvances(timer)),
				core.FormatDurationFromAdvances(timer),
				fmt.Sprintf("%d advances • %.1f ms", c.Safe, core.AdvancesToSeconds(c.Safe)*1000),
			}
			listInsertRow(a.controls.Results, i, row)
		}
	}
	if a.selected >= 0 {
		item := lvItem{StateMask: lvisSelected | lvisFocused, State: lvisSelected | lvisFocused}
		sendMessage(a.controls.Results, lvmSetItemState, uintptr(a.selected), uintptr(unsafe.Pointer(&item)))
	}
	a.updateCopyButtonNumbers()
}

func listInsertRow(hwnd uintptr, index int, cols []string) {
	if len(cols) == 0 {
		return
	}
	u := utf16Slice(cols[0])
	item := lvItem{Mask: lvifText, IItem: int32(index), ISubItem: 0, Text: &u[0]}
	sendMessage(hwnd, lvmInsertItemW, 0, uintptr(unsafe.Pointer(&item)))
	for sub := 1; sub < len(cols); sub++ {
		v := utf16Slice(cols[sub])
		it := lvItem{ISubItem: int32(sub), Text: &v[0]}
		sendMessage(hwnd, lvmSetItemTextW, uintptr(index), uintptr(unsafe.Pointer(&it)))
	}
}

func (a *App) updateCopyButtons() {
	has := a.selected >= 0 && ((a.baitMode && a.selected < len(a.baitResults)) || (!a.baitMode && a.selected < len(a.normalResults)))
	showWindow(a.controls.CopyResult, has && !a.baitMode)
	showWindow(a.controls.CopyP1, has && a.baitMode)
	showWindow(a.controls.CopyP2, has && a.baitMode)
	showWindow(a.controls.CopyP3, has && a.baitMode)
	a.updateCopyButtonNumbers()
}

func (a *App) updateCopyButtonNumbers() {
	if a.baitMode {
		if a.selected < 0 || a.selected >= len(a.baitResults) {
			return
		}
		r := a.baitResults[a.selected]
		if a.german {
			setText(a.controls.CopyP1, fmt.Sprintf("Phase 1 kopieren: %d", r.Phase1))
			setText(a.controls.CopyP2, fmt.Sprintf("Phase 2 kopieren: %d", r.Phase2))
			setText(a.controls.CopyP3, fmt.Sprintf("Phase 3 kopieren: %d", r.Phase3))
		} else {
			setText(a.controls.CopyP1, fmt.Sprintf("Copy Phase 1: %d", r.Phase1))
			setText(a.controls.CopyP2, fmt.Sprintf("Copy Phase 2: %d", r.Phase2))
			setText(a.controls.CopyP3, fmt.Sprintf("Copy Phase 3: %d", r.Phase3))
		}
		return
	}
	if a.selected < 0 || a.selected >= len(a.normalResults) {
		return
	}
	value := core.NormalClipboardValueWithMethod(a.normalResults[a.selected], a.encounter.PIDRolls, a.encounterMethod)
	if a.german {
		setText(a.controls.CopyResult, "EonTimer kopieren: "+value)
	} else {
		setText(a.controls.CopyResult, "Copy EonTimer: "+value)
	}
}

func (a *App) copyBareAdvance(value, label string) {
	if !core.IsBareAdvance(value) {
		messageBox(a.hwnd, "Exeggscape", "Internal clipboard value is not a plain advance.", 0x10)
		return
	}
	if !setClipboardText(a.hwnd, value) {
		if a.german {
			messageBox(a.hwnd, "Exeggscape", "Die Advance konnte nicht in die Zwischenablage kopiert werden. Bitte erneut versuchen.", 0x10)
		} else {
			messageBox(a.hwnd, "Exeggscape", "The advance could not be copied to the clipboard. Please try again.", 0x10)
		}
		return
	}
	if a.german {
		a.status = fmt.Sprintf("%s kopiert: %s", label, value)
	} else {
		a.status = fmt.Sprintf("Copied %s: %s", label, value)
	}
	invalidate(a.hwnd)
}

func (a *App) copyPhase(index int) {
	if !a.baitMode || a.selected < 0 || a.selected >= len(a.baitResults) {
		return
	}
	value := core.PhaseClipboardValue(a.baitResults[a.selected], index)
	a.copyBareAdvance(value, fmt.Sprintf("Phase %d", index+1))
}

func (a *App) copyNormalAdvance() {
	if a.baitMode || a.selected < 0 || a.selected >= len(a.normalResults) {
		return
	}
	value := core.NormalClipboardValueWithMethod(a.normalResults[a.selected], a.encounter.PIDRolls, a.encounterMethod)
	a.copyBareAdvance(value, "EonTimer")
}

func (a *App) setBaitMode(enabled bool) {
	if a.baitMode == enabled {
		invalidate(a.controls.BaitToggle)
		return
	}
	a.baitMode = enabled
	showWindow(a.controls.RulesCombo, enabled)
	rulesEnabled := uintptr(0)
	if enabled && !a.searching {
		rulesEnabled = 1
	}
	pEnableWindow.Call(a.controls.RulesCombo, rulesEnabled)
	if a.searching {
		a.searchToken++
	}
	a.clearResults()
	a.updateLocalizedControls()
	a.configureResultColumns()
	if a.verified {
		if a.german {
			if enabled {
				a.status = "Köder + Stein aktiviert. Jetzt beste Routen suchen."
			} else {
				a.status = "Normaler Ballmodus aktiviert. Jetzt Catch-Cluster suchen."
			}
		} else if enabled {
			a.status = "Bait + Rock enabled. Now find best routes."
		} else {
			a.status = "Normal ball mode enabled. Now find catch clusters."
		}
	}
	a.layoutControls()
	invalidate(a.controls.BaitToggle)
	invalidate(a.hwnd)
}

func (a *App) setRules(rules core.SafariRules) {
	if !rules.Valid() || a.rules == rules {
		return
	}
	a.rules = rules
	if a.searching {
		a.searchToken++
	}
	a.clearResults()
	if a.verified {
		if a.german {
			if rules == core.SafariRulesJapanese {
				a.status = "Japanische FRLG-Regeln: Köder und Stein verändern den Fluchtfaktor nicht."
			} else {
				a.status = "Internationale FRLG-Regeln ausgewählt."
			}
		} else if rules == core.SafariRulesJapanese {
			a.status = "Japanese FRLG rules: Bait and Rock do not modify the flee factor."
		} else {
			a.status = "International FRLG rules selected."
		}
	}
	invalidate(a.hwnd)
}

func (a *App) tr(english, german string) string {
	if a.german {
		return german
	}
	return english
}

func (a *App) showAdvanced(show bool) {
	a.advanced = show
	for _, h := range []uintptr{a.controls.SearchEnd, a.controls.MinSafe, a.controls.ResultCount} {
		showWindow(h, show)
	}
	a.updateLocalizedControls()
	if a.hwnd != 0 {
		a.layoutControls()
		invalidate(a.hwnd)
	}
}

func (a *App) layoutControls() {
	if a.hwnd == 0 {
		return
	}
	var c rect
	pGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&c)))
	dpi := uintptr(96)
	if v, _, _ := pGetDpiForWindow.Call(a.hwnd); v != 0 {
		dpi = v
	}
	s := float64(dpi) / 96.0
	px := func(v int32) int32 { return int32(float64(v)*s + 0.5) }
	margin := px(20)
	headerH := px(130)
	footerH := px(30)
	targetH := px(240)
	if a.advanced {
		targetH = px(290)
	}
	selectedH := px(180)
	gap := px(12)

	a.layout = layoutState{Client: c, Header: rect{0, 0, c.Right, headerH}, Scale: s}
	a.layout.Footer = rect{0, c.Bottom - footerH, c.Right, c.Bottom}
	a.layout.Target = rect{margin, headerH + gap, c.Right - margin, headerH + gap + targetH}
	a.layout.Selected = rect{margin, a.layout.Footer.Top - gap - selectedH, c.Right - margin, a.layout.Footer.Top - gap}
	a.layout.Results = rect{margin, a.layout.Target.Bottom + gap, c.Right - margin, a.layout.Selected.Top - gap}
	if a.layout.Results.height() < px(100) {
		a.layout.Results.Bottom = a.layout.Results.Top + px(100)
	}

	// Header controls share one deterministic layout calculation, so the custom
	// Bait + Rock toggle can never cover the Language label or dropdown.
	hl := computeHeaderControls(c.Right, s)
	moveWindow(a.controls.LanguageCombo, rect{hl.LanguageComboLeft, hl.ControlTop, hl.LanguageComboRight, hl.LanguageDropdownBottom}, true)
	moveWindow(a.controls.BaitToggle, rect{hl.BaitLeft, hl.ControlTop, hl.BaitRight, hl.ControlBottom}, true)
	sendMessage(a.controls.LanguageCombo, cbSetDroppedWidth, uintptr(hl.LanguageComboRight-hl.LanguageComboLeft), 0)

	// Target controls.
	t := a.layout.Target
	innerX := t.Left + px(18)
	innerW := t.width() - px(36)
	fieldGap := px(16)
	findW := px(190)
	pidW := px(250)
	seedW := px(245)
	speciesW := innerW - findW - pidW - seedW - fieldGap*3
	if speciesW < px(280) {
		speciesW = px(280)
	}
	y := t.Top + px(62)
	h := px(34)
	x := innerX
	// For CBS_DROPDOWNLIST the window height also defines the dropdown-list
	// height. Give the species picker enough room to open as an actual menu.
	speciesDropBottom := y + h + px(24*27+10)
	moveWindow(a.controls.SpeciesCombo, rect{x, y, x + speciesW, speciesDropBottom}, true)
	sendMessage(a.controls.SpeciesCombo, cbSetDroppedWidth, uintptr(speciesW), 0)
	x += speciesW + fieldGap
	moveWindow(a.controls.SeedEdit, rect{x, y, x + seedW, y + h}, true)
	x += seedW + fieldGap
	moveWindow(a.controls.PIDEdit, rect{x, y, x + pidW, y + h}, true)
	x += pidW + fieldGap
	moveWindow(a.controls.FindButton, rect{x, y, x + findW, y + h}, true)
	moveWindow(a.controls.AdvancedButton, rect{innerX, t.Top + px(112), innerX + px(230), t.Top + px(146)}, true)
	encounterLeft := innerX + px(245)
	encounterW := px(260)
	moveWindow(a.controls.EncounterCombo, rect{encounterLeft, t.Top + px(112), encounterLeft + encounterW, t.Top + px(112+34+2*27+10)}, true)
	sendMessage(a.controls.EncounterCombo, cbSetDroppedWidth, uintptr(encounterW), 0)
	rulesW := px(245)
	rulesLeft := t.Right - px(18) - rulesW
	moveWindow(a.controls.RulesCombo, rect{rulesLeft, t.Top + px(112), rulesLeft + rulesW, t.Top + px(112+34+2*27+10)}, true)
	sendMessage(a.controls.RulesCombo, cbSetDroppedWidth, uintptr(rulesW), 0)

	if a.advanced {
		advY := t.Top + px(249)
		advGap := px(18)
		advW := (innerW - advGap*2) / 3
		hh := px(34)
		moveWindow(a.controls.SearchEnd, rect{innerX, advY, innerX + advW, advY + hh}, true)
		moveWindow(a.controls.MinSafe, rect{innerX + advW + advGap, advY, innerX + advW*2 + advGap, advY + hh}, true)
		moveWindow(a.controls.ResultCount, rect{innerX + (advW+advGap)*2, advY, innerX + (advW+advGap)*2 + advW, advY + hh}, true)
	}

	// Results table.
	r := a.layout.Results
	moveWindow(a.controls.Results, rect{r.Left + px(14), r.Top + px(45), r.Right - px(14), r.Bottom - px(42)}, true)
	a.resizeResultColumns()

	// Selected route copy controls.
	sel := a.layout.Selected
	btnH := px(34)
	btnY := sel.Bottom - px(54)
	if a.baitMode {
		gapB := px(10)
		phaseW := (sel.width() - px(36) - gapB*2) / 3
		x0 := sel.Left + px(18)
		moveWindow(a.controls.CopyP1, rect{x0, btnY, x0 + phaseW, btnY + btnH}, true)
		x0 += phaseW + gapB
		moveWindow(a.controls.CopyP2, rect{x0, btnY, x0 + phaseW, btnY + btnH}, true)
		x0 += phaseW + gapB
		moveWindow(a.controls.CopyP3, rect{x0, btnY, x0 + phaseW, btnY + btnH}, true)
	} else {
		moveWindow(a.controls.CopyResult, rect{sel.Right - px(18) - px(225), btnY, sel.Right - px(18), btnY + btnH}, true)
	}
	a.updateCopyButtons()
	invalidate(a.hwnd)
}

func (a *App) resizeResultColumns() {
	if a.controls.Results == 0 {
		return
	}
	var rc rect
	pGetClientRect.Call(a.controls.Results, uintptr(unsafe.Pointer(&rc)))
	w := rc.width() - 20
	if a.baitMode {
		remaining := w - 42
		widths := []int32{42, remaining * 17 / 100, remaining * 17 / 100, remaining * 18 / 100, remaining * 14 / 100, remaining * 22 / 100, remaining * 12 / 100}
		for i, v := range widths {
			sendMessage(a.controls.Results, lvmSetColumnWidth, uintptr(i), uintptr(v))
		}
	} else {
		remaining := w - 42
		widths := []int32{42, remaining * 22 / 100, remaining * 13 / 100, remaining * 27 / 100, remaining * 17 / 100, remaining * 21 / 100}
		for i, v := range widths {
			sendMessage(a.controls.Results, lvmSetColumnWidth, uintptr(i), uintptr(v))
		}
	}
}

func mainWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	a := activeApp
	if a == nil {
		r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
		return r
	}
	switch message {
	case wmEraseBkgnd:
		return 1
	case wmSize:
		a.layoutControls()
		return 0
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lParam))
		mmi.MinTrackSize = point{X: 980, Y: 840}
		return 0
	case wmPaint:
		a.paint()
		return 0
	case wmDrawItem:
		return a.drawItem((*drawItemStruct)(unsafe.Pointer(lParam)))
	case wmMeasureItem:
		mis := (*measureItemStruct)(unsafe.Pointer(lParam))
		mis.ItemHeight = 27
		return 1
	case wmCtlColorEdit, wmCtlColorListBox:
		pSetTextColor.Call(wParam, uintptr(rgb(238, 241, 232)))
		pSetBkMode.Call(wParam, transparent)
		return a.brushEdit
	case wmCtlColorBtn:
		pSetTextColor.Call(wParam, uintptr(rgb(240, 243, 234)))
		pSetBkMode.Call(wParam, transparent)
		return a.brushHeader
	case wmCommand:
		a.handleCommand(loword(wParam), hiword(wParam))
		return 0
	case wmNotify:
		return a.handleNotify((*nmhdr)(unsafe.Pointer(lParam)), lParam)
	case wmSearchComplete:
		a.finishSearch()
		return 0
	case wmClose:
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func (a *App) handleCommand(id, code uint16) {
	switch int(id) {
	case idFind:
		if code == bnClicked {
			a.startSearch()
		}
	case idAdvanced:
		if code == bnClicked {
			a.showAdvanced(!a.advanced)
		}
	case idBaitToggle:
		if code == bnClicked {
			a.setBaitMode(!a.baitMode)
		}
	case idLanguage:
		if code == cbnSelChange {
			i := int(sendMessage(a.controls.LanguageCombo, cbGetCurSel, 0, 0))
			a.applyLanguage(i == 1)
		}
	case idRulesCombo:
		if code == cbnSelChange {
			i := int(sendMessage(a.controls.RulesCombo, cbGetCurSel, 0, 0))
			a.setRules(core.SafariRules(i))
		}
	case idSpeciesCombo:
		if code == cbnSelChange {
			a.refreshEncounterMethodControl(false)
			a.clearResults()
			a.tryVerify()
		}
	case idEncounterMethod:
		if code == cbnSelChange && a.selectedSpecies().HasEncounterMethodChoice() {
			i := int(sendMessage(a.controls.EncounterCombo, cbGetCurSel, 0, 0))
			a.setEncounterMethod(core.EncounterMethod(i))
		}
	case idSeedEdit, idPIDEdit:
		if code == enChange {
			a.clearResults()
			a.tryVerify()
		}
	case idCopyResult:
		if code == bnClicked {
			a.copyNormalAdvance()
		}
	case idCopyP1:
		if code == bnClicked {
			a.copyPhase(0)
		}
	case idCopyP2:
		if code == bnClicked {
			a.copyPhase(1)
		}
	case idCopyP3:
		if code == bnClicked {
			a.copyPhase(2)
		}
	}
}

func (a *App) handleNotify(hdr *nmhdr, lParam uintptr) uintptr {
	if hdr.HwndFrom != a.controls.Results {
		return 0
	}
	switch hdr.Code {
	case lvnItemChanged:
		nm := (*nmListView)(unsafe.Pointer(lParam))
		if nm.IItem >= 0 && nm.NewState&lvisSelected != 0 {
			a.selected = int(nm.IItem)
			a.updateCopyButtons()
			invalidate(a.hwnd)
		}
	case nmCustomDrawCode:
		cd := (*nmListViewCustomDraw)(unsafe.Pointer(lParam))
		switch cd.NMCD.DrawStage {
		case cdDsPrePaint:
			return cdrfNotifyItemDraw
		case cdDsItemPrePaint:
			if cd.NMCD.ItemState&cdisSelected != 0 {
				cd.ClrText = rgb(255, 255, 255)
				cd.ClrTextBk = rgb(16, 107, 183)
			} else if cd.NMCD.ItemSpec%2 == 0 {
				cd.ClrText = rgb(235, 241, 231)
				cd.ClrTextBk = rgb(53, 81, 44)
			} else {
				cd.ClrText = rgb(235, 241, 231)
				cd.ClrTextBk = rgb(45, 72, 39)
			}
			return cdrfNewFont
		}
	}
	return 0
}

func (a *App) drawItem(dis *drawItemStruct) uintptr {
	if dis == nil {
		return 0
	}
	switch dis.CtlType {
	case odtButton:
		a.drawButton(dis)
		return 1
	case odtComboBox:
		a.drawComboItem(dis)
		return 1
	}
	return 0
}

func (a *App) drawButton(dis *drawItemStruct) {
	text := getText(dis.HwndItem)
	isFind := dis.CtlID == idFind
	isToggle := dis.CtlID == idBaitToggle
	disabled := dis.ItemState&odsDisabled != 0
	selected := dis.ItemState&odsSelected != 0

	bg := rgb(18, 35, 27)
	border := rgb(61, 93, 74)
	fg := rgb(240, 243, 234)
	if isFind {
		bg = rgb(158, 213, 77)
		fg = rgb(10, 30, 13)
		border = bg
		if selected {
			bg = rgb(135, 190, 60)
		}
	} else if isToggle {
		if a.baitMode {
			bg = rgb(38, 70, 48)
			border = rgb(145, 205, 83)
		}
		if selected {
			bg = rgb(31, 58, 40)
		}
	}
	if disabled {
		fg = rgb(125, 135, 128)
	}
	brush := colorBrush(bg)
	pen, _, _ := pCreatePen.Call(psSolid, 1, uintptr(border))
	oldPen, _, _ := pSelectObject.Call(dis.Hdc, pen)
	oldBrush, _, _ := pSelectObject.Call(dis.Hdc, brush)
	pRoundRect.Call(dis.Hdc, uintptr(dis.RcItem.Left), uintptr(dis.RcItem.Top), uintptr(dis.RcItem.Right), uintptr(dis.RcItem.Bottom), 6, 6)
	pSelectObject.Call(dis.Hdc, oldBrush)
	pSelectObject.Call(dis.Hdc, oldPen)
	pDeleteObject.Call(pen)
	pDeleteObject.Call(brush)

	pSetBkMode.Call(dis.Hdc, transparent)
	pSetTextColor.Call(dis.Hdc, uintptr(fg))
	pSelectObject.Call(dis.Hdc, a.fonts.Bold)
	r := dis.RcItem
	if isToggle {
		box := rect{r.Left + 10, r.Top + (r.height()-18)/2, r.Left + 28, r.Top + (r.height()-18)/2 + 18}
		boxBrush := colorBrush(rgb(7, 18, 12))
		boxPen, _, _ := pCreatePen.Call(psSolid, 1, uintptr(rgb(83, 119, 91)))
		oldBoxPen, _, _ := pSelectObject.Call(dis.Hdc, boxPen)
		oldBoxBrush, _, _ := pSelectObject.Call(dis.Hdc, boxBrush)
		pRoundRect.Call(dis.Hdc, uintptr(box.Left), uintptr(box.Top), uintptr(box.Right), uintptr(box.Bottom), 4, 4)
		pSelectObject.Call(dis.Hdc, oldBoxBrush)
		pSelectObject.Call(dis.Hdc, oldBoxPen)
		pDeleteObject.Call(boxPen)
		pDeleteObject.Call(boxBrush)
		if a.baitMode {
			a.drawText(dis.Hdc, a.fonts.Bold, "✓", rect{box.Left - 1, box.Top - 2, box.Right + 2, box.Bottom + 2}, rgb(166, 222, 91), dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
		}
		r.Left += 36
		r.Right -= 8
		a.drawText(dis.Hdc, a.fonts.Bold, text, r, fg, dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
		return
	}
	a.drawText(dis.Hdc, a.fonts.Bold, text, r, fg, dtCenter|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
}

func (a *App) drawComboItem(dis *drawItemStruct) {
	bg := rgb(8, 18, 13)
	fg := rgb(238, 241, 232)
	if dis.ItemState&odsSelected != 0 {
		bg = rgb(76, 110, 53)
	}
	brush := colorBrush(bg)
	pFillRect.Call(dis.Hdc, uintptr(unsafe.Pointer(&dis.RcItem)), brush)
	pDeleteObject.Call(brush)
	text := ""
	if dis.ItemID != ^uint32(0) {
		buf := make([]uint16, 256)
		sendMessage(dis.HwndItem, cbGetLBText, uintptr(dis.ItemID), uintptr(unsafe.Pointer(&buf[0])))
		text = syscall.UTF16ToString(buf)
	} else {
		text = getText(dis.HwndItem)
	}
	r := dis.RcItem
	r.Left += 8
	a.drawText(dis.Hdc, a.fonts.Normal, text, r, fg, dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
}

func (a *App) paint() {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer pEndPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	var client rect
	pGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&client)))
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(client.width()), uintptr(client.height()))
	oldBmp, _, _ := pSelectObject.Call(mem, bmp)
	defer func() {
		pSelectObject.Call(mem, oldBmp)
		pDeleteObject.Call(bmp)
		pDeleteDC.Call(mem)
	}()
	pFillRect.Call(mem, uintptr(unsafe.Pointer(&client)), a.brushBG)
	a.paintHeader(mem)
	a.paintPanels(mem)
	pBitBlt.Call(hdc, 0, 0, uintptr(client.width()), uintptr(client.height()), mem, 0, 0, srccopy)
}

func (a *App) paintHeader(hdc uintptr) {
	h := a.layout.Header
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&h)), a.brushHeader)
	// Camouflage polygons, deliberately static and deterministic.
	poly := func(points []point, c uint32) {
		brush := colorBrush(c)
		old, _, _ := pSelectObject.Call(hdc, brush)
		pPolygon.Call(hdc, uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)))
		pSelectObject.Call(hdc, old)
		pDeleteObject.Call(brush)
	}
	s := float32(a.layout.Scale)
	p := func(x, y int32) point { return point{int32(float32(x) * s), int32(float32(y) * s)} }
	poly([]point{p(250, 0), p(390, 0), p(470, 31), p(435, 79), p(278, 79)}, rgb(46, 87, 52))
	poly([]point{p(566, 50), p(690, 30), p(752, 70), p(690, 112), p(579, 106)}, rgb(40, 78, 48))
	poly([]point{p(735, 0), p(920, 0), p(970, 51), p(845, 106), p(730, 70)}, rgb(69, 94, 51))
	line := rect{0, h.Bottom - 2, h.Right, h.Bottom}
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&line)), a.brushAccent)

	if a.badgeBitmap != 0 {
		dc, _, _ := pCreateCompatibleDC.Call(hdc)
		old, _, _ := pSelectObject.Call(dc, a.badgeBitmap)
		x := int32(15 * a.layout.Scale)
		y := int32(24 * a.layout.Scale)
		dstW := int32(float64(a.badgeW)*a.layout.Scale + 0.5)
		dstH := int32(float64(a.badgeH)*a.layout.Scale + 0.5)
		// AC_SRC_ALPHA uses the real transparent v0.6 badge instead of drawing
		// a dark square or a blurry screenshot enlargement around it.
		pAlphaBlend.Call(hdc, uintptr(x), uintptr(y), uintptr(dstW), uintptr(dstH), dc, 0, 0, uintptr(a.badgeW), uintptr(a.badgeH), alphaBlendSrcAlpha)
		pSelectObject.Call(dc, old)
		pDeleteDC.Call(dc)
	}

	a.drawText(hdc, a.fonts.Title, "Exeggscape", rect{80, 28, 420, 76}.scaled(a.layout.Scale), rgb(245, 244, 222), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	hl := computeHeaderControls(a.layout.Client.Right, a.layout.Scale)
	a.drawText(hdc, a.fonts.Normal, a.tr("A simple tool for finding catch-cluster RNG manips in the FRLG Safari Zone.", "Ein einfaches Tool für Catch-Cluster-RNG-Manips in der FRLG-Safari-Zone."), rect{int32(81 * a.layout.Scale), int32(70 * a.layout.Scale), hl.SubtitleRight, int32(104 * a.layout.Scale)}, rgb(210, 221, 201), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)

	a.drawText(hdc, a.fonts.Normal, a.tr("Language", "Sprache"), rect{hl.LanguageLabelLeft, hl.ControlTop, hl.LanguageLabelRight, hl.ControlBottom}, rgb(240, 241, 228), dtRight|dtVCenter|dtSingleLine|dtNoPrefix)
	a.drawText(hdc, a.fonts.Small, a.tr("Resizable • maximize when needed", "Skalierbar • bei Bedarf maximieren"), rect{a.layout.Client.Right - int32(340*a.layout.Scale), 92, a.layout.Client.Right - int32(20*a.layout.Scale), 128}, rgb(188, 206, 187), dtRight|dtVCenter|dtSingleLine|dtNoPrefix)
}

func (r rect) scaled(s float64) rect {
	return rect{int32(float64(r.Left) * s), int32(float64(r.Top) * s), int32(float64(r.Right) * s), int32(float64(r.Bottom) * s)}
}

func (a *App) paintPanels(hdc uintptr) {
	a.drawPanel(hdc, a.layout.Target)
	a.drawPanel(hdc, a.layout.Results)
	a.drawPanel(hdc, a.layout.Selected)
	px := func(v int32) int32 { return int32(float64(v)*a.layout.Scale + 0.5) }

	// Target panel.
	t := a.layout.Target
	a.drawText(hdc, a.fonts.Heading, a.tr("Target", "Ziel"), rect{t.Left + px(18), t.Top + px(12), t.Right - px(18), t.Top + px(42)}, rgb(245, 245, 235), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	yLabel := t.Top + px(39)
	innerX := t.Left + px(18)
	innerW := t.width() - px(36)
	fieldGap := px(16)
	findW := px(190)
	pidW := px(250)
	seedW := px(245)
	speciesW := innerW - findW - pidW - seedW - fieldGap*3
	if speciesW < px(280) {
		speciesW = px(280)
	}
	a.drawText(hdc, a.fonts.Small, a.tr("Species", "Pokémon"), rect{innerX, yLabel, innerX + speciesW, yLabel + px(22)}, rgb(230, 234, 224), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	x := innerX + speciesW + fieldGap
	a.drawText(hdc, a.fonts.Small, a.tr("Encounter Seed", "Encounter-Seed"), rect{x, yLabel, x + seedW, yLabel + px(22)}, rgb(230, 234, 224), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	x += seedW + fieldGap
	a.drawText(hdc, a.fonts.Small, "PID", rect{x, yLabel, x + pidW, yLabel + px(22)}, rgb(230, 234, 224), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)

	statusColor := rgb(156, 213, 80)
	if !a.verified {
		statusColor = rgb(219, 177, 91)
	}
	rulesLeft := t.Right - px(18) - px(245)
	statusLeft := innerX + px(245+260+12)
	statusRight := t.Right - px(18)
	if a.baitMode {
		statusRight = rulesLeft - px(12)
	}
	a.drawText(hdc, a.fonts.Normal, a.status, rect{statusLeft, t.Top + px(112), statusRight, t.Top + px(146)}, statusColor, dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
	if a.verified {
		sp := a.selectedSpecies()
		line1 := fmt.Sprintf("%s: %s  •  %s  •  %d PID rolls  •  %s", a.tr("Verified", "Bestätigt"), sp.Name(a.german), a.encounter.Nature(a.german), a.encounter.PIDRolls, a.encounterMethod.Name(a.german))
		a.drawText(hdc, a.fonts.Normal, line1, rect{innerX, t.Top + px(152), t.Right - px(18), t.Top + px(177)}, rgb(238, 241, 232), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
		a.drawText(hdc, a.fonts.Normal, a.methodLikelihood.Summary(a.german), rect{innerX, t.Top + px(176), t.Right - px(18), t.Top + px(201)}, rgb(238, 241, 232), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
		a.drawText(hdc, a.fonts.Normal, a.methodLikelihood.ProbabilityLine(a.german), rect{innerX, t.Top + px(199), t.Right - px(18), t.Top + px(224)}, rgb(238, 241, 232), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
	}
	if a.advanced {
		advY := t.Top + px(225)
		advGap := px(18)
		advW := (innerW - advGap*2) / 3
		labels := []string{a.tr("Maximum advances", "Maximale Advances"), a.tr("Min. safe cluster (advances)", "Min. sicherer Cluster (Advances)"), a.tr("Number of results", "Anzahl Resultate")}
		for i, label := range labels {
			xx := innerX + int32(i)*(advW+advGap)
			a.drawText(hdc, a.fonts.Small, label, rect{xx, advY, xx + advW, advY + px(24)}, rgb(230, 234, 224), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
		}
	}

	// Results panel.
	r := a.layout.Results
	heading := fmt.Sprintf("%s • %s", a.tr("Safe catch clusters", "Sichere Catch-Cluster"), a.encounterMethod.Name(a.german))
	if a.baitMode {
		heading = fmt.Sprintf("%s • %s • %s", a.tr("Bait + Rock — complete routes", "Köder + Stein — vollständige Routen"), a.encounterMethod.Name(a.german), a.rules.Name(a.german))
	}
	a.drawText(hdc, a.fonts.Heading, heading, rect{r.Left + px(18), r.Top + px(8), r.Right - px(18), r.Top + px(38)}, rgb(245, 245, 235), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	instruction := a.tr("The catch interval follows the main RNG timer automatically. Press A on Safari Ball only at its final beep.", "Das Fangintervall folgt automatisch dem Haupt-RNG-Timer. A auf Safari-Ball nur beim letzten Piepton drücken.")
	if a.baitMode {
		instruction = a.tr("Wild-text A → Bait A → throw Rock untimed during Phase 3 → Safari Ball A at the final beep.", "Wild-Text A → Köder A → Stein während Phase 3 ohne Timing werfen → Safari-Ball A beim letzten Piepton.")
	}
	if a.encounterMethod == core.EncounterMethodFishing {
		if a.baitMode {
			instruction = a.tr("Hook-text A starts Phase 1 → Wild-text A → Bait A → Rock untimed → Safari Ball A at the final beep.", "A beim Angelhaken-Text startet Phase 1 → Wild-Text A → Köder A → Stein ohne Timing → Safari-Ball A beim letzten Piepton.")
		} else {
			instruction = a.tr("Hook-text A starts the Fishing catch interval. Press A on Safari Ball only at its final beep.", "A beim Angelhaken-Text startet das Angel-Fangintervall. A auf Safari-Ball nur beim letzten Piepton drücken.")
		}
	}
	a.drawText(hdc, a.fonts.Small, instruction, rect{r.Left + px(18), r.Bottom - px(38), r.Right - px(18), r.Bottom - px(10)}, rgb(184, 204, 185), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)

	// Selected route.
	sel := a.layout.Selected
	a.drawText(hdc, a.fonts.Heading, a.tr("Selected route", "Ausgewählte Route"), rect{sel.Left + px(18), sel.Top + px(8), sel.Right - px(18), sel.Top + px(38)}, rgb(245, 245, 235), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix)
	a.paintSelectedRoute(hdc)

	a.drawText(hdc, a.fonts.Small, "Made by Pretend Passing", a.layout.Footer, rgb(190, 208, 190), dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
}

func (a *App) paintSelectedRoute(hdc uintptr) {
	if a.selected < 0 {
		return
	}
	px := func(v int32) int32 { return int32(float64(v)*a.layout.Scale + 0.5) }
	r := a.layout.Selected
	textRect := rect{r.Left + px(18), r.Top + px(42), r.Right - px(18), r.Bottom - px(63)}
	if a.baitMode {
		if a.selected >= len(a.baitResults) {
			return
		}
		x := a.baitResults[a.selected]
		lines := []string{
			fmt.Sprintf("%s: %d advances • %s • %s %d    |    %s: %d advances • %s • %s %d", a.tr("Phase 1 — Wild text A", "Phase 1 — Wild-Text A"), x.Phase1, core.FormatDurationFromAdvances(x.Phase1), a.tr("safe", "sicher"), x.FleeSafe, a.tr("Phase 2 — Bait A", "Phase 2 — Köder A"), x.Phase2, core.FormatDurationFromAdvances(x.Phase2), a.tr("safe", "sicher"), x.BaitSafe),
			fmt.Sprintf("%s: %d advances • %s    |    %s: %s – %s • %s %s • %s %d", a.tr("Phase 3 — Rock untimed, Ball at final beep", "Phase 3 — Stein ohne Timing, Ball beim letzten Piepton"), x.Phase3, core.FormatDurationFromAdvances(x.Phase3), a.tr("Catch cluster", "Catch-Cluster"), core.PlainRaw(x.Catch.Start), core.PlainRaw(x.Catch.End), a.tr("aim", "Ziel"), core.PlainRaw(x.Catch.Aim), a.tr("safe", "sicher"), x.Catch.Safe),
			fmt.Sprintf("%s: %d advances • %s    |    %s  •  %s  •  %s: %d%% → %d%%  •  %s: %d → %d → %d  •  %s: %d", a.tr("Total time", "Gesamtzeit"), x.TotalAdvances(), core.FormatDurationFromAdvances(x.TotalAdvances()), x.Method.Name(a.german), x.Rules.Name(a.german), a.tr("Flee", "Flucht"), x.Math.BaseFleePercent, x.Stage2FleePercent(), a.tr("Catch factor", "Fangfaktor"), x.Math.BaseFactor, x.Math.BaitFactor, x.Math.FinalFactor, a.tr("Threshold", "Schwellenwert"), x.Math.FinalThreshold),
		}
		lineH := px(24)
		for i, line := range lines {
			rr := rect{textRect.Left, textRect.Top + int32(i)*lineH, textRect.Right, textRect.Top + int32(i+1)*lineH}
			a.drawText(hdc, a.fonts.Normal, line, rr, rgb(238, 241, 232), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
		}
	} else {
		if a.selected >= len(a.normalResults) {
			return
		}
		c := a.normalResults[a.selected]
		sp := a.selectedSpecies()
		timer := core.NormalRouteTotalAdvancesWithMethod(c, a.encounter.PIDRolls, a.encounterMethod)
		lines := []string{
			fmt.Sprintf("Exeggscape — %s  •  %s  •  %s", sp.Name(a.german), a.encounter.Nature(a.german), a.encounterMethod.Name(a.german)),
			fmt.Sprintf("%s: %s – %s", a.tr("Catch cluster", "Catch-Cluster"), core.PlainRaw(c.Start), core.PlainRaw(c.End)),
			fmt.Sprintf("%s: %s", a.tr("Aim advance", "Ziel-Advance"), core.PlainRaw(c.Aim)),
			fmt.Sprintf("%s: %d advances    |    %s: %s", a.tr("EonTimer interval", "EonTimer-Intervall"), timer, a.tr("Total time", "Gesamtzeit"), core.FormatDurationFromAdvances(timer)),
			fmt.Sprintf("%s: %d advances (%.1f ms)", a.tr("Safe cluster", "Sicherer Cluster"), c.Safe, core.AdvancesToSeconds(c.Safe)*1000),
		}
		lineH := px(24)
		for i, line := range lines {
			rr := rect{textRect.Left, textRect.Top + int32(i)*lineH, textRect.Right, textRect.Top + int32(i+1)*lineH}
			a.drawText(hdc, a.fonts.Normal, line, rr, rgb(238, 241, 232), dtLeft|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
		}
	}
}

func (a *App) drawPanel(hdc uintptr, r rect) {
	brush := a.brushPanel
	oldBrush, _, _ := pSelectObject.Call(hdc, brush)
	pen, _, _ := pCreatePen.Call(psSolid, 1, uintptr(rgb(54, 83, 66)))
	oldPen, _, _ := pSelectObject.Call(hdc, pen)
	pRoundRect.Call(hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), 10, 10)
	pSelectObject.Call(hdc, oldPen)
	pSelectObject.Call(hdc, oldBrush)
	pDeleteObject.Call(pen)
}

func (a *App) drawText(hdc, font uintptr, text string, r rect, color uint32, format uint32) {
	if text == "" {
		return
	}
	u := utf16Slice(text)
	old, _, _ := pSelectObject.Call(hdc, font)
	pSetBkMode.Call(hdc, transparent)
	pSetTextColor.Call(hdc, uintptr(color))
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&r)), uintptr(format))
	pSelectObject.Call(hdc, old)
}
