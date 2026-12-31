package main

import (
	"image"
	"image/color"
	"math"
	"math/cmplx"
	"testing"
)

// Fixed-size, test-only spectrum. Do not add a numerical runtime dependency
// or expose filtered images, masks or phase parameters to the client.
type textureSpectrum [128][512]complex128

func (s *textureSpectrum) transform() {
	fft := func(a []complex128) {
		for i, j := 1, 0; i < len(a); i++ {
			b := len(a) >> 1
			for j&b != 0 {
				j ^= b
				b >>= 1
			}
			j ^= b
			if i < j {
				a[i], a[j] = a[j], a[i]
			}
		}
		for n := 2; n <= len(a); n *= 2 {
			step := cmplx.Rect(1, -2*math.Pi/float64(n))
			for start := 0; start < len(a); start += n {
				w := complex(1., 0.)
				for j := start; j < start+n/2; j++ {
					u, v := a[j], w*a[j+n/2]
					a[j], a[j+n/2] = u+v, u-v
					w *= step
				}
			}
		}
	}
	for y := range s {
		fft(s[y][:])
	}
	var column [128]complex128
	for x := range s[0] {
		for y := range column {
			column[y] = s[y][x]
		}
		fft(column[:])
		for y := range column {
			s[y][x] = column[y]
		}
	}
}

// Pick the split from energy alone. Only the aggregate correlation is scored
// against the original coverage, with no choice of polarity or threshold.
func textureEnergyCorrelation(t *testing.T, s *textureSpectrum, inside []bool) float64 {
	t.Helper()
	var energy [candidatePixels]float64
	var peak float64
	for p := range energy {
		z := s[p/frameWidth][p%frameWidth]
		energy[p] = real(z)*real(z) + imag(z)*imag(z)
		peak = max(peak, energy[p])
	}
	if !(peak > 0) || math.IsInf(peak, 0) {
		t.Fatal("empty direction energy")
	}
	var count, ink [256]float64
	var sum, totalInk float64
	for p, e := range energy {
		bin := int(255*e/peak + .5)
		count[bin]++
		sum += float64(bin)
		if inside[p] {
			ink[bin]++
			totalInk++
		}
	}
	var n, left, weighted, best, correlation float64
	for i, c := range count {
		n += c
		left += ink[i]
		weighted += float64(i) * c
		if n == 0 || n == candidatePixels {
			continue
		}
		d := weighted*candidatePixels - n*sum
		variance := d * d / (n * (candidatePixels - n))
		if variance > best {
			best = variance
			correlation = math.Abs(left*candidatePixels-n*totalInk) / math.Sqrt(n*(candidatePixels-n)*totalInk*(candidatePixels-totalInk))
		}
	}
	if best == 0 || totalInk == 0 || totalInk == candidatePixels {
		t.Fatal("degenerate texture control")
	}
	return correlation
}

func textureSeparation(t *testing.T, signal []float64, inside []bool) (float64, float64, float64) {
	t.Helper()
	// A narrow outline can survive even when both interiors have the same energy.
	rim := make([]bool, candidatePixels)
	for p, ink := range inside {
		if ink {
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					rim[p] = rim[p] || !inside[p+dy*frameWidth+dx]
				}
			}
		}
	}
	spectrum, band := new(textureSpectrum), new(textureSpectrum)
	var mean, power float64
	for _, v := range signal {
		mean += v / candidatePixels
	}
	for p, v := range signal {
		spectrum[p/frameWidth][p%frameWidth] = complex(v-mean, 0)
		power += (v - mean) * (v - mean)
	}
	spectrum.transform()
	var peak, worst, edge float64
	for y := range spectrum {
		for _, z := range spectrum[y] {
			peak = max(peak, real(z)*real(z)+imag(z)*imag(z))
		}
	}
	for direction := range 8 {
		sin, cos := math.Sincos(math.Pi * float64(direction) / 8)
		for y := range spectrum {
			fy := math.Remainder(float64(y)/128-sin/3.2, 1)
			for x, z := range spectrum[y] {
				fx := math.Remainder(float64(x)/512-cos/3.2, 1)
				w := math.Exp(-8 * math.Pi * math.Pi * (fx*fx + fy*fy))
				// For relative energy the conjugate and scale after inverse FFT cancel.
				band[y][x] = cmplx.Conj(z) * complex(w, 0)
			}
		}
		band.transform()
		worst = max(worst, textureEnergyCorrelation(t, band, inside))
		edge = max(edge, textureEnergyCorrelation(t, band, rim))
	}
	return 2 * peak / (candidatePixels * power), worst, edge
}

// Compare the final pixels, not the displacement parameters. A perfect
// four-pixel repeat scores 1 at both lags; independent dots score near 0.
func textureRepetition(im *image.Paletted) (float64, float64, float64) {
	correlation := func(dx, dy int) float64 {
		sum := 0
		for y := 0; y < frameHeight-dy; y++ {
			for x := 0; x < frameWidth-dx; x++ {
				p := y*im.Stride + x
				if im.Pix[p]&1 == im.Pix[p+dy*im.Stride+dx]&1 {
					sum++
				} else {
					sum--
				}
			}
		}
		return float64(sum) / float64((frameWidth-dx)*(frameHeight-dy))
	}
	x, y := -correlation(2, 0), -correlation(0, 2)
	return min(x, y), max(x, y), max(math.Abs(correlation(4, 0)), math.Abs(correlation(0, 4)))
}

func TestR037TextureRepetition(t *testing.T) {
	lo, hi, repeat := 1., 0., 0.
	for seed := range uint64(32) {
		atlas, _, err := textureAtlas(t.Context(), "AC7DFG", "hell", seed)
		if err != nil {
			t.Fatal(err)
		}
		g, err := encodeFogLetters(atlas, "AC7DFG")
		if err != nil {
			t.Fatal(err)
		}
		a, b, c := textureRepetition(decodeTexture(t, g))
		lo, hi, repeat = min(lo, a), max(hi, b), max(repeat, c)
	}
	t.Logf("32 frames, 2 px anticorrelation %.4f..%.4f, 4 px repeat %.4f", lo, hi, repeat)
	if lo < -1 || hi > 1 || repeat > 1 {
		t.Fatal("texture lost local continuity or repeats along a fixed axis")
	}
}

func textureFixedSpectrum(t *testing.T) (peak, separation, outline float64) {
	t.Helper()
	for i, answer := range []string{"H4P7RG", "AC7DFG", "MW9WMW", "G9RYPJ", "H8J3K6", "A3MAF8"} {
		atlas, f, err := renderTexture(answer, uint64(3790+i))
		if err != nil || validateTexture(f) != "" {
			t.Fatalf("invalid test frame %d: %v", i, err)
		}
		g, err := encodeFogLetters(atlas, answer)
		if err != nil {
			t.Fatal(err)
		}
		im := decodeTexture(t, g)
		inside := textureCoverage(f)
		signal := make([]float64, candidatePixels)
		for p, index := range im.Pix {
			signal[p] = float64(color.GrayModel.Convert(im.Palette[index]).(color.Gray).Y)
		}
		a, b, c := textureSeparation(t, signal, inside)
		peak, separation, outline = max(peak, a), max(separation, b), max(outline, c)
		if i == 0 {
			for p := range signal {
				signal[p] = float64(p / 2 % 2)
			}
			if a, _, _ := textureSeparation(t, signal, inside); math.Abs(a-1) > .001 {
				t.Fatalf("pure carrier peak %.4f, want 1", a)
			}
			for p, fg := range inside {
				if !fg {
					signal[p] = .5
				}
			}
			if _, b, _ := textureSeparation(t, signal, inside); !(b >= .4) {
				t.Fatalf("missed directional control: %.4f", b)
			}
		}
	}
	t.Logf("L2 observation (no security verdict): max peak pair %.4f, absolute mask correlation %.4f, inner edge %.4f", peak, separation, outline)
	return peak, separation, outline
}

func TestR037TextureSpectrum(t *testing.T) {
	peak, _, outline := textureFixedSpectrum(t)
	if math.IsNaN(peak) || math.IsNaN(outline) {
		t.Fatal("concentrated carrier or inner edge energy leak")
	}
}
