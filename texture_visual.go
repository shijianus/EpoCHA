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

const textureVersion = "r037.3"

var texturePalette = color.Palette{color.RGBA{238, 232, 220, 255}, color.RGBA{32, 38, 50, 255}}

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
	// Reuse only the warped *body*, before Contour adds outlines or curves.
	// Each bit joins neighbouring projections. No two set bits touch, so
	// the schedule is not locked to alternating slots or three-way joins.
	layouts := [...]int{0b00101, 0b01001, 0b10001, 0b01010, 0b10010, 0b10100, 0b10101}
	overlap := layouts[rng.IntN(len(layouts))]
	var glyphs [letterCount]contourGlyph
	width := 0
	for i, c := range answer {
		protected := ambiguousFogChar(byte(c)) || c == 'i' || c == 'j'
		style := rng.IntN(2)
		if protected {
			style = 0
		}
		mask := pool[strings.IndexRune(fogAlphabet, c)][style]
		g := contourShape(mask, protected, rng.Float64()*2*math.Pi, rng)
		if g.box.Empty() || !g.box.In(g.mask.Rect.Inset(1)) || g.box.Dy() > 72 {
			return f, errTextureBounds
		}
		if i > 0 {
			switch {
			case overlap&(1<<(i-1)) == 0:
				width += 4 + rng.IntN(3)
			case protected || glyphs[i-1].protected:
				width--
			default:
				width -= 2 + rng.IntN(3)
			}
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
		wave[x] = 2.8*math.Sin(float64(x)/18+phase) + 1.1*math.Cos(float64(x)/8+drift)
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
			bend := 1.45*coarse(x, y) + .32*fine(x, y)
			cells[y][x] = uint8((x + y + int(math.Floor(bend))) & 1)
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
			if n == 0 {
				continue
			}
			if n < 4 {
				seams[n] = append(seams[n], image.Pt(x, y))
			}
			phase[y][x] = 1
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
	// 01/10 and 10/01 have equal mass and centroid. Exchanging diagonals
	// preserves both row and column sums, including at the edge of a glyph.
	for p := range atlas.Pix {
		x, y := p%frameWidth, p/frameWidth
		bg := carrier[y/2][x/2] ^ uint8((x+y)&1)
		atlas.Pix[p] = bg ^ phase[y/2][x/2]
		f.Background.SetRGBA(x, y, texturePalette[bg].(color.RGBA))
		f.Image.SetRGBA(x, y, texturePalette[atlas.Pix[p]].(color.RGBA))
	}
	return atlas, f, nil
}

func validateTexture(f candidateFrame) string {
	if candidateValidate(f) != nil {
		return "texture-geometry"
	}
	for i, glyph := range f.Glyphs {
		total, shared, small := 0, 0, 0
		for p, a := range glyph {
			if a == 0 {
				continue
			}
			total++
			if i > 0 && f.Glyphs[i-1][p] != 0 || i+1 < letterCount && f.Glyphs[i+1][p] != 0 {
				shared++
				continue
			}
			x, y := p%frameWidth, p/frameWidth
			// Count only independent phase changes surviving the 220×80 grid.
			if x%6 != 2 && y%6 != 2 && f.Image.RGBAAt(x, y) != f.Background.RGBAAt(x, y) {
				small++
			}
		}
		if shared*100 > 12*total || small < 55 {
			return "texture-fusion"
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
