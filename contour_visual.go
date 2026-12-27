package main

import (
	"context"
	"errors"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"
)

const contourVersion = "r036.3"

var errContourBounds = errors.New("contour layout out of bounds")

// A shared ramp keeps grain and antialiasing inside the single-frame PNG budget.
var contourPalette = func() color.Palette {
	p := make(color.Palette, 128)
	wash := color.RGBA{164, 201, 202, 255}
	for i := range p {
		if i < 32 {
			p[i] = candidateBlend(color.RGBA{252, 248, 236, 255}, wash, float64(i)/32)
		} else {
			p[i] = candidateBlend(wash, color.RGBA{15, 35, 55, 255}, float64(i-32)/95)
		}
	}
	return p
}()

type contourGlyph struct {
	mask         *image.Alpha
	box          image.Rectangle
	x, dy, width int
	protected    bool
}

func contourShape(mask fogMask, protected bool, phase float64, rng *rand.Rand) contourGlyph {
	signed := func() float64 { return rng.Float64()*2 - 1 }
	angle := 23 * signed()
	shear := .13 * signed()
	if protected {
		angle *= .55
		shear *= .5
	}
	sin, cos := math.Sincos(angle * math.Pi / 180)
	sy := 1.12 + .07*signed()
	sx := sy * (1.13 + .09*signed())
	mx, my := float64(mask.sharp.Rect.Dx()-1)/2, float64(mask.sharp.Rect.Dy()-1)/2
	// Keep natural x-height and descenders. Measure actual warped ink, not the
	// font advance or the padded source rectangle, before choosing neighbours.
	dy := int(math.Round(66 + 4.5*signed() + (my-mask.baseline)*sy - 43.5))
	g := contourGlyph{mask: image.NewAlpha(image.Rect(0, 0, 88, 88)), protected: protected}
	for y := range 88 {
		v := float64(y) - 43.5
		wave := 2.3 * math.Sin(float64(y+dy)/10+phase)
		for x := range 88 {
			u := float64(x) - 43.5 - wave
			px := mx + (u*cos+v*(sin+shear))/sx
			py := my + (v*cos-u*sin)/sy
			a := uint8(255*sampleFogAlpha(mask.sharp, px, py) + .5)
			g.mask.Pix[y*88+x] = a
			if a > 24 {
				g.box = g.box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	g.width = min(39, max(21, g.box.Dx()))
	g.dy = max(12-g.box.Min.Y, min(84-g.box.Max.Y, dy))
	return g
}

func contourCurves(rng *rand.Rand) *image.Alpha {
	lines := image.NewAlpha(image.Rect(0, 0, frameWidth, frameHeight))
	stroke := func(a, b, c, d float64) {
		radius := .95 + .23*rng.Float64()
		var last brushPoint
		for x := 6; x < frameWidth-6; x++ {
			t := float64(x-6) / (frameWidth - 13)
			u := 1 - t
			y := 48 + a*u*u*u + 3*b*u*u*t + 3*c*u*t*t + d*t*t*t
			next := brushPoint{float64(x) + .5, y, radius}
			if x > 6 {
				brushSegment(lines, last, next)
			}
			last = next
		}
	}
	var bends float64
	for _, direction := range []float64{-1, 1} {
		a, b := 14+13*rng.Float64(), 18+14*rng.Float64()
		c, d := 18+14*rng.Float64(), 14+13*rng.Float64()
		bend := (rng.Float64()*2 - 1) * 18
		bends += bend
		stroke(direction*a, direction*b+bend, -direction*c+bend, -direction*d)
	}
	// Counter-bend away from the pair so the middle of the row doesn't
	// accumulate all three strokes at a single crossing.
	bias := -math.Copysign(14+6*rng.Float64(), bends)
	swing := 36 + 12*rng.Float64()
	if rng.IntN(2) == 0 {
		swing = -swing
	}
	stroke(10*rng.Float64()-5, bias+swing, bias-swing, 10*rng.Float64()-5)
	return lines
}

type contourInk struct {
	body      []uint8
	span      image.Rectangle
	shift     int
	protected bool
}

func contourProject(g contourGlyph, wave *[frameWidth]float64) contourInk {
	ink := contourInk{body: make([]uint8, candidatePixels), protected: g.protected}
	for x := g.x - 1; x <= g.x+g.width; x++ {
		px := float64(g.box.Min.X) - .5 + (float64(x-g.x)+.5)*float64(g.box.Dx())/float64(g.width)
		for y := 6; y < frameHeight-6; y++ {
			py := float64(y-g.dy) - wave[x]
			a := uint8(255*sampleFogAlpha(g.mask, px, py) + .5)
			ink.body[y*frameWidth+x] = a
			if a >= 128 {
				ink.span = ink.span.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	// A radius-one outline adds a strong pixel at each extreme. Move the
	// sampled layer as a unit: resampling the wave would change those bounds.
	if !ink.span.Empty() {
		ink.span = ink.span.Inset(-1)
	}
	return ink
}

func contourOutline(g contourInk, cover, core []uint8, rng *rand.Rand) ([]uint8, int, int) {
	edge := make([]uint8, candidatePixels)
	var cuts []int
	count, removed := 0, 0
	for x := g.span.Min.X - 2; x < g.span.Max.X+2; x++ {
		for y := 5; y < frameHeight-5; y++ {
			p := y*frameWidth + x
			q := p + g.shift
			inner := candidateMorph(g.body, x, y, 1, false)
			edge[q] = candidateMorph(g.body, x, y, 1, true) - inner
			cover[q] = max(cover[q], g.body[p])
			core[q] = max(core[q], inner)
			if edge[q] >= 128 {
				count++
				rel := y - g.span.Min.Y
				if !g.protected && x > g.span.Min.X+1 && x < g.span.Max.X-2 && rel > g.span.Dy()/4 && rel < 3*g.span.Dy()/4 {
					cuts = append(cuts, q)
				}
			}
		}
	}
	// A short opening in one outline, never a full-width band through both sides.
	if len(cuts) > 0 {
		p := cuts[rng.IntN(len(cuts))]
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				q := p + dy*frameWidth + dx
				if edge[q] >= 128 {
					removed++
				}
				edge[q] = 0
			}
		}
	}
	return edge, count, removed
}

func renderContour(answer string, seed uint64) (*image.Paletted, candidateFrame, error) {
	f := candidateFrame{Mode: "contour"}
	if !validTextAnswer(answer) {
		return nil, f, errRejected
	}
	pool, err := fogMaskPool()
	if err != nil {
		return nil, f, err
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x3601c0de))
	phase, drift := 2*math.Pi*rng.Float64(), 2*math.Pi*rng.Float64()
	var glyphs [letterCount]contourGlyph
	width := 0
	for i, c := range answer {
		styles := pool[strings.IndexRune(fogAlphabet, c)]
		protected := strings.ContainsRune("0Oo1Iilj", c)
		style := rng.IntN(3)
		if protected {
			style = 0
		} else if len(styles) > 3 && !ambiguousFogChar(byte(c)) && rng.IntN(3) == 0 {
			style = 3 + rng.IntN(len(styles)-3)
		}
		g := contourShape(styles[style], protected, phase, rng)
		if g.box.Empty() || !g.box.In(g.mask.Rect.Inset(1)) || g.box.Dy() > 72 {
			return nil, f, errContourBounds
		}
		if i > 0 {
			// This position only selects a region of the continuous wave.
			width -= min(g.width, glyphs[i-1].width) / 7
		}
		g.x = width
		width += g.width
		glyphs[i] = g
	}
	var wave [frameWidth]float64
	for x := range wave {
		wave[x] = 3.1*math.Sin(float64(x)/19+drift) + .9*math.Cos(float64(x)/8+phase)
	}
	var layers [letterCount]contourInk
	pen := 0
	for i, g := range glyphs {
		g.x += (frameWidth - width) / 2
		ink := contourProject(g, &wave)
		if ink.span.Dx() < 10 || !ink.span.In(image.Rect(2, 2, frameWidth-2, frameHeight-2)) {
			return nil, f, errContourBounds
		}
		if i > 0 {
			prev := layers[i-1]
			n := min(prev.span.Dx(), ink.span.Dx())
			lo, hi := (n+9)/10, n/4
			if prev.protected || ink.protected {
				hi = max(lo, n/6)
			}
			pen -= lo + rng.IntN(hi-lo+1)
		}
		ink.shift = pen - ink.span.Min.X
		pen += ink.span.Dx()
		layers[i] = ink
	}
	if pen > frameWidth-12 {
		return nil, f, errContourBounds
	}
	cover, core := make([]uint8, candidatePixels), make([]uint8, candidatePixels)
	strokes, broken := 0, 0
	for i, ink := range layers {
		ink.shift += (frameWidth - pen) / 2
		edge, n, removed := contourOutline(ink, cover, core, rng)
		f.Glyphs[i] = edge
		strokes += n
		broken += removed
	}
	lines := contourCurves(rng)
	atlas := image.NewPaletted(lines.Bounds(), contourPalette)
	f.Background = image.NewRGBA(lines.Bounds())
	f.Image = image.NewRGBA(lines.Bounds())
	total, hollow := 0, 0
	for y := range frameHeight {
		v := float64(y)
		for x := range frameWidth {
			u, p := float64(x), y*frameWidth+x
			grain := rng.IntN(4) - rng.IntN(4)
			wash := 7*math.Sin(u/31+v/29+phase) + 4*math.Cos(v/14-u/41+drift)
			fiber := math.Sin(.43*v+.13*u+wave[x]) + math.Cos(.32*u-.19*v+phase)
			paper := 14 + wash + 6*max(0., fiber-1)
			pen := 112 + 9*math.Sin(u/23+drift) + 3*math.Cos(v/11+phase)
			// Curves share the ink ramp but recede inside strokes. Include them in
			// the comparison background so a decoy cannot count as readable ink.
			line := float64(lines.Pix[p]) / 255 * (1 - .84*float64(cover[p])/255)
			back := paper + (pen-paper)*line
			var alpha uint8
			for _, edge := range f.Glyphs {
				alpha = max(alpha, edge[p])
			}
			index := func(t float64) uint8 { return uint8(max(0, min(127, int(t+.5)+grain))) }
			bg := index(back)
			fg := index(back + (pen-back)*float64(alpha)/255)
			atlas.Pix[p] = fg
			f.Background.SetRGBA(x, y, contourPalette[bg].(color.RGBA))
			f.Image.SetRGBA(x, y, contourPalette[fg].(color.RGBA))
			if cover[p] >= 128 {
				total++
				if core[p] >= 160 && fg < 55 {
					hollow++
				}
			}
		}
	}
	f.FeatureRatio = float64(hollow) / float64(max(1, total))
	f.RemovedRatio = float64(broken) / float64(max(1, strokes))
	return atlas, f, nil
}

func validateContour(f candidateFrame) string {
	if candidateValidate(f) != nil || f.RemovedRatio > .08 {
		return "contour-geometry"
	}
	prevLeft, prevRight := 0, 0
	for i, edge := range f.Glyphs {
		left, right := frameWidth, 0
		strong, shared, small := 0, 0, 0
		for p, a := range edge {
			if a < 128 {
				continue
			}
			strong++
			x, y := p%frameWidth, p/frameWidth
			left, right = min(left, x), max(right, x)
			if i > 0 && f.Glyphs[i-1][p] >= 128 || i+1 < letterCount && f.Glyphs[i+1][p] >= 128 {
				shared++
				continue
			}
			// Pixel centres at 220×80 map to source offsets 0,1,3,4,5 of each six.
			if x%6 != 2 && y%6 != 2 && int(f.Background.RGBAAt(x, y).G)-int(f.Image.RGBAAt(x, y).G) >= 75 {
				small++
			}
		}
		if strong < 90 || small < 55 || shared*100 > strong*22 {
			return "contour-fusion"
		}
		if i > 0 {
			n := min(prevRight-prevLeft, right-left) + 1
			overlap := prevRight - left + 1
			if overlap*10 < n || overlap*4 > n {
				return "contour-spacing"
			}
		}
		prevLeft, prevRight = left, right
	}
	return ""
}

func contourAtlas(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, renderReport, error) {
	report := renderReport{Reasons: map[string]int{}}
	if level != "hell" || !validTextAnswer(answer) {
		return nil, report, errRejected
	}
	for attempt := range 4 {
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		report.Attempts++
		atlas, frame, err := renderContour(answer, seed+uint64(attempt)*0x9e3779b97f4a7c15)
		if err == errContourBounds {
			report.Reasons["contour-bounds"]++
			continue
		}
		if err != nil {
			return nil, report, err
		}
		if reason := validateContour(frame); reason != "" {
			report.Reasons[reason]++
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		return atlas, report, nil
	}
	return nil, report, errors.New("contour quality rejected")
}
