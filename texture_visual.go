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

const textureVersion = "r037.1"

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
	// Alternate overlap with breathing room so three glyphs cannot fuse.
	var glyphs [letterCount]contourGlyph
	width, overlap := 0, rng.IntN(2)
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
			case i%2 != overlap:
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
	for i, g := range glyphs {
		g.x += (frameWidth - width) / 2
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

func renderTexture(answer string, seed uint64) (*image.Paletted, candidateFrame, error) {
	rng := rand.New(rand.NewPCG(seed, seed^0x3701face))
	f, err := textureMasks(answer, rng)
	if err != nil {
		return nil, f, err
	}
	var mask [candidatePixels]uint8
	for _, glyph := range f.Glyphs {
		for p, a := range glyph {
			mask[p] = max(mask[p], a)
		}
	}
	rect := image.Rect(0, 0, frameWidth, frameHeight)
	atlas := image.NewPaletted(rect, texturePalette)
	f.Image, f.Background = image.NewRGBA(rect), image.NewRGBA(rect)
	// Integer cyclic shears are bijections. Each carrier pair still owns two
	// distinct pixels after bending; even at a seam no pixel is overpainted.
	var vertical [frameWidth]int
	phase, drift := 2*math.Pi*rng.Float64(), 2*math.Pi*rng.Float64()
	for x := range vertical {
		t := 2 * math.Pi * float64(x) / frameWidth
		vertical[x] = frameHeight + int(math.Round(3.2*math.Sin(3*t+phase)+1.2*math.Sin(7*t+drift)))
	}
	slope := .75
	if rng.IntN(2) == 0 {
		slope = -slope
	}
	changed, total := 0, 0
	for v := range frameHeight {
		t := 2 * math.Pi * float64(v) / frameHeight
		shift := frameWidth + int(math.Round(slope*float64(v)+2*math.Sin(2*t+drift)+1.4*math.Cos(t+phase)))
		for u := 0; u < frameWidth; u += 2 {
			x := (u + shift) % frameWidth
			x1 := (x + 1) % frameWidth
			p := (v+vertical[x])%frameHeight*frameWidth + x
			q := (v+vertical[x1])%frameHeight*frameWidth + x1
			// 0110 -> 1001 is a half-cycle shift. Dither only straddling
			// pairs, never individual pixels: both choices cost one ink dot.
			left, right := mask[p] != 0, mask[q] != 0
			flip := left && right || left != right && rng.IntN(2) == 0
			for j, pos := range [2]int{p, q} {
				bg := uint8((u/2 + j) & 1)
				index := bg
				if flip {
					index ^= 1
				}
				if mask[pos] != 0 {
					total++
					if flip {
						changed++
					}
				}
				atlas.Pix[pos] = index
				f.Background.SetRGBA(pos%frameWidth, pos/frameWidth, texturePalette[bg].(color.RGBA))
				f.Image.SetRGBA(pos%frameWidth, pos/frameWidth, texturePalette[index].(color.RGBA))
			}
		}
	}
	f.FeatureRatio = float64(changed) / float64(max(1, total))
	f.RemovedRatio = 1 - f.FeatureRatio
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
