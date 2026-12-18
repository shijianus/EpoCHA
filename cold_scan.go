package main

import (
	"image"
	"math"
)

// Two consecutive slices belong to one position. A dissolve, including the
// last-to-first one, can therefore never contain more than two positions.
func coldScanSlice(f adaptiveFrame, step int, phase, offset float64) string {
	active := f.layers[step/2]
	partial := step%2 != 0
	var wave [frameHeight]int
	for y := range wave {
		wave[y] = int(math.Round(3 * math.Sin(float64(y)/15+offset+phase)))
	}
	left, right := active.bounds.Min.X-6, active.bounds.Max.X+6
	if partial {
		left = coldScanEdge(active, wave)
	}
	for y, shift := range wave {
		for x := range frameWidth {
			p := y*frameWidth + x
			edge := max(left-x-shift, x+shift-right)
			if edge <= 0 && active.ink[p] != 0 {
				continue
			}
			// Rebuild from unlettered paper, including the antialiased fringe.
			bg := f.background[p]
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
	reading := active.bounds.Inset(-2)
	if partial {
		// The trailing edge can mingle with the decoys. Keep the complete
		// view free of crossings, including small counters and dots.
		reading.Min.X = min(left+3, reading.Max.X)
	}
	coldScanStrokes(f, reading, phase, offset)
	return validateColdScan(f, step)
}

// Use the distribution of ink along the curved edge. Cutting a fixed number
// of columns can erase a narrow stem or miss the ink of a wide glyph.
func coldScanEdge(l adaptiveLayer, wave [frameHeight]int) int {
	var bins [frameWidth]int
	total := 0
	for p, a := range l.ink {
		if a >= 180 {
			bins[p%frameWidth+wave[p/frameWidth]]++
			total++
		}
	}
	removed := 0
	for x, n := range bins {
		removed += n
		if 4*removed >= total {
			return x + 1
		}
	}
	return frameWidth
}

func coldScanStrokes(f adaptiveFrame, reading image.Rectangle, phase, offset float64) {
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
						point := image.Pt(x+dx, y+dy)
						if dx*dx+dy*dy <= 4-layer && point.In(f.image.Rect) && !point.In(reading) {
							f.image.SetColorIndex(point.X, point.Y, uint8(11-layer))
						}
					}
				}
			}
		}
	}
}

func validateColdScan(f adaptiveFrame, step int) string {
	l := f.layers[step/2]
	if step%2 == 0 {
		// Core contrast alone would accept a filled counter or a bridged dot.
		b := l.bounds.Inset(-2)
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				p := y*frameWidth + x
				if l.ink[p] == 0 && f.image.Pix[p] != f.background[p] {
					return "scan-structure"
				}
			}
		}
	}
	core, visible := 0, 0
	for p, a := range l.ink {
		if a < 180 {
			continue
		}
		core++
		if adaptiveContrastTable[f.image.Pix[p]][f.background[p]] >= 4.5 {
			visible++
		}
	}
	if core == 0 || step%2 == 0 && visible*100 < core*88 {
		return "scan-support"
	}
	if step%2 != 0 && (visible*100 < core*50 || visible*100 > core*95) {
		return "scan-slice"
	}
	for i, other := range f.layers {
		if i == step/2 {
			continue
		}
		hiddenCore, hiddenDark := 0, 0
		for p, a := range other.ink {
			if a < 180 {
				continue
			}
			hiddenCore++
			if adaptiveContrastTable[f.image.Pix[p]][f.background[p]] >= 4.5 {
				hiddenDark++
			}
		}
		if hiddenCore > 0 && hiddenDark*100 > hiddenCore*30 {
			return "scan-decoy-clutter"
		}
	}
	return ""
}
