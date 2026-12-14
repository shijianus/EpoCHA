package main

import "math"

// Adjacent slices share one letter: A, AB, B, BC, ..., EF, F, F.
// Even during a dissolve, the browser can only combine two positions.
func coldScanSlice(f adaptiveFrame, step int, phase, offset float64) {
	first, last := step/2, min(5, (step+1)/2)
	left, right := f.layers[first], f.layers[last]
	center := float64(left.bounds.Min.X+right.bounds.Max.X) / 2
	radius := float64(right.bounds.Max.X-left.bounds.Min.X)/2 + 5
	for y := range 96 {
		wave := 4 * math.Sin(float64(y)/20+offset+phase)
		for x := range 264 {
			p := y*264 + x
			if left.ink[p] != 0 || right.ink[p] != 0 {
				continue
			}
			// Discard hidden ink even at antialiased edges. No alpha channel or
			// low-contrast copy of the other four or five letters leaves the server.
			bg := f.background[p]
			edge := math.Abs(float64(x)-center+wave) - radius
			switch {
			case edge > 15:
				bg = min(5, bg+3)
			case edge > 7:
				bg = min(5, bg+2)
			case edge > 2:
				bg++
			case edge > 0:
				bg = 15
			}
			f.image.Pix[p] = bg
		}
	}
	// Short round-ended strokes share the glyph palette. Their paths are
	// independent of hidden outlines, so they cannot stencil those outlines.
	for layer := range 2 {
		t := phase + offset
		if layer == 1 {
			t = offset - 2*phase
		}
		for i := range 9 {
			u := float64(2*i+layer)*2.37 + offset
			cx := 13 + 28*float64(i) + 11*float64(layer) + 10*math.Sin(t+u)
			cy := 48 + 24*math.Sin(u) + 7*math.Cos(t+u)
			angle := u + .45*math.Sin(t)
			sin, cos := math.Sincos(angle)
			for j := -6; j <= 6; j++ {
				d, bend := float64(j), float64(j*j)*.055
				x := int(math.Round(cx + d*cos - bend*sin))
				y := int(math.Round(cy + d*sin + bend*cos))
				for dy := -2; dy <= 2; dy++ {
					for dx := -2; dx <= 2; dx++ {
						if dx*dx+dy*dy <= 4-layer && x+dx >= 0 && x+dx < 264 {
							f.image.Pix[(y+dy)*264+x+dx] = uint8(11 - layer)
						}
					}
				}
			}
		}
	}
}
