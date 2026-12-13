//go:build ignore

// Run from the project root: go run scripts/make_icon.go
// This only packages/resamples the existing badge for standard Windows icon
// dimensions. It does not redesign the artwork. The original PNG is also kept
// byte-for-byte as an ICO frame so resource provenance can be verified.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

type frame struct {
	width, height int
	data          []byte
}

func main() {
	raw, err := os.ReadFile("internal/ui/assets/badge.png")
	must(err)
	src, err := png.Decode(bytes.NewReader(raw))
	must(err)
	frames := []frame{{src.Bounds().Dx(), src.Bounds().Dy(), raw}}
	canvas := image.NewRGBA(image.Rect(0, 0, 64, 64))
	offset := image.Pt((64-src.Bounds().Dx())/2, (64-src.Bounds().Dy())/2)
	draw.Draw(canvas, src.Bounds().Sub(src.Bounds().Min).Add(offset), src, src.Bounds().Min, draw.Src)
	for _, n := range []int{16, 20, 24, 32, 40, 48, 64, 128} {
		var data bytes.Buffer
		must(png.Encode(&data, resample(canvas, n)))
		frames = append(frames, frame{n, n, data.Bytes()})
	}
	var out bytes.Buffer
	must(binary.Write(&out, binary.LittleEndian, [3]uint16{0, 1, uint16(len(frames))}))
	offsetBytes := 6 + 16*len(frames)
	for _, f := range frames {
		must(binary.Write(&out, binary.LittleEndian, [4]byte{byte(f.width), byte(f.height), 0, 0}))
		must(binary.Write(&out, binary.LittleEndian, [2]uint16{1, 32}))
		must(binary.Write(&out, binary.LittleEndian, [2]uint32{uint32(len(f.data)), uint32(offsetBytes)}))
		offsetBytes += len(f.data)
	}
	for _, f := range frames {
		_, err = out.Write(f.data)
		must(err)
	}
	must(os.WriteFile("internal/ui/assets/exeggscape.ico", out.Bytes(), 0644))
	fmt.Printf("Created Exeggscape icon: %d frames; original %dx%d badge preserved verbatim\n", len(frames), src.Bounds().Dx(), src.Bounds().Dy())
}

// Area sampling averages premultiplied color channels, preserving transparent
// edges without adding a background color or cropping any original artwork.
func resample(src image.Image, n int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, n, n))
	scale := float64(src.Bounds().Dx()) / float64(n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			x0, x1 := float64(x)*scale, float64(x+1)*scale
			y0, y1 := float64(y)*scale, float64(y+1)*scale
			var red, green, blue, alpha, area float64
			for sy := int(math.Floor(y0)); sy < int(math.Ceil(y1)); sy++ {
				for sx := int(math.Floor(x0)); sx < int(math.Ceil(x1)); sx++ {
					weight := (math.Min(x1, float64(sx+1)) - math.Max(x0, float64(sx))) * (math.Min(y1, float64(sy+1)) - math.Max(y0, float64(sy)))
					r, g, b, a := src.At(sx, sy).RGBA()
					red += float64(r) * weight
					green += float64(g) * weight
					blue += float64(b) * weight
					alpha += float64(a) * weight
					area += weight
				}
			}
			channel := func(v float64) byte { return byte(math.Round(v / area / 257)) }
			dst.SetRGBA(x, y, color.RGBA{channel(red), channel(green), channel(blue), channel(alpha)})
		}
	}
	return dst
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
