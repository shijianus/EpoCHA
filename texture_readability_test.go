package main

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// A viewer only sees the finished PNG, never the renderer's blank carrier.
// Measure the weakest glyph against its own surrounding paper. Sample the
// signed luminance before taking the absolute value: scaling can cancel it.
func textureContrast(t *testing.T, im *image.Paletted, f candidateFrame, w, h int) float64 {
	t.Helper()
	var gray [candidatePixels]float64
	for p, index := range im.Pix {
		gray[p] = float64(color.GrayModel.Convert(im.Palette[index]).(color.Gray).Y)
	}
	var boxes [letterCount]image.Rectangle
	inside := textureCoverage(f)
	for i, glyph := range f.Glyphs {
		for p, a := range glyph {
			if a != 0 {
				x, y := p%frameWidth, p/frameWidth
				boxes[i] = boxes[i].Union(image.Rect(x, y, x+1, y+1))
			}
		}
		boxes[i] = boxes[i].Inset(-3)
	}
	var ink, paper [letterCount]float64
	var nInk, nPaper [letterCount]int
	for y := range h {
		v := (float64(y)+.5)*frameHeight/float64(h) - .5
		y0, y1 := int(v), min(int(v)+1, frameHeight-1)
		dy := v - float64(y0)
		for x := range w {
			u := (float64(x)+.5)*frameWidth/float64(w) - .5
			x0, x1 := int(u), min(int(u)+1, frameWidth-1)
			dx := u - float64(x0)
			top := gray[y0*frameWidth+x0]*(1-dx) + gray[y0*frameWidth+x1]*dx
			bottom := gray[y1*frameWidth+x0]*(1-dx) + gray[y1*frameWidth+x1]*dx
			strength := math.Abs(top*(1-dy) + bottom*dy - 135)
			pt := image.Pt(int(u+.5), int(v+.5))
			p := pt.Y*frameWidth + pt.X
			for i, box := range boxes {
				if !pt.In(box) {
					continue
				}
				if f.Glyphs[i][p] != 0 {
					ink[i] += strength
					nInk[i]++
				} else if !inside[p] {
					paper[i] += strength
					nPaper[i]++
				}
			}
		}
	}
	weakest := math.Inf(1)
	for i := range boxes {
		if nInk[i] == 0 || nPaper[i] == 0 {
			t.Fatal("missing glyph or local paper")
		}
		weakest = min(weakest, ink[i]/float64(nInk[i])-paper[i]/float64(nPaper[i]))
	}
	return weakest
}

func TestR037TextureSmallContrastGuard(t *testing.T) {
	_, f, err := renderTexture("Za7Df0", 3700)
	if err != nil || validateTexture(f) != "" {
		t.Fatal("missing reference frame", err)
	}
	for p := range candidatePixels {
		x, y := p%frameWidth, p/frameWidth
		// Perfect one-pixel alternation retains its full contrast before
		// resampling, but loses most of it in the smaller view.
		if f.Glyphs[2][p] != 0 {
			v := uint8(135 - 84)
			if (x+y)%2 == 0 {
				v = 135 + 84
			}
			f.Image.SetRGBA(x, y, color.RGBA{v, v, v, 255})
			f.Background.SetRGBA(x, y, color.RGBA{135, 135, 135, 255})
		}
	}
	if got := validateTexture(f); got != "texture-small-contrast" {
		t.Fatalf("weak resampled glyph not caught by small contrast guard: %q", got)
	}
}

func TestR037TextureVisibleContrast(t *testing.T) {
	native, small := math.Inf(1), math.Inf(1)
	for i := range len(fogAlphabet) {
		answer := []byte("Za7Df0")
		answer[i%letterCount] = fogAlphabet[i]
		seed := uint64(3700 + i)
		atlas, report, err := textureAtlas(t.Context(), string(answer), "hell", seed)
		if err != nil {
			t.Fatal(err)
		}
		_, f, err := renderTexture(string(answer), seed+uint64(report.Attempts-1)*0x9e3779b97f4a7c15)
		if err != nil {
			t.Fatal(err)
		}
		g, err := encodeFogLetters(atlas, string(answer))
		if err != nil {
			t.Fatal(err)
		}
		im := decodeTexture(t, g)
		native = min(native, textureContrast(t, im, f, frameWidth, frameHeight))
		small = min(small, textureContrast(t, im, f, 220, 80))
	}
	t.Logf("62 frames: weakest local contrast gain at 264x96 %.2f, at 220x80 %.2f", native, small)
	if !(native >= 36 && small >= 16) {
		t.Fatal("glyph texture indistinguishable from the surrounding paper")
	}
}
