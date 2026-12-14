package main

import "math"

// The central fold stays inside the shared x-height. The other two can
// wander across ascenders and descenders without carrying the whole effect.
func surfaceColumn(f *adaptiveFrame, x int, phase float64) {
	u := float64(x)
	bend := math.Sin(u/24 + phase)
	cross := math.Sin(u/13 - phase*1.7)
	center := 50 + 4.6*bend + 2.6*cross
	width := 6.9 + 1.9*math.Cos(u/18-phase) + .9*math.Sin(u/9+phase)
	crest := 20 + 9*math.Cos(u/32+phase) - 4*cross
	trough := 78 + 8*math.Sin(u/27-phase) + 4*cross
	for y := 0; y < 96; y++ {
		v := float64(y)
		a := math.Sin(u/12 + v/17 + phase)
		b := math.Cos(v/6 - u/23 + phase*1.3)
		line := math.Abs(v-center) - width
		top := math.Abs(v-crest) - (3.3 + 2.8*math.Sin(u/28-phase))
		bottom := math.Abs(v-trough) - (3.6 + 2.5*math.Cos(u/26+phase))
		distance := min(line, top, bottom)
		// Offset contour lines follow the folds, while the broader washes
		// cross them at a different angle on both sides of the boundary.
		wash := .95*a + .75*b + .55*math.Sin(distance*.85+cross)
		shade := uint8(max(0, min(3, int(2+wash))))
		bg := shade
		switch {
		case distance < -1:
			bg = 9 + shade
		case distance < 0:
			bg = 8
		case distance < 1.2:
			bg = 4
		case math.Abs(distance-4-1.5*a) < .65:
			bg = 5
		}
		f.background[y*264+x] = bg
	}
}

func surfaceOffset(g adaptiveGlyph, y float64, dark bool) (float64, float64) {
	sign := 1.
	if math.Cos(g.phase) < 0 {
		sign = -1
	}
	// Keep a stem partly connected even at the narrowest fitted width.
	dx := sign * min(2.35, 2.55*g.sx) * (.92 + .14*math.Sin(y/6+g.phase))
	dy := .65 * math.Sin(y/10+g.phase)
	if !dark {
		return -.22 * dx, -.3 * dy
	}
	return dx, dy
}

func validateSurface(f adaptiveFrame) string {
	for _, l := range f.layers {
		light, dark := 0, 0
		for p, a := range l.ink {
			if a >= 180 {
				if f.background[p] >= 8 {
					dark++
				} else {
					light++
				}
			}
		}
		if min(light, dark) < max(8, (light+dark)/10) {
			return "polarity-support"
		}
	}
	return ""
}
