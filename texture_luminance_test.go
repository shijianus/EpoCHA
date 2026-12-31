package main

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
)

// Use the unshifted glyph geometry, not a mask inferred from the final PNG.
func textureCoverage(f candidateFrame) []bool {
	inside := make([]bool, candidatePixels)
	for _, glyph := range f.Glyphs {
		for p, a := range glyph {
			inside[p] = inside[p] || a >= 128
		}
	}
	return inside
}

func texturePatchBalance(t *testing.T, im *image.Paletted) {
	t.Helper()
	for y := 0; y < frameHeight; y += textureCellSize {
		for x := 0; x < frameWidth; x += textureCellSize {
			index := im.Pix[y*im.Stride+x]
			for dy := range textureCellSize {
				for dx := range textureCellSize {
					if im.Pix[(y+dy)*im.Stride+x+dx] != index {
						t.Fatal("partial 4x4 carrier cell")
					}
				}
			}
		}
	}
}
func textureLowFrequency(t *testing.T, im image.Image, inside []bool) (delta, peak float64) {
	t.Helper()
	luma := make([]float64, candidatePixels)
	for p := range luma {
		luma[p] = float64(color.GrayModel.Convert(im.At(p%frameWidth, p/frameWidth)).(color.Gray).Y)
	}
	return textureBlur(t, luma, inside)
}

// Separable Gaussian (sigma 4, radius 4 sigma), reflected edges, then area
// resampling to 66×24. Keep fractional mask coverage at the same resolution.
func textureBlur(t *testing.T, luma []float64, inside []bool) (delta, peak float64) {
	t.Helper()
	var kernel [33]float64
	var sum float64
	for i := range kernel {
		x := float64(i - 16)
		kernel[i] = math.Exp(-x * x / 32)
		sum += kernel[i]
	}
	for i := range kernel {
		kernel[i] /= sum
	}
	reflectAt := func(x, n int) int {
		if x < 0 {
			return -x - 1
		}
		return min(x, 2*n-x-1)
	}
	tmp := make([]float64, candidatePixels)
	var mean float64
	for _, v := range luma {
		mean += v
	}
	mean /= candidatePixels
	for p := range tmp {
		x, y := p%frameWidth, p/frameWidth
		for i, w := range kernel {
			tmp[p] += w * luma[y*frameWidth+reflectAt(x+i-16, frameWidth)]
		}
	}
	var foreground, background, covered float64
	for y := 0; y < frameHeight; y += 4 {
		for x := 0; x < frameWidth; x += 4 {
			var gray, n float64
			for dy := range 4 {
				for dx := range 4 {
					var blurred float64
					for i, w := range kernel {
						blurred += w * tmp[reflectAt(y+dy+i-16, frameHeight)*frameWidth+x+dx]
					}
					peak = max(peak, math.Abs(blurred-mean))
					gray += blurred
					if inside[(y+dy)*frameWidth+x+dx] {
						n++
					}
				}
			}
			foreground += gray / 16 * n
			background += gray / 16 * (16 - n)
			covered += n
		}
	}
	if covered == 0 || covered == candidatePixels {
		t.Fatal("empty foreground or background")
	}
	return math.Abs(foreground/covered - background/(candidatePixels-covered)), peak
}

func TestR037TextureLowFrequency(t *testing.T) {
	var worst, peak float64
	for i := 0; i < len(textureAlphabet); i++ {
		answer := []byte("AC7DFG")
		answer[i%letterCount] = textureAlphabet[i]
		seed := uint64(3700 + i)
		atlas, report, err := textureAtlas(t.Context(), string(answer), "hell", seed)
		if err != nil || report.Attempts < 1 || report.Attempts > 4 {
			t.Fatalf("alphabet offset %d: %v (%+v)", i, err, report)
		}
		replay, frame, err := renderTexture(string(answer), seed+uint64(report.Attempts-1)*0x9e3779b97f4a7c15)
		if err != nil || !bytes.Equal(replay.Pix, atlas.Pix) {
			t.Fatal("cannot reproduce accepted texture", err)
		}
		g, err := encodeFogLetters(atlas, string(answer))
		if err != nil {
			t.Fatal(err)
		}
		im := decodeTexture(t, g)
		inside := textureCoverage(frame)
		delta, local := textureLowFrequency(t, im, inside)
		if math.IsNaN(delta) || math.IsNaN(local) {
			t.Fatalf("alphabet offset %d: blurred quarter-scale |Δμ| = %.4f, native peak %.4f", i, delta, local)
		}
		texturePatchBalance(t, im)
		worst, peak = max(worst, delta), max(peak, local)
		if i == 0 {
			leak := image.NewGray(im.Bounds())
			for p, fg := range inside {
				if !fg {
					leak.Pix[p] = 255
				}
			}
			if d, p := textureLowFrequency(t, leak, inside); d < 20 || p < 20 {
				t.Fatal("failed to detect a solid glyph control")
			}
		}
	}
	t.Logf("L1 observation (R037.5 thresholds do not apply): %d samples, max |Δμ| %.4f, max native deviation %.4f", len(textureAlphabet), worst, peak)
}
