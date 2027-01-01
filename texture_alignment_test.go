package main

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// Search both directions independently; use a fixed common crop so that a
// shift cannot win by moving a difficult border outside the denominator.
func textureBestShiftReference(a, b []float64) (int, int, float64) {
	best := math.Inf(1)
	bx, by := 0, 0
	for dy := -8; dy <= 8; dy++ {
		for dx := -8; dx <= 8; dx++ {
			var score float64
			for y := 8; y < frameHeight-8; y++ {
				for x := 8; x < frameWidth-8; x++ {
					p := y*frameWidth + x
					score += math.Abs(a[p] - b[(y-dy)*frameWidth+x-dx])
				}
			}
			if score < best {
				best = score
				bx = dx
				by = dy
			}
		}
	}
	return bx, by, best / float64((frameWidth-16)*(frameHeight-16))
}

// Fair binary pixels permit EXACT full-pixel MAE via XOR/popcount. This is
// not downsampling: every pixel in the identical common crop participates.
// The scalar reference remains tested, including tie order and all 289 shifts.
func textureBestShift(a, b []float64) (int, int, float64) {
	var packedA, packedB [frameHeight][6]uint64
	lo, hi := a[0], a[0]
	for p := range a {
		lo = min(lo, a[p], b[p])
		hi = max(hi, a[p], b[p])
	}
	for p := 0; p < candidatePixels; p++ {
		if (a[p] != lo && a[p] != hi) || (b[p] != lo && b[p] != hi) {
			return textureBestShiftReference(a, b)
		}
		y, x := p/frameWidth, p%frameWidth
		if a[p] == hi {
			packedA[y][x/64] |= uint64(1) << uint(x%64)
		}
		if b[p] == hi {
			packedB[y][x/64] |= uint64(1) << uint(x%64)
		}
	}
	chunk := func(row *[6]uint64, x int) uint64 {
		word, offset := x/64, uint(x%64)
		if offset == 0 {
			return row[word]
		}
		return row[word]>>offset | row[word+1]<<(64-offset)
	}
	best, bx, by := candidatePixels+1, 0, 0
	for dy := -8; dy <= 8; dy++ {
		for dx := -8; dx <= 8; dx++ {
			score := 0
			for y := 8; y < frameHeight-8; y++ {
				for x := 8; x < frameWidth-8; x += 64 {
					n := min(64, frameWidth-8-x)
					diff := chunk(&packedA[y], x) ^ chunk(&packedB[y-dy], x-dx)
					if n < 64 {
						diff &= (uint64(1) << uint(n)) - 1
					}
					score += bits.OnesCount64(diff)
				}
			}
			if score < best {
				best, bx, by = score, dx, dy
			}
		}
	}
	return bx, by, float64(best) * (hi - lo) / float64((frameWidth-16)*(frameHeight-16))
}

func TestR042AlignmentFullPixelEquivalence(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 43))
	for _, shift := range [][2]int{{-8, -8}, {8, 8}, {-3, 4}, {0, 0}, {3, -5}, {0, 8}} {
		a, b := make([]float64, candidatePixels), make([]float64, candidatePixels)
		for p := range a {
			a[p] = float64(textureDark + rng.IntN(2)*(textureLight-textureDark))
		}
		for p := range b {
			x, y := p%frameWidth, p/frameWidth
			b[p] = a[((y+shift[1]+frameHeight)%frameHeight)*frameWidth+(x+shift[0]+frameWidth)%frameWidth]
			if rng.IntN(5) == 0 {
				b[p] = float64(textureDark + rng.IntN(2)*(textureLight-textureDark))
			}
		}
		x, y, score := textureBestShift(a, b)
		rx, ry, reference := textureBestShiftReference(a, b)
		if x != rx || y != ry || score != reference {
			t.Fatal("optimized attack changed full-pixel result", shift, x, y, score, rx, ry, reference)
		}
	}
}

func textureAlignedMean(frames [][]float64, reverse bool) ([]float64, [][2]int) {
	out := make([]float64, candidatePixels)
	shifts := make([][2]int, 0, 30)
	for i := 0; i < 30; i++ {
		a, b := frames[i+1], frames[i]
		if reverse {
			a, b = b, a
		}
		dx, dy, _ := textureBestShift(a, b)
		shifts = append(shifts, [2]int{dx, dy})
		for y := 8; y < frameHeight-8; y++ {
			for x := 8; x < frameWidth-8; x++ {
				p := y*frameWidth + x
				out[p] += math.Abs(a[p]-b[(y-dy)*frameWidth+x-dx]) / 30
			}
		}
	}
	return out, shifts
}

func textureCropMetrics(a []float64, mask []bool) (float64, float64, float64) {
	var sum, sq, n [2]float64
	for y := 8; y < frameHeight-8; y++ {
		for x := 8; x < frameWidth-8; x++ {
			p := y*frameWidth + x
			k := 0
			if mask[p] {
				k = 1
			}
			v := a[p]
			sum[k] += v
			sq[k] += v * v
			n[k]++
		}
	}
	mu0, mu1 := sum[0]/n[0], sum[1]/n[1]
	delta := math.Abs(mu1 - mu0)
	noise := math.Sqrt(max(0, (sq[0]/n[0]-mu0*mu0+sq[1]/n[1]-mu1*mu1)/2))
	snr := 0.
	if noise > 0 {
		snr = delta / noise
	}
	// Point biserial correlation on the same fixed crop.
	p := n[1] / (n[0] + n[1])
	totalVar := (sq[0]+sq[1])/(n[0]+n[1]) - math.Pow((sum[0]+sum[1])/(n[0]+n[1]), 2)
	corr := 0.
	if totalVar > 0 {
		corr = delta * math.Sqrt(p*(1-p)/totalVar)
	}
	return delta, snr, corr
}

func textureAttackImages(t *testing.T, dir, name string, a []float64) {
	t.Helper()
	raw, norm, threshold := image.NewGray(image.Rect(0, 0, frameWidth, frameHeight)), image.NewGray(image.Rect(0, 0, frameWidth, frameHeight)), image.NewGray(image.Rect(0, 0, frameWidth, frameHeight))
	lo, hi := math.Inf(1), math.Inf(-1)
	for y := 8; y < frameHeight-8; y++ {
		for x := 8; x < frameWidth-8; x++ {
			v := a[y*frameWidth+x]
			lo = min(lo, v)
			hi = max(hi, v)
		}
	}
	for y := 8; y < frameHeight-8; y++ {
		for x := 8; x < frameWidth-8; x++ {
			p := y*frameWidth + x
			v := a[p]
			raw.Pix[p] = uint8(v + .5)
			scaled := 255 * (v - lo) / max(1e-9, hi-lo)
			norm.Pix[p] = uint8(scaled)
			if scaled >= 127.5 {
				threshold.Pix[p] = 255
			}
		}
	}
	textureWriteDiagnostic(t, dir, name+"-raw.png", raw)
	textureWriteDiagnostic(t, dir, name+"-normalized.png", norm)
	textureWriteDiagnostic(t, dir, name+"-binary.png", threshold)
}

func TestR042AlignmentL5(t *testing.T) {
	dir := os.Getenv("EPOCHA_TEXTURE_L5_OUT")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	results := map[string]any{}
	failed := false
	for _, level := range candidateLevels {
		for sample, answer := range []string{"AC7DFQ", "H4P7RG", "MW9WMQ", "G9RYPJ", "H6J3K6", "A3MAF9"} {
			seed := uint64(4201 + sample)
			atlas, _, err := renderTextureFlow(t.Context(), answer, level, seed)
			if err != nil {
				t.Fatal(err)
			}
			scene, err := newTextureScene(answer, level, rand.New(rand.NewPCG(seed, seed^0x4201face)))
			if err != nil {
				t.Fatal(err)
			}
			frames := make([][]float64, 31)
			for i := range frames {
				frames[i] = textureSignal(textureTile(atlas, i%textureFrames))
			}
			mask := textureCoverage(scene.masks(.5))
			for _, reverse := range []bool{false, true} {
				name := fmt.Sprintf("%s-sample-%d-reverse-%t", level, sample, reverse)
				mean, shifts := textureAlignedMean(frames, reverse)
				delta, snr, corr := textureCropMetrics(mean, mask)
				status := "PASS"
				if delta >= 1.5 || snr >= .3 || corr >= .15 {
					status = "FAIL"
					failed = true
				}
				results[name] = map[string]any{"status": status, "mean_gray_delta": delta, "pooled_snr": snr, "mask_correlation": corr, "shifts": shifts}
				textureAttackImages(t, dir, name, mean)
				t.Logf("%s %s delta=%.6f SNR=%.6f correlation=%.6f", name, status, delta, snr, corr)
			}
		}
	}
	// Attack-validity control: a globally translating background and stationary
	// glyph mask must be separable with precisely the same pipeline.
	rng := rand.New(rand.NewPCG(42, 43))
	f, _ := textureMasks("AC7DFQ", rng)
	mask := textureCoverage(f)
	bg, fg := newTextureNoise(rng), newTextureNoise(rng)
	control := make([][]float64, 31)
	for i := range control {
		a := make([]float64, candidatePixels)
		for p := range a {
			x, y := p%frameWidth/2, p/frameWidth/2
			v := bg[y*textureNoiseWidth+(x-i+4*textureNoiseWidth)%textureNoiseWidth]
			if mask[p] {
				v = fg[y*textureNoiseWidth+(x+i)%textureNoiseWidth]
			}
			a[p] = float64(textureDark) + float64(v)*(textureLight-textureDark)
		}
		control[i] = a
	}
	mean, _ := textureAlignedMean(control, false)
	delta, snr, corr := textureCropMetrics(mean, mask)
	textureAttackImages(t, dir, "vulnerable-control", mean)
	if delta < 1.5 || snr < .3 || corr < .15 {
		t.Fatal("L5 vulnerable control not detected", delta, snr, corr)
	}
	results["vulnerable-control"] = map[string]any{"status": "DETECTED", "mean_gray_delta": delta, "pooled_snr": snr, "mask_correlation": corr}
	raw, _ := json.MarshalIndent(map[string]any{"renderer": textureVersion, "levels": results, "frames": 31, "difference_frames": 30, "search": "[-8,8]^2; full-resolution final differences; common 8px crop", "limits": map[string]float64{"mean_gray_delta": 1.5, "pooled_snr": .3, "mask_correlation": .15}, "human_readability": "NOT_RUN"}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "l5.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if failed {
		t.Fatal("L5 alignment gate FAIL")
	}
}
