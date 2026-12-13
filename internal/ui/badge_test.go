package ui

import (
	"bytes"
	imgcolor "image/color"
	"image/png"
	"testing"
)

func TestHeaderBadgeUsesTheOriginalVisiblePixelsAtNativeScale(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(badgePNG))
	if err != nil {
		t.Fatal(err)
	}
	raster, w, h := headerBadge(48)
	if w != 47 || h != 48 || len(raster) != w*h*4 {
		t.Fatalf("badge %dx%d, %d bytes", w, h, len(raster))
	}
	for y := range h {
		for x := range w {
			c := imgcolor.NRGBAModel.Convert(img.At(9+x, 8+y)).(imgcolor.NRGBA)
			if c.A == 255 {
				i := 4 * (y*w + x)
				if raster[i] != c.B || raster[i+1] != c.G || raster[i+2] != c.R {
					t.Fatalf("original pixel changed at (%d,%d)", x, y)
				}
			}
		}
	}
	for _, size := range []int{60, 72, 96} {
		pixels, width, height := headerBadge(size)
		if width != (w*size+24)/48 || height != size {
			t.Fatal(width, height)
		}
		for y := range height {
			for x := range width {
				src := 4 * (((2*y+1)*h/(2*height))*w + (2*x+1)*w/(2*width))
				dst := 4 * (y*width + x)
				if !bytes.Equal(raster[src:src+4], pixels[dst:dst+4]) {
					t.Fatal("pixel art resampled with blended colors", size, x, y)
				}
			}
		}
	}
}
