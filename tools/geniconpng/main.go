//go:build ignore

// Regenerates assets/icon.png: a 32x32 blue droplet on a transparent
// background. Kept as source (run via `go run tools/geniconpng/main.go`)
// rather than shipping only a binary blob, so the tray icon's provenance is
// auditable and reproducible instead of an opaque asset nobody can touch.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const size = 32

func inDroplet(x, y float64) bool {
	// Circle (the bulb of the drop) plus a triangular tip above it.
	cx, cy, r := 16.0, 20.0, 10.0
	dx, dy := x-cx, y-cy
	if dx*dx+dy*dy <= r*r {
		return true
	}
	// Tip: narrows linearly from the circle's top up to the peak.
	tipTopY, tipBottomY := 4.0, cy-1.0
	if y < tipBottomY && y >= tipTopY {
		t := (y - tipTopY) / (tipBottomY - tipTopY) // 0 at peak, 1 at base
		halfWidth := r * t * 0.9
		return math.Abs(x-cx) <= halfWidth
	}
	return false
}

func main() {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	blue := color.NRGBA{R: 0x2b, G: 0x8c, B: 0xd9, A: 0xff}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if inDroplet(float64(x)+0.5, float64(y)+0.5) {
				img.SetNRGBA(x, y, blue)
			}
		}
	}
	f, err := os.Create("assets/icon.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
