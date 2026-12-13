//go:build windows

package ui

import (
	"image"
	"unsafe"
)

var (
	pSetStretchBltMode = gdi32.NewProc("SetStretchBltMode")
	pSetBrushOrg       = gdi32.NewProc("SetBrushOrgEx")
)

func (a *app) hintExample() hintExample {
	b := a.layout.Controls[idInfo]
	e := arrangeHintExample(b, a.infoKey)
	if len(a.timerTabsPicture.pixels) == 0 {
		e.timerTabs = box{}
	}
	if len(a.timerPanelPicture.pixels) == 0 {
		e.timerPanel = box{}
	}
	if phase := illustratedPhase(a.infoKey); phase != "" && len(a.phasePictures[referenceForPhase(phase).file].pixels) == 0 {
		e.game = box{}
	}
	if e.row.W > 0 && (len(a.searcherPicture.pixels) == 0 || len(a.targetPicture.pixels) == 0) {
		return hintExample{text: b}
	}
	return e
}

func (a *app) paintHintExample(dc uintptr) {
	e := a.hintExample()
	if e.row.W == 0 && e.timerTabs.W == 0 && e.timerPanel.W == 0 && e.game.W == 0 {
		return
	}
	mode, _, _ := pSetStretchBltMode.Call(dc, 4) // HALFTONE for display scaling.
	pSetBrushOrg.Call(dc, 0, 0, 0)
	blit := func(pic *guideBitmap, src image.Rectangle, b box) {
		info := bitmapInfo{Header: bitmapHeader{Size: 40, Width: int32(pic.width), Height: -int32(pic.height), Planes: 1, Bits: 32}}
		pStretchDIBits.Call(dc, uintptr(a.px(b.X)), uintptr(a.px(b.Y)), uintptr(a.px(b.X+b.W)-a.px(b.X)), uintptr(a.px(b.Y+b.H)-a.px(b.Y)),
			uintptr(src.Min.X), 0, uintptr(src.Dx()), uintptr(src.Dy()), uintptr(unsafe.Pointer(&pic.pixels[0])), uintptr(unsafe.Pointer(&info)), 0, 0x00CC0020)
	}
	for _, item := range []struct {
		pic *guideBitmap
		dst box
	}{
		{&a.timerTabsPicture, e.timerTabs},
		{&a.timerPanelPicture, e.timerPanel},
	} {
		if item.dst.W > 0 {
			blit(item.pic, image.Rect(0, 0, item.pic.width, item.pic.height), item.dst)
		}
	}
	if e.game.W != 0 {
		ref := referenceForPhase(illustratedPhase(a.infoKey))
		pic := a.phasePictures[ref.file]
		pSetStretchBltMode.Call(dc, 3) // COLORONCOLOR retains the GBA font's pixel edges.
		blit(&pic, image.Rect(0, 0, pic.width, pic.height), e.game)
		if r := ref.target; !r.Empty() {
			e.highlight = box{e.game.X + r.Min.X*e.game.W/pic.width, e.game.Y + r.Min.Y*e.game.H/pic.height,
				r.Dx() * e.game.W / pic.width, r.Dy() * e.game.H / pic.height}
		}
	}
	if e.row.W != 0 {
		blit(&a.searcherPicture, e.crop, e.row)
		if e.target.W > 0 {
			blit(&a.targetPicture, initialField, e.target)
		}
	}
	if mode != 0 {
		pSetStretchBltMode.Call(dc, mode)
	}
	h := e.highlight
	if h.W == 0 {
		return
	}
	r := rect{a.px(h.X), a.px(h.Y), a.px(h.X + h.W), a.px(h.Y + h.H)}
	thickness := a.px(2)
	if e.game.W != 0 {
		thickness = max(2, thickness)
	}
	for i := int32(0); i < thickness; i++ {
		brush := a.brushExample
		// A dark outer edge and light inner edge stay visible on both the
		// white command menu and the dark encounter textbox.
		if e.game.W != 0 && i < max(1, a.px(1)) {
			brush = a.brushLead
		}
		pFrameRect.Call(dc, uintptr(unsafe.Pointer(&r)), brush)
		r.Left++
		r.Top++
		r.Right--
		r.Bottom--
	}
}
