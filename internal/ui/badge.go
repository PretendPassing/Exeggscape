package ui

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
)

//go:embed assets/badge.png
var badgePNG []byte

// Rasterize only the visible artwork. The source has unequal transparent margins.
// At 96 DPI the 47 by 48 artwork maps directly to screen pixels.
func headerBadge(side int) ([]byte, int, int) {
	img, err := png.Decode(bytes.NewReader(badgePNG))
	if err != nil || side <= 0 {
		return nil, 0, 0
	}
	ink := image.Rectangle{}
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			_, _, _, a := img.At(x, y).RGBA()
			if a != 0 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if ink.Empty() {
		return nil, 0, 0
	}
	long := max(ink.Dx(), ink.Dy())
	width := max(1, (ink.Dx()*side+long/2)/long)
	height := max(1, (ink.Dy()*side+long/2)/long)
	pixels := make([]byte, width*height*4)
	for y := range height {
		sy := ink.Min.Y + (2*y+1)*ink.Dy()/(2*height)
		for x := range width {
			sx := ink.Min.X + (2*x+1)*ink.Dx()/(2*width)
			r, g, b, a := img.At(sx, sy).RGBA()
			i := 4 * (y*width + x)
			pixels[i] = byte((b + 39*(65535-a)/255) >> 8)
			pixels[i+1] = byte((g + 62*(65535-a)/255) >> 8)
			pixels[i+2] = byte((r + 27*(65535-a)/255) >> 8)
			pixels[i+3] = 255
		}
	}
	return pixels, width, height
}
