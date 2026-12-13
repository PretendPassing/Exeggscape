//go:build windows

package ui

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	gdi32                   = syscall.NewLazyDLL("gdi32.dll")
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	comctl32                = syscall.NewLazyDLL("comctl32.dll")
	uxtheme                 = syscall.NewLazyDLL("uxtheme.dll")
	dwmapi                  = syscall.NewLazyDLL("dwmapi.dll")
	pRegisterClass          = user32.NewProc("RegisterClassExW")
	pCreateWindow           = user32.NewProc("CreateWindowExW")
	pDefWindowProc          = user32.NewProc("DefWindowProcW")
	pDestroyWindow          = user32.NewProc("DestroyWindow")
	pShowWindow             = user32.NewProc("ShowWindow")
	pUpdateWindow           = user32.NewProc("UpdateWindow")
	pGetMessage             = user32.NewProc("GetMessageW")
	pTranslateMessage       = user32.NewProc("TranslateMessage")
	pDispatchMessage        = user32.NewProc("DispatchMessageW")
	pIsDialogMessage        = user32.NewProc("IsDialogMessageW")
	pPostQuitMessage        = user32.NewProc("PostQuitMessage")
	pPostMessage            = user32.NewProc("PostMessageW")
	pSendMessage            = user32.NewProc("SendMessageW")
	pGetClientRect          = user32.NewProc("GetClientRect")
	pGetWindowRect          = user32.NewProc("GetWindowRect")
	pSetWindowPos           = user32.NewProc("SetWindowPos")
	pGetWindowTextLength    = user32.NewProc("GetWindowTextLengthW")
	pGetWindowText          = user32.NewProc("GetWindowTextW")
	pSetWindowText          = user32.NewProc("SetWindowTextW")
	pEnableWindow           = user32.NewProc("EnableWindow")
	pSetFocus               = user32.NewProc("SetFocus")
	pLoadCursor             = user32.NewProc("LoadCursorW")
	pLoadIcon               = user32.NewProc("LoadIconW")
	pBeginPaint             = user32.NewProc("BeginPaint")
	pEndPaint               = user32.NewProc("EndPaint")
	pFillRect               = user32.NewProc("FillRect")
	pInvalidateRect         = user32.NewProc("InvalidateRect")
	pRedrawWindow           = user32.NewProc("RedrawWindow")
	pGetDpi                 = user32.NewProc("GetDpiForWindow")
	pGetSystemMetricsForDpi = user32.NewProc("GetSystemMetricsForDpi")
	pGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	pSystemParametersInfo   = user32.NewProc("SystemParametersInfoW")
	pGetFocus               = user32.NewProc("GetFocus")
	pGetNextDlgTabItem      = user32.NewProc("GetNextDlgTabItem")
	pSetDpiAwareness        = user32.NewProc("SetProcessDpiAwarenessContext")
	pOpenClipboard          = user32.NewProc("OpenClipboard")
	pCloseClipboard         = user32.NewProc("CloseClipboard")
	pEmptyClipboard         = user32.NewProc("EmptyClipboard")
	pSetClipboardData       = user32.NewProc("SetClipboardData")
	pMessageBox             = user32.NewProc("MessageBoxW")
	pGetModuleHandle        = kernel32.NewProc("GetModuleHandleW")
	pGlobalAlloc            = kernel32.NewProc("GlobalAlloc")
	pGlobalFree             = kernel32.NewProc("GlobalFree")
	pGlobalLock             = kernel32.NewProc("GlobalLock")
	pGlobalUnlock           = kernel32.NewProc("GlobalUnlock")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreateFont             = gdi32.NewProc("CreateFontW")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkColor             = gdi32.NewProc("SetBkColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pStretchDIBits          = gdi32.NewProc("StretchDIBits")
	pInitCommonControls     = comctl32.NewProc("InitCommonControlsEx")
	pSetWindowTheme         = uxtheme.NewProc("SetWindowTheme")
	pDwmSetAttribute        = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	wmDestroy        = 0x0002
	wmSize           = 0x0005
	wmPaint          = 0x000F
	wmClose          = 0x0010
	wmEraseBkgnd     = 0x0014
	wmGetMinMax      = 0x0024
	wmNotify         = 0x004E
	wmCommand        = 0x0111
	wmCtlColorEdit   = 0x0133
	wmCtlColorList   = 0x0134
	wmCtlColorButton = 0x0135
	wmCtlColorStatic = 0x0138
	wmSetFont        = 0x0030
	wmDPIChanged     = 0x02E0
	wmProgress       = 0x8001
	wmResult         = 0x8002
	wsChild          = 0x40000000
	wsVisible        = 0x10000000
	wsTabStop        = 0x00010000
	wsBorder         = 0x00800000
	wsVScroll        = 0x00200000
	cbAddString      = 0x0143
	cbReset          = 0x014B
	cbSetSel         = 0x014E
	cbGetSel         = 0x0147
	lvmFirst         = 0x1000
)

type rect struct{ Left, Top, Right, Bottom int32 }
type windowClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type message struct {
	Window         uintptr
	ID             uint32
	WParam, LParam uintptr
	Time           uint32
	Point          point
	Private        uint32
}
type paintStruct struct {
	DC                   uintptr
	Erase                int32
	Paint                rect
	Restore, Incremental int32
	Reserved             [32]byte
}
type minMaxInfo struct{ Reserved, MaxSize, MaxPosition, MinTrack, MaxTrack point }
type notification struct {
	Window, ID uintptr
	Code       uint32
}
type listNotification struct {
	Header                      notification
	Item, SubItem               int32
	NewState, OldState, Changed uint32
	Action                      point
	Param                       uintptr
}
type listColumn struct {
	Mask                           uint32
	Format, Width                  int32
	Text                           *uint16
	TextMax, SubItem, Image, Order int32
}
type listItem struct {
	Mask             uint32
	Item, SubItem    int32
	State, StateMask uint32
	Text             *uint16
	TextMax, Image   int32
	Param            uintptr
}
type bitmapHeader struct {
	Size                   uint32
	Width, Height          int32
	Planes, Bits           uint16
	Compression, ImageSize uint32
	X, Y                   int32
	Used, Important        uint32
}
type bitmapInfo struct {
	Header bitmapHeader
	Colors [1]uint32
}

func utf(s string) *uint16       { p, _ := syscall.UTF16PtrFromString(s); return p }
func color(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }
func send(window uintptr, id uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessage.Call(window, uintptr(id), w, l)
	return r
}
func textOf(window uintptr) string {
	n, _, _ := pGetWindowTextLength.Call(window)
	buf := make([]uint16, n+1)
	pGetWindowText.Call(window, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}
func setText(window uintptr, text string) {
	pSetWindowText.Call(window, uintptr(unsafe.Pointer(utf(text))))
}

// Changing a native label repaints it even if its caption is unchanged.
func setLabel(window uintptr, value string) {
	if textOf(window) != value {
		setText(window, value)
	}
}
func enable(window uintptr, enabled bool) {
	var v uintptr
	if enabled {
		v = 1
	}
	pEnableWindow.Call(window, v)
}
func show(window uintptr, visible bool) {
	var n uintptr
	if visible {
		n = 5
	}
	pShowWindow.Call(window, n)
}
func addCombo(window uintptr, items []string, selected int) {
	send(window, cbReset, 0, 0)
	for _, s := range items {
		send(window, cbAddString, 0, uintptr(unsafe.Pointer(utf(s))))
	}
	send(window, cbSetSel, uintptr(selected), 0)
}
func comboSelection(window uintptr) int { return int(int32(send(window, cbGetSel, 0, 0))) }
func theme(window uintptr) {
	if pSetWindowTheme.Find() == nil {
		pSetWindowTheme.Call(window, uintptr(unsafe.Pointer(utf("DarkMode_Explorer"))), 0)
	}
}
func newControl(kind, text string, style uint32, parent, instance uintptr, id int) (uintptr, error) {
	// Sibling clipping prevents controls from drawing/copying pixels across
	// another child's surface while the form is rearranged.
	w, _, err := pCreateWindow.Call(0, uintptr(unsafe.Pointer(utf(kind))), uintptr(unsafe.Pointer(utf(text))), uintptr(style|wsChild|wsVisible|0x04000000), 0, 0, 100, 32, parent, uintptr(id), instance, 0)
	if w == 0 {
		return 0, fmt.Errorf("CreateWindowExW(%s): %w", kind, err)
	}
	theme(w)
	return w, nil
}
func setListColumns(window uintptr, names []string, widths []int) {
	for send(window, lvmFirst+28, 0, 0) != 0 {
	} // LVM_DELETECOLUMN
	for i, name := range names {
		c := listColumn{Mask: 0x0001 | 0x0002 | 0x0004 | 0x0008, Width: int32(widths[i]), Text: utf(name), SubItem: int32(i)}
		send(window, lvmFirst+97, uintptr(i), uintptr(unsafe.Pointer(&c)))
	}
}

// Report headers are separate child windows. Size this one from the real
// list client after the columns and the monitor's font have been applied.
func fitReportHeader(list uintptr) {
	header := send(list, lvmFirst+31, 0, 0)
	if header == 0 {
		return
	}
	var area, current rect
	if ok, _, _ := pGetClientRect.Call(list, uintptr(unsafe.Pointer(&area))); ok == 0 {
		return
	}
	pGetClientRect.Call(header, uintptr(unsafe.Pointer(&current)))
	if current.Right == area.Right && current.Bottom > 0 {
		return
	}
	var pos struct {
		Window, After       uintptr
		X, Y, Width, Height int32
		Flags               uint32
	}
	layout := struct {
		Rect     *rect
		Position unsafe.Pointer
	}{&area, unsafe.Pointer(&pos)}
	if send(header, 0x1205, 0, uintptr(unsafe.Pointer(&layout))) != 0 {
		pSetWindowPos.Call(header, pos.After, uintptr(pos.X), uintptr(pos.Y), uintptr(pos.Width), uintptr(pos.Height), uintptr(pos.Flags)|0x0010)
	}
}

func clearList(window uintptr) { send(window, lvmFirst+9, 0, 0) }
func setListRow(window uintptr, index int, cells []string, insert bool) {
	for col, value := range cells {
		item := listItem{Mask: 1, Item: int32(index), SubItem: int32(col), Text: utf(value)}
		if col == 0 && insert {
			send(window, lvmFirst+77, 0, uintptr(unsafe.Pointer(&item)))
		} else {
			send(window, lvmFirst+116, uintptr(index), uintptr(unsafe.Pointer(&item)))
		}
	}
}
func selectListRow(window uintptr, index int) {
	item := listItem{State: 0x0003, StateMask: 0x0003}
	send(window, lvmFirst+43, uintptr(index), uintptr(unsafe.Pointer(&item)))
}
func clipboard(window uintptr, text string) error {
	ok, _, err := pOpenClipboard.Call(window)
	if ok == 0 {
		return fmt.Errorf("OpenClipboard: %w", err)
	}
	defer pCloseClipboard.Call()
	if ok, _, err = pEmptyClipboard.Call(); ok == 0 {
		return fmt.Errorf("EmptyClipboard: %w", err)
	}
	u, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}
	h, _, err := pGlobalAlloc.Call(2, uintptr(len(u)*2))
	if h == 0 {
		return err
	}
	p, _, err := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return err
	}
	// GlobalLock returns an OS-owned memory block. Its address remains stable
	// until GlobalUnlock below; the temporary view is never retained in Go.
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	pGlobalUnlock.Call(h)
	if ok, _, err = pSetClipboardData.Call(13, h); ok == 0 {
		pGlobalFree.Call(h)
		return err
	}
	runtime.KeepAlive(u)
	return nil
}
