//go:build windows

package ui

import (
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	cwUseDefault = ^uintptr(0x7fffffff)

	wsOverlapped       = 0x00000000
	wsCaption          = 0x00C00000
	wsSysMenu          = 0x00080000
	wsThickFrame       = 0x00040000
	wsMinimizeBox      = 0x00020000
	wsMaximizeBox      = 0x00010000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	wsClipChildren     = 0x02000000
	wsTabStop          = 0x00010000
	wsBorder           = 0x00800000
	wsVScroll          = 0x00200000
	wsOverlappedWindow = wsOverlapped | wsCaption | wsSysMenu | wsThickFrame | wsMinimizeBox | wsMaximizeBox

	wsExClientEdge = 0x00000200

	wmCreate          = 0x0001
	wmDestroy         = 0x0002
	wmSize            = 0x0005
	wmSetFocus        = 0x0007
	wmPaint           = 0x000F
	wmClose           = 0x0010
	wmEraseBkgnd      = 0x0014
	wmSetCursor       = 0x0020
	wmGetMinMaxInfo   = 0x0024
	wmDrawItem        = 0x002B
	wmMeasureItem     = 0x002C
	wmSetFont         = 0x0030
	wmNotify          = 0x004E
	wmSetIcon         = 0x0080
	wmCommand         = 0x0111
	wmCtlColorEdit    = 0x0133
	wmCtlColorListBox = 0x0134
	wmCtlColorBtn     = 0x0135
	wmApp             = 0x8000

	wmSearchComplete = wmApp + 71

	swHide     = 0
	swShow     = 5
	swRestore  = 9

	bnClicked    = 0
	cbnSelChange = 1

	cbAddString       = 0x0143
	cbGetCurSel       = 0x0147
	cbSetCurSel       = 0x014E
	cbResetContent    = 0x014B
	cbGetLBText       = 0x0148
	cbSetItemHeight   = 0x0153
	cbSetDroppedWidth = 0x0160
	cbSetMinVisible   = 0x1701

	emSetLimitText = 0x00C5
	enChange       = 0x0300

	bsPushButton   = 0x00000000
	bsOwnerDraw    = 0x0000000B
	bsAutoCheckBox = 0x00000003

	bmGetCheck   = 0x00F0
	bmSetCheck   = 0x00F1
	bstUnchecked = 0
	bstChecked   = 1

	esAutoHScroll = 0x0080
	esUppercase   = 0x0008
	esNumber      = 0x2000

	cbsDropDownList   = 0x0003
	cbsOwnerDrawFixed = 0x0010
	cbsHasStrings     = 0x0200

	lvsReport        = 0x0001
	lvsSingleSel     = 0x0004
	lvsShowSelAlways = 0x0008

	lvsExFullRowSelect = 0x00000020
	lvsExDoubleBuffer  = 0x00010000

	lvmFirst            = 0x1000
	lvmSetBkColor       = lvmFirst + 1
	lvmDeleteAllItems   = lvmFirst + 9
	lvmGetNextItem      = lvmFirst + 12
	lvmSetTextColor     = lvmFirst + 36
	lvmSetItemState     = lvmFirst + 43
	lvmSetTextBkColor   = lvmFirst + 38
	lvmSetExtendedStyle = lvmFirst + 54
	lvmInsertItemW      = lvmFirst + 77
	lvmSetItemTextW     = lvmFirst + 116
	lvmInsertColumnW    = lvmFirst + 97
	lvmDeleteColumn     = lvmFirst + 28
	lvmSetColumnWidth   = lvmFirst + 30
	lvmGetHeader        = lvmFirst + 31

	hdmFirst        = 0x1200
	hdmGetItemCount = hdmFirst + 0

	lvifText     = 0x0001
	lvcfFmt      = 0x0001
	lvcfWidth    = 0x0002
	lvcfText     = 0x0004
	lvcfmtLeft   = 0
	lvniSelected = 0x0002
	lvisFocused  = 0x0001
	lvisSelected = 0x0002

	nmFirst          = 0
	nmClick          = ^uint32(1)  // -2
	nmCustomDrawCode = ^uint32(11) // -12
	lvnFirst         = ^uint32(99) // -100
	lvnItemChanged   = lvnFirst - 1

	cdDsPrePaint       = 0x00000001
	cdDsItemPrePaint   = 0x00010001
	cdrfDoDefault      = 0x00000000
	cdrfNewFont        = 0x00000002
	cdrfNotifyItemDraw = 0x00000020
	cdisSelected       = 0x0001

	odtButton   = 4
	odtComboBox = 3
	odsSelected = 0x0001
	odsFocus    = 0x0010
	odsDisabled = 0x0004

	dtLeft        = 0x00000000
	dtCenter      = 0x00000001
	dtRight       = 0x00000002
	dtVCenter     = 0x00000004
	dtSingleLine  = 0x00000020
	dtNoPrefix    = 0x00000800
	dtEndEllipsis = 0x00008000
	dtWordBreak   = 0x00000010

	transparent = 1
	srccopy     = 0x00CC0020
	biRGB       = 0

	cfUnicodeText = 13
	gmemMoveable  = 0x0002
	gmemZeroInit  = 0x0040

	// BLENDFUNCTION packed DWORD: AC_SRC_OVER, flags 0,
	// SourceConstantAlpha 255, AC_SRC_ALPHA.
	alphaBlendSrcAlpha = 0x01FF0000

	idcArrow       = 32512
	idiApplication = 32512

	iconSmall = 0
	iconBig   = 1

	iccListViewClasses = 0x00000001

	dwmwaUseImmersiveDarkMode = 20

	psSolid          = 0
	defaultCharset   = 1
	cleartypeQuality = 5
	ffDontCare       = 0
)

type rect struct {
	Left, Top, Right, Bottom int32
}

func (r rect) width() int32  { return r.Right - r.Left }
func (r rect) height() int32 { return r.Bottom - r.Top }

type point struct{ X, Y int32 }

type msg struct {
	Hwnd     uintptr
	Message  uint32
	_        uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       point
	LPrivate uint32
}

type paintStruct struct {
	Hdc       uintptr
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	SmallIcon  uintptr
}

type drawItemStruct struct {
	CtlType    uint32
	CtlID      uint32
	ItemID     uint32
	ItemAction uint32
	ItemState  uint32
	HwndItem   uintptr
	Hdc        uintptr
	RcItem     rect
	ItemData   uintptr
}

type measureItemStruct struct {
	CtlType    uint32
	CtlID      uint32
	ItemID     uint32
	ItemWidth  uint32
	ItemHeight uint32
	ItemData   uintptr
}

type nmhdr struct {
	HwndFrom uintptr
	IDFrom   uintptr
	Code     uint32
}

type nmCustomDraw struct {
	Hdr        nmhdr
	DrawStage  uint32
	Hdc        uintptr
	Rc         rect
	ItemSpec   uintptr
	ItemState  uint32
	ItemLParam uintptr
}

type nmListViewCustomDraw struct {
	NMCD       nmCustomDraw
	ClrText    uint32
	ClrTextBk  uint32
	SubItem    int32
	ItemType   uint32
	ClrFace    uint32
	IconEffect int32
	IconPhase  int32
	PartID     int32
	StateID    int32
	RcText     rect
	Align      uint32
}

type minMaxInfo struct {
	Reserved     point
	MaxSize      point
	MaxPosition  point
	MinTrackSize point
	MaxTrackSize point
}

type lvItem struct {
	Mask      uint32
	IItem     int32
	ISubItem  int32
	State     uint32
	StateMask uint32
	Text      *uint16
	TextMax   int32
	Image     int32
	LParam    uintptr
	Indent    int32
	GroupID   int32
	Columns   uint32
	PColumns  *uint32
	ColFmt    *int32
	Group     int32
}

type lvColumn struct {
	Mask         uint32
	Fmt          int32
	Cx           int32
	Text         *uint16
	TextMax      int32
	SubItem      int32
	Image        int32
	Order        int32
	MinWidth     int32
	DefaultWidth int32
	IdealWidth   int32
}

type initCommonControlsEx struct {
	Size uint32
	ICC  uint32
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type rgbQuad struct{ Blue, Green, Red, Reserved byte }

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]rgbQuad
}

type iconInfo struct {
	IsIcon   int32
	XHotspot uint32
	YHotspot uint32
	Mask     uintptr
	Color    uintptr
}

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	uxtheme  = syscall.NewLazyDLL("uxtheme.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	msimg32  = syscall.NewLazyDLL("msimg32.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pUpdateWindow                  = user32.NewProc("UpdateWindow")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pLoadIconW                     = user32.NewProc("LoadIconW")
	pSendMessageW                  = user32.NewProc("SendMessageW")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pSetWindowTextW                = user32.NewProc("SetWindowTextW")
	pGetWindowTextW                = user32.NewProc("GetWindowTextW")
	pGetWindowTextLengthW          = user32.NewProc("GetWindowTextLengthW")
	pMoveWindow                    = user32.NewProc("MoveWindow")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pGetWindowRect                 = user32.NewProc("GetWindowRect")
	pBeginPaint                    = user32.NewProc("BeginPaint")
	pEndPaint                      = user32.NewProc("EndPaint")
	pFillRect                      = user32.NewProc("FillRect")
	pDrawTextW                     = user32.NewProc("DrawTextW")
	pInvalidateRect                = user32.NewProc("InvalidateRect")
	pEnableWindow                  = user32.NewProc("EnableWindow")
	pSetFocus                      = user32.NewProc("SetFocus")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pMessageBoxW                   = user32.NewProc("MessageBoxW")
	pOpenClipboard                 = user32.NewProc("OpenClipboard")
	pCloseClipboard                = user32.NewProc("CloseClipboard")
	pEmptyClipboard                = user32.NewProc("EmptyClipboard")
	pSetClipboardData              = user32.NewProc("SetClipboardData")
	pGetClipboardData              = user32.NewProc("GetClipboardData")
	pCreateIconIndirect            = user32.NewProc("CreateIconIndirect")
	pDestroyIcon                   = user32.NewProc("DestroyIcon")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pGetWindowLongPtrW             = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtrW             = user32.NewProc("SetWindowLongPtrW")
	pGetSystemMetrics              = user32.NewProc("GetSystemMetrics")

	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pPolygon                = gdi32.NewProc("Polygon")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap           = gdi32.NewProc("CreateBitmap")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pGlobalFree       = kernel32.NewProc("GlobalFree")
	pSleep            = kernel32.NewProc("Sleep")

	pInitCommonControlsEx  = comctl32.NewProc("InitCommonControlsEx")
	pSetWindowTheme        = uxtheme.NewProc("SetWindowTheme")
	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	pAlphaBlend            = msimg32.NewProc("AlphaBlend")
)

func utf16Ptr(s string) *uint16 {
	u, _ := syscall.UTF16PtrFromString(s)
	return u
}

func utf16Slice(s string) []uint16 {
	return append(utf16.Encode([]rune(s)), 0)
}

func loword(v uintptr) uint16 { return uint16(v & 0xffff) }
func hiword(v uintptr) uint16 { return uint16((v >> 16) & 0xffff) }

func rgb(r, g, b byte) uint32 {
	return uint32(r) | uint32(g)<<8 | uint32(b)<<16
}

func sendMessage(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func setText(hwnd uintptr, text string) {
	u := utf16Slice(text)
	pSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&u[0])))
}

func getText(hwnd uintptr) string {
	n, _, _ := pGetWindowTextLengthW.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, int(n)+1)
	pGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func moveWindow(hwnd uintptr, r rect, repaint bool) {
	v := uintptr(0)
	if repaint {
		v = 1
	}
	pMoveWindow.Call(hwnd, uintptr(r.Left), uintptr(r.Top), uintptr(r.width()), uintptr(r.height()), v)
}

func showWindow(hwnd uintptr, show bool) {
	if show {
		pShowWindow.Call(hwnd, swShow)
	} else {
		pShowWindow.Call(hwnd, swHide)
	}
}

func invalidate(hwnd uintptr) {
	pInvalidateRect.Call(hwnd, 0, 1)
}

func colorBrush(c uint32) uintptr {
	h, _, _ := pCreateSolidBrush.Call(uintptr(c))
	return h
}

func setClipboardText(owner uintptr, text string) bool {
	if text == "" {
		return false
	}

	// Clipboard ownership is often held briefly by EonTimer, Discord, browser
	// overlays or clipboard-history tools. Retry instead of silently doing
	// nothing on the first OpenClipboard failure.
	opened := false
	for attempt := 0; attempt < 30; attempt++ {
		ok, _, _ := pOpenClipboard.Call(owner)
		if ok != 0 {
			opened = true
			break
		}
		pSleep.Call(10)
	}
	if !opened {
		return false
	}
	defer pCloseClipboard.Call()

	if ok, _, _ := pEmptyClipboard.Call(); ok == 0 {
		return false
	}
	u := utf16Slice(text)
	sz := uintptr(len(u) * 2)
	h, _, _ := pGlobalAlloc.Call(gmemMoveable|gmemZeroInit, sz)
	if h == 0 {
		return false
	}
	transferred := false
	defer func() {
		if !transferred {
			pGlobalFree.Call(h)
		}
	}()

	ptr, _, _ := pGlobalLock.Call(h)
	if ptr == 0 {
		return false
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(u)), u)
	pGlobalUnlock.Call(h)

	res, _, _ := pSetClipboardData.Call(cfUnicodeText, h)
	if res == 0 {
		return false
	}
	transferred = true // ownership belongs to Windows now

	// Verify the exact payload while the clipboard is still open. This makes a
	// successful button click mean that precisely the bare advance is present.
	clip, _, _ := pGetClipboardData.Call(cfUnicodeText)
	if clip == 0 {
		return false
	}
	clipPtr, _, _ := pGlobalLock.Call(clip)
	if clipPtr == 0 {
		return false
	}
	got := utf16PtrToString((*uint16)(unsafe.Pointer(clipPtr)), len(u))
	pGlobalUnlock.Call(clip)
	return got == text
}

func utf16PtrToString(p *uint16, max int) string {
	if p == nil || max <= 0 {
		return ""
	}
	buf := unsafe.Slice(p, max)
	n := 0
	for n < len(buf) && buf[n] != 0 {
		n++
	}
	return syscall.UTF16ToString(buf[:n])
}

func messageBox(owner uintptr, title, text string, flags uintptr) {
	pMessageBoxW.Call(owner, uintptr(unsafe.Pointer(utf16Ptr(text))), uintptr(unsafe.Pointer(utf16Ptr(title))), flags)
}
