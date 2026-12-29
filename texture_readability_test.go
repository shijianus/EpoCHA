package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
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
			strength := math.Abs(top*(1-dy) + bottom*dy - 174)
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

func TestR037TextureQuietPaper(t *testing.T) {
	for seed := range uint64(16) {
		_, f, err := renderTexture("Za7Df0", seed)
		if err != nil {
			t.Fatal(err)
		}
		// The whole sheet must follow one diagonal, not a different slope
		// at each point. Check the raster before the glyph phase changes.
		left, right := true, true
		for y := 0; y < frameHeight; y += 2 {
			for x := 0; x < frameWidth; x += 2 {
				paper := f.Background.RGBAAt(x, y).G
				if paper < 160 || paper > 188 {
					t.Fatalf("paper excursion exceeds 14 levels at (%d,%d): %d", x, y, paper)
				}
				ink := f.Image.RGBAAt(x, y).G
				if ink < 108 || ink > 240 {
					t.Fatalf("excessive stroke contrast at (%d,%d): %d", x, y, ink)
				}
				if y > 0 && x >= 2 && x+2 < frameWidth {
					left = left && (paper > 174) == (f.Background.RGBAAt(x-2, y-2).G > 174)
					right = right && (paper > 174) == (f.Background.RGBAAt(x+2, y-2).G > 174)
				}
			}
		}
		if !left && !right {
			t.Fatal("paper bends across the reading line")
		}
	}
}

func TestR037TextureTypeSize(t *testing.T) {
	for seed := range uint64(24) {
		_, f, err := renderTexture("H8Bo0e", seed)
		if err != nil {
			t.Fatal(err)
		}
		var boxes [letterCount]image.Rectangle
		for i, glyph := range f.Glyphs {
			for p, a := range glyph {
				if a != 0 {
					x, y := p%frameWidth, p/frameWidth
					boxes[i] = boxes[i].Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		h := boxes[0]
		if h.Dy() < 62 || h.Dy() > 67 || h.Dy()-boxes[3].Dy() < 10 || h.Dy()-boxes[5].Dy() < 10 {
			t.Fatalf("lost cap size or lowercase cue: %v", boxes)
		}
		// Both stems of H need usable width away from the crossbar.
		for side := range 2 {
			row := (h.Min.Y+h.Dy()/4)*frameWidth + h.Min.X
			width := 0
			for x := side * h.Dx() / 2; x < (side+1)*h.Dx()/2; x++ {
				if f.Glyphs[0][row+x] != 0 {
					width++
				}
			}
			if width < 8 {
				t.Fatalf("thin H stem: %d px", width)
			}
		}
		// Count clear rows through the two counters of 8 and B on the
		// finished raster. A thick rectangular block must not pass.
		for _, box := range boxes[1:3] {
			for half := range 2 {
				open := 0
				for y := box.Min.Y + half*box.Dy()/2 + 5; y < box.Min.Y+(half+1)*box.Dy()/2-5; y++ {
					x := box.Min.X + box.Dx()/2
					if f.Image.RGBAAt(x, y) == f.Background.RGBAAt(x, y) {
						open++
					}
				}
				if open < 5 {
					t.Fatalf("closed counter in half %d: %d clear rows", half, open)
				}
			}
		}
	}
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
			v := uint8(174 - 60)
			if (x+y)%2 == 0 {
				v = 174 + 60
			}
			f.Image.SetRGBA(x, y, color.RGBA{v, v, v, 255})
			f.Background.SetRGBA(x, y, color.RGBA{174, 174, 174, 255})
		}
	}
	if got := validateTexture(f); got != "texture-small-contrast" {
		t.Fatalf("weak resampled glyph not caught by small contrast guard: %q", got)
	}
}

// Keep answer, spacing and phase identical in all nine tiles. Rows vary
// paper contrast, columns vary ink contrast. The live palette is dead center.
func TestR037TextureContrastSheet(t *testing.T) {
	const gap = 10
	const answer = "Ha8Bn7"
	atlas, _, err := textureAtlas(t.Context(), answer, "hell", 3750)
	if err != nil {
		t.Fatal(err)
	}
	g, err := encodeFogLetters(atlas, answer)
	if err != nil {
		t.Fatal(err)
	}
	im := decodeTexture(t, g)
	sheet := image.NewRGBA(image.Rect(0, 0, 3*frameWidth+4*gap, 3*frameHeight+4*gap))
	draw.Draw(sheet, sheet.Bounds(), image.White, image.Point{}, draw.Src)
	for row, paper := range []float64{.5, 1, 1.5} {
		for col, ink := range []float64{.8, 1, 1.1} {
			tile := *im
			tile.Palette = make(color.Palette, len(im.Palette))
			for i, c := range im.Palette {
				v := color.RGBAModel.Convert(c).(color.RGBA)
				gain := ink
				if math.Abs(float64(v.G)-174) <= 14 {
					gain = paper
				}
				scale := func(x uint8) uint8 { return uint8(math.Round(174 + gain*(float64(x)-174))) }
				tile.Palette[i] = color.RGBA{scale(v.R), scale(v.G), scale(v.B), 255}
			}
			at := image.Pt(gap+col*(frameWidth+gap), gap+row*(frameHeight+gap))
			draw.Draw(sheet, im.Bounds().Add(at), &tile, image.Point{}, draw.Src)
		}
	}
	center := image.Pt(frameWidth+2*gap, frameHeight+2*gap)
	var paper, ink bool
	for p := range im.Pix {
		x, y := center.X+p%frameWidth, center.Y+p/frameWidth
		if sheet.RGBAAt(x, y) != atlas.At(p%frameWidth, p/frameWidth) {
			t.Fatal("center tile differs from live PNG")
		}
		paper = paper || sheet.RGBAAt(x, y-frameHeight-gap) != sheet.RGBAAt(x, y+frameHeight+gap)
		ink = ink || sheet.RGBAAt(x-frameWidth-gap, y) != sheet.RGBAAt(x+frameWidth+gap, y)
	}
	if !ink || !paper {
		t.Fatal("missing contrast axis")
	}
	dir := os.Getenv("EPOCHA_R037_SHEET_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	file, err := os.OpenFile(filepath.Join(dir, "texture-contrast.png"), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, sheet)
	if closeErr := file.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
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
