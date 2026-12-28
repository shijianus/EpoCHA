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

const textureVersion = "r037.4"

// Each light/dark pair has the same midpoint. Vary contrast, not average
// brightness, so a stroke is visible without comparing it to a blank image.
var texturePalette = func() color.Palette {
	p := make(color.Palette, 32)
	for i := range 16 {
		a := uint8(24 + 6*i)
		p[2*i] = color.RGBA{135 + a + 4, 135 + a, 135 + a - 10, 255}
		p[2*i+1] = color.RGBA{135 - a - 4, 135 - a, 135 - a + 10, 255}
	}
	return p
}()

var errTextureBounds = errors.New("texture layout out of bounds")

func textureMasks(answer string, rng *rand.Rand) (candidateFrame, error) {
	f := candidateFrame{Mode: "texture"}
	if !validTextAnswer(answer) {
		return f, errRejected
	}
	pool, err := fogMaskPool()
	if err != nil {
		return f, err
	}
	// Use Contour's gentler tilt even for unambiguous glyphs. A textured
	// stroke needs a clear gutter after rounding both edges to 2 px cells.
	var glyphs [letterCount]contourGlyph
	width := 0
	for i, c := range answer {
		style := rng.IntN(2)
		if ambiguousFogChar(byte(c)) || c == 'i' || c == 'j' {
			style = 0
		}
		mask := pool[strings.IndexRune(fogAlphabet, c)][style]
		g := contourShape(mask, true, rng.Float64()*2*math.Pi, rng)
		if g.box.Empty() || !g.box.In(g.mask.Rect.Inset(1)) || g.box.Dy() > 72 {
			return f, errTextureBounds
		}
		g.width = min(g.width, 35)
		if i > 0 {
			width += 6 + rng.IntN(3)
		}
		g.x = width
		width += g.width
		glyphs[i] = g
	}
	if width > frameWidth-12 {
		return f, errTextureBounds
	}
	var wave [frameWidth]float64
	phase, drift := 2*math.Pi*rng.Float64(), 2*math.Pi*rng.Float64()
	for x := range wave {
		wave[x] = 1.4*math.Sin(float64(x)/18+phase) + .55*math.Cos(float64(x)/8+drift)
	}
	margin := (frameWidth - width) / 2
	jitter := min(8, margin-6)
	left := margin + rng.IntN(2*jitter+1) - jitter
	for i, g := range glyphs {
		g.x += left
		ink := contourProject(g, &wave)
		if ink.span.Empty() || !ink.span.In(image.Rect(3, 3, frameWidth-3, frameHeight-3)) {
			return f, errTextureBounds
		}
		f.Glyphs[i] = ink.body
		for p, a := range ink.body {
			if a < 128 {
				ink.body[p] = 0
			}
		}
	}
	return f, nil
}

type textureCells [frameHeight / 2][frameWidth / 2]uint8

func textureDrift(rng *rand.Rand, step int) func(int, int) float64 {
	stride := frameWidth/2/step + 2
	nodes := make([]float64, stride*(frameHeight/2/step+2))
	for i := range nodes {
		nodes[i] = 2*rng.Float64() - 1
	}
	// Zero slope at the knots keeps the grid itself out of the phase contours.
	blend := func(a, b float64, i int) float64 {
		t := float64(i%step) / float64(step)
		return a + (b-a)*t*t*(3-2*t)
	}
	return func(x, y int) float64 {
		p := y/step*stride + x/step
		top := blend(nodes[p], nodes[p+1], x)
		bottom := blend(nodes[p+stride], nodes[p+stride+1], x)
		return blend(top, bottom, y)
	}
}

func textureCarrier(seed uint64) textureCells {
	// The paper must not depend on how many glyph edges consumed randomness.
	rng := rand.New(rand.NewPCG(seed, seed^0x3703face))
	coarse := textureDrift(rng, 6+rng.IntN(3))
	fine := textureDrift(rng, 3+rng.IntN(2))
	var cells textureCells
	for y := range cells {
		for x := range cells[y] {
			grain := fine(x, y)
			bend := 1.45*coarse(x, y) + .32*grain
			crest := max(0., grain)
			strength := uint8(math.Round(2 + 2*grain + 4*crest*crest*crest*crest))
			cells[y][x] = 2*strength | uint8((x+y+int(math.Floor(bend)))&1)
		}
	}
	return cells
}

func texturePhases(f *candidateFrame, rng *rand.Rand) (textureCells, error) {
	var mask [candidatePixels]uint8
	for _, glyph := range f.Glyphs {
		for p, a := range glyph {
			mask[p] = max(mask[p], a)
		}
	}
	var phase textureCells
	total, boundary := 0, 0
	for p, a := range mask {
		if a == 0 {
			continue
		}
		x, y := p%frameWidth, p/frameWidth
		phase[y/2][x/2]++
		total++
		if candidateMorph(mask[:], x, y, 1, false) == 0 {
			boundary++
		}
	}
	// Only mixed cells can change the outline. Prefer to drop a one-pixel
	// sliver over a nearly full cell, breaking ties independently of the weave.
	var seams [4][]image.Point
	for y, row := range phase {
		for x, n := range row {
			if n > 0 && n < 4 {
				seams[n] = append(seams[n], image.Pt(x, y))
			}
		}
	}
	target := (boundary*(16+rng.IntN(4)) + 50) / 100
	removed := 0
	for n := 1; n < len(seams) && removed < target; n++ {
		band := seams[n]
		rng.Shuffle(len(band), func(i, j int) { band[i], band[j] = band[j], band[i] })
		for _, cell := range band {
			phase[cell.Y][cell.X] = 0
			removed += n
			if removed >= target {
				break
			}
		}
	}
	if boundary == 0 || removed*100 < 15*boundary || removed*100 > 20*boundary {
		return phase, errTextureBounds
	}
	f.RemovedRatio = float64(removed) / float64(total)
	f.FeatureRatio = 1 - f.RemovedRatio
	return phase, nil
}

func renderTexture(answer string, seed uint64) (*image.Paletted, candidateFrame, error) {
	rng := rand.New(rand.NewPCG(seed, seed^0x3701face))
	f, err := textureMasks(answer, rng)
	if err != nil {
		return nil, f, err
	}
	phase, err := texturePhases(&f, rng)
	if err != nil {
		return nil, f, err
	}
	carrier := textureCarrier(seed)
	rect := image.Rect(0, 0, frameWidth, frameHeight)
	atlas := image.NewPaletted(rect, texturePalette)
	f.Image, f.Background = image.NewRGBA(rect), image.NewRGBA(rect)
	// Only the low bit selects a diagonal. Choose one contrast for all
	// four pixels, including partially covered cells along the outline.
	for y, row := range phase {
		for x, coverage := range row {
			paper := carrier[y][x]
			ink := paper
			if coverage != 0 {
				strength := 1 + 3*coverage + paper/6
				ink = 2*strength | (paper&1 ^ 1)
			}
			for dy := range 2 {
				for dx := range 2 {
					u, v := 2*x+dx, 2*y+dy
					flip := uint8(dx ^ dy)
					atlas.Pix[v*frameWidth+u] = ink ^ flip
					f.Background.SetRGBA(u, v, texturePalette[paper^flip].(color.RGBA))
					f.Image.SetRGBA(u, v, texturePalette[ink^flip].(color.RGBA))
				}
			}
		}
	}
	return atlas, f, nil
}

// Bilinear downsampling can cancel alternating pixels. Check contrast after
// interpolation at the 220×80 pixel centers, not just the source amplitudes.
func textureSmallContrast(im *image.RGBA, glyph []uint8, box image.Rectangle) bool {
	box = box.Inset(-3)
	ink, paper, n, m := 0, 0, 0, 0
	for y := range 80 {
		v := 12*y + 1
		cy := (v + 5) / 10
		if cy < box.Min.Y || cy >= box.Max.Y {
			continue
		}
		for x := range 220 {
			u := 12*x + 1
			cx := (u + 5) / 10
			if cx < box.Min.X || cx >= box.Max.X {
				continue
			}
			sum := 0
			for dy, wy := range [2]int{10 - v%10, v % 10} {
				for dx, wx := range [2]int{10 - u%10, u % 10} {
					sum += wx * wy * (int(im.RGBAAt(u/10+dx, v/10+dy).G) - 135)
				}
			}
			if glyph[cy*frameWidth+cx] != 0 {
				ink += max(sum, -sum)
				n++
			} else {
				paper += max(sum, -sum)
				m++
			}
		}
	}
	return n > 0 && m > 0 && int64(ink)*int64(m) >= int64(paper+1600*m)*int64(n)
}

func validateTexture(f candidateFrame) string {
	if candidateValidate(f) != nil {
		return "texture-geometry"
	}
	strength := func(x, y int) int {
		return int(math.Abs(float64(f.Image.RGBAAt(x, y).G) - 135))
	}
	last := 0
	for _, glyph := range f.Glyphs {
		total, ink, small := 0, 0, 0
		var box image.Rectangle
		for p, a := range glyph {
			if a == 0 {
				continue
			}
			x, y := p%frameWidth, p/frameWidth
			box = box.Union(image.Rect(x, y, x+1, y+1))
			total++
			ink += strength(x, y)
			if x%6 != 2 && y%6 != 2 && f.Image.RGBAAt(x, y) != f.Background.RGBAAt(x, y) {
				small++
			}
		}
		left, right := box.Min.X&^1, (box.Max.X-1)|1
		if left-last < 4 || small < 55 {
			return "texture-fusion"
		}
		last = right + 1
		// Sample both gutters in the final raster, not the unshifted carrier.
		paper := 0
		for y := range frameHeight {
			paper += strength(left-1, y) + strength(right+1, y)
		}
		if ink*2*frameHeight < (paper+36*2*frameHeight)*total {
			return "texture-contrast"
		}
		if !textureSmallContrast(f.Image, glyph, box) {
			return "texture-small-contrast"
		}
	}
	return ""
}

func textureAtlas(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, renderReport, error) {
	report := renderReport{Reasons: map[string]int{}}
	if level != "hell" || !validTextAnswer(answer) {
		return nil, report, errRejected
	}
	for attempt := range 4 {
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		report.Attempts++
		atlas, frame, err := renderTexture(answer, seed+uint64(attempt)*0x9e3779b97f4a7c15)
		if err == errTextureBounds {
			report.Reasons["texture-bounds"]++
			continue
		}
		if err != nil {
			return nil, report, err
		}
		if reason := validateTexture(frame); reason != "" {
			report.Reasons[reason]++
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		return atlas, report, nil
	}
	return nil, report, errors.New("texture quality rejected")
}
