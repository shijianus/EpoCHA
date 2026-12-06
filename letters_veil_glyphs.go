package main

import (
	"image"
	"math"
	"strings"
	"sync"
)

// Each pair is an x/y point on a 0–9 grid. A slash lifts the brush.
// The strokes retain the counters, crossbars and terminals that distinguish
// similar letters when their other proportions change.
var veilStrokes = [26]string{
	/* A */ "09 17 35 42 50 63 75 89 / 16 45 76",
	/* B */ "10 11 15 19 / 10 40 62 73 54 15 / 15 55 86 88 69 19",
	/* C */ "82 61 41 22 13 06 17 39 68 87",
	/* D */ "19 15 10 31 61 83 85 77 59 19",
	/* E */ "80 51 10 14 19 49 88 / 14 43 74",
	/* F */ "19 15 20 50 90 / 14 43 63",
	/* G */ "82 61 31 12 04 07 28 59 78 86 85 55",
	/* H */ "11 15 28 29 / 80 74 78 89 / 15 43 74",
	/* I */ "11 50 81 / 50 45 48 59 / 19 48 89",
	/* J */ "40 70 90 / 70 76 68 49 29 08 06",
	/* K */ "10 14 28 19 / 81 53 14 55 66 88",
	/* L */ "20 14 15 29 59 87",
	/* M */ "09 12 21 34 46 62 72 88 99",
	/* N */ "09 15 10 32 54 77 89 84 90",
	/* O */ "51 30 12 04 07 29 59 78 87 85 73 51",
	/* P */ "19 15 10 40 72 84 65 45 15",
	/* Q */ "51 30 12 04 07 29 49 68 87 85 73 51 / 56 67 89",
	/* R */ "19 15 10 40 72 84 65 45 15 / 45 67 99",
	/* S */ "81 50 31 13 35 65 87 78 59 29 08",
	/* T */ "01 50 92 / 50 44 36 49",
	/* U */ "10 15 17 28 49 68 77 84 80",
	/* V */ "01 25 38 49 65 72 91",
	/* W */ "00 15 28 39 55 67 78 85 90",
	/* X */ "10 33 54 76 89 / 81 63 55 37 19",
	/* Y */ "01 24 45 63 91 / 45 57 49",
	/* Z */ "11 50 82 63 46 27 19 59 88",
}

const veilGlyphVariants = 4

var veilBrushGlyphs = sync.OnceValue(func() [26][veilGlyphVariants]*image.Alpha {
	var forms [26][veilGlyphVariants]*image.Alpha
	for letter, strokes := range veilStrokes {
		for style := range veilGlyphVariants {
			forms[letter][style] = paintVeilGlyph(strokes, style)
		}
	}
	return forms
})

type brushPoint struct {
	x, y, radius float64
}

func paintVeilGlyph(strokes string, style int) *image.Alpha {
	mask := image.NewAlpha(image.Rect(0, 0, 42, 56))
	phase := float64(style)*1.7 + .35
	for i, stroke := range strings.Split(strokes, "/") {
		var points []brushPoint
		for _, pair := range strings.Fields(stroke) {
			x, y := float64(pair[0]-'0')/9, float64(pair[1]-'0')/9
			// Moving the joints and stroke widths together changes the
			// letter's silhouette even in the reduced-motion frame.
			bend := (2*math.Sin(y*5.2+phase) + 1.1*math.Cos(y*8-phase)) * (.65 + .35*x)
			lift := 2.4 * math.Sin(x*4.3-y*3.1+phase)
			points = append(points, brushPoint{
				x:      7 + 28*x + bend,
				y:      7 + 42*y + lift,
				radius: 2.60 + .57*math.Sin(x*4.7+y*6.2+phase+float64(i)),
			})
		}
		for j := 1; j < len(points); j++ {
			brushSegment(mask, points[j-1], points[j])
		}
	}
	return mask
}

func brushSegment(mask *image.Alpha, a, b brushPoint) {
	dx, dy := b.x-a.x, b.y-a.y
	lengthSquared := dx*dx + dy*dy
	if lengthSquared == 0 {
		return
	}
	padding := max(a.radius, b.radius) + 1
	left, right := max(0, int(math.Floor(min(a.x, b.x)-padding))), min(mask.Rect.Dx(), int(math.Ceil(max(a.x, b.x)+padding)))
	top, bottom := max(0, int(math.Floor(min(a.y, b.y)-padding))), min(mask.Rect.Dy(), int(math.Ceil(max(a.y, b.y)+padding)))
	for y := top; y < bottom; y++ {
		offset := mask.PixOffset(left, y)
		for x := left; x < right; x++ {
			px, py := float64(x)+.5-a.x, float64(y)+.5-a.y
			t := min(1, max(0, (px*dx+py*dy)/lengthSquared))
			radius := a.radius + t*(b.radius-a.radius)
			coverage := min(1, max(0, radius+.5-math.Hypot(px-t*dx, py-t*dy)))
			mask.Pix[offset] = max(mask.Pix[offset], uint8(coverage*255+.5))
			offset++
		}
	}
}
