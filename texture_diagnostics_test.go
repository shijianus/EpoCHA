package main

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

type textureGate struct {
	Status string             `json:"status"`
	Values map[string]float64 `json:"values"`
	Limits map[string]float64 `json:"upper_limits_exclusive"`
}

func textureGaussian(a []float64) []float64 {
	var kernel [33]float64
	var total float64
	for i := range kernel {
		x := float64(i - 16)
		kernel[i] = math.Exp(-x * x / 32)
		total += kernel[i]
	}
	for i := range kernel {
		kernel[i] /= total
	}
	reflectAt := func(x, n int) int {
		if x < 0 {
			return -x - 1
		}
		if x >= n {
			return 2*n - x - 1
		}
		return x
	}
	tmp, out := make([]float64, candidatePixels), make([]float64, candidatePixels)
	for y := range frameHeight {
		for x := range frameWidth {
			p := y*frameWidth + x
			for i, w := range kernel {
				tmp[p] += w * a[y*frameWidth+reflectAt(x+i-16, frameWidth)]
			}
		}
	}
	for y := range frameHeight {
		for x := range frameWidth {
			p := y*frameWidth + x
			for i, w := range kernel {
				out[p] += w * tmp[reflectAt(y+i-16, frameHeight)*frameWidth+x]
			}
		}
	}
	return out
}

func textureMeanDifference(a []float64, mask []bool) float64 {
	var in, out float64
	var ni, no int
	for p, v := range a {
		if mask[p] {
			in += v
			ni++
		} else {
			out += v
			no++
		}
	}
	if ni == 0 || no == 0 {
		return math.Inf(1)
	}
	return math.Abs(in/float64(ni) - out/float64(no))
}

func textureMoments(a []float64, mask []bool) (float64, float64) {
	mu := textureGaussian(a)
	sq := make([]float64, len(a))
	for p, v := range a {
		sq[p] = v * v
	}
	sq = textureGaussian(sq)
	for p, v := range sq {
		sq[p] = math.Sqrt(max(0, v-mu[p]*mu[p]))
	}
	return textureMeanDifference(mu, mask), textureMeanDifference(sq, mask)
}

func textureSignal(im *image.Paletted) []float64 {
	a := make([]float64, candidatePixels)
	for p, index := range im.Pix {
		a[p] = float64(color.GrayModel.Convert(im.Palette[index]).(color.Gray).Y)
	}
	return a
}

func textureCorrelation(a []float64, mask []bool) float64 {
	var sx, sy, sxx, syy, sxy float64
	for p, x := range a {
		y := 0.
		if mask[p] {
			y = 1
		}
		sx += x
		sy += y
		sxx += x * x
		syy += y * y
		sxy += x * y
	}
	n := float64(len(a))
	denominator := math.Sqrt(max(0, (n*sxx-sx*sx)*(n*syy-sy*sy)))
	if denominator == 0 {
		return 0
	}
	return math.Abs((n*sxy - sx*sy) / denominator)
}

func textureCheckerCorrelation(a []float64, mask []bool) float64 {
	out := make([]float64, candidatePixels)
	for y := 0; y < frameHeight-1; y++ {
		for x := 0; x < frameWidth-1; x++ {
			p := y*frameWidth + x
			out[p] = math.Abs(a[p] - a[p+1] - a[p+frameWidth] + a[p+frameWidth+1])
		}
	}
	return textureCorrelation(textureGaussian(out), mask)
}

// Signed demodulation matters: taking abs() alone discards the phase leak
// of the old BPSK checker carrier. Scan the old carrier sizes/phases too.
func textureCheckerDemodulation(a []float64, mask []bool) float64 {
	response := make([]float64, candidatePixels)
	for y := 0; y < frameHeight-1; y++ {
		for x := 0; x < frameWidth-1; x++ {
			p := y*frameWidth + x
			response[p] = a[p] - a[p+1] - a[p+frameWidth] + a[p+frameWidth+1]
		}
	}
	var worst float64
	for _, cell := range []int{1, 2, 4} {
		for oy := range cell {
			for ox := range cell {
				demod := make([]float64, candidatePixels)
				for p, v := range response {
					sign := 1.
					if ((p%frameWidth+ox)/cell+(p/frameWidth+oy)/cell)%2 != 0 {
						sign = -1
					}
					demod[p] = v * sign
				}
				worst = max(worst, textureCorrelation(textureGaussian(demod), mask))
			}
		}
	}
	return worst
}

func textureEntropy(im *image.Paletted, mask []bool) (float64, float64) {
	var ones [2]float64
	var count [2]float64
	for p, index := range im.Pix {
		k := 0
		if mask[p] {
			k = 1
		}
		ones[k] += float64(index)
		count[k]++
	}
	entropy := func(p float64) float64 {
		if p <= 0 || p >= 1 {
			return 0
		}
		return -p*math.Log2(p) - (1-p)*math.Log2(1-p)
	}
	a, b := ones[0]/count[0], ones[1]/count[1]
	return min(entropy(a), entropy(b)), math.Abs(a - b)
}

func textureWriteDiagnostic(t *testing.T, dir, name string, im image.Image) {
	t.Helper()
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, im)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
}

// Fixed synthetic fixtures; no live challenge truth is exported. The script
// preserves FAIL metrics and returns nonzero instead of weakening thresholds.
func TestR041TextureGates(t *testing.T) {
	gates := map[string]*textureGate{
		"L1": {Status: "PASS", Values: map[string]float64{}, Limits: map[string]float64{"max_blurred_mean_delta": 1.5}},
		"L2": {Status: "PASS", Values: map[string]float64{}, Limits: map[string]float64{"max_local_std_delta": 1.5}},
		"L3": {Status: "PASS", Values: map[string]float64{}, Limits: map[string]float64{"max_fft_peak_pair_fraction": .01, "max_gabor_mask_correlation": .15, "max_gabor_rim_correlation": .15, "max_checker_mask_correlation": .15, "max_checker_demodulation_correlation": .15}},
		"L4": {Status: "PASS", Values: map[string]float64{}, Limits: map[string]float64{"max_diff_rate_delta": .02, "max_ten_frame_mean_delta": 1.5, "max_thirty_frame_mean_delta": 1.5, "max_binary_probability_delta": .03, "max_entropy_deficit_bits": .02, "max_grain_lag_correlation": .06}},
	}
	observe := func(gate, key string, value float64) { gates[gate].Values[key] = max(gates[gate].Values[key], value) }
	dir := os.Getenv("EPOCHA_TEXTURE_OUT")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for sample, answer := range []string{"AC7DFQ", "H4P7RG", "MW9WMQ", "G9RYPJ", "H6J3K6", "A3MAF9", "AC7DFQ", "AC7DFQ", "AC7DFQ", "AC7DFQ"} {
		level := "hell"
		if sample >= 6 {
			level = candidateLevels[sample-6]
		}
		atlas, f, err := renderTextureFlow(t.Context(), answer, level, uint64(4100+sample))
		if err != nil {
			t.Fatal(err)
		}
		scene, sceneErr := newTextureScene(answer, level, rand.New(rand.NewPCG(uint64(4100+sample), uint64(4100+sample)^0x4201face)))
		if sceneErr != nil {
			t.Fatal(sceneErr)
		}
		mask := textureCoverage(f)
		var previous []float64
		average := make([]float64, candidatePixels)
		average30 := make([]float64, candidatePixels)
		for frame := range 30 {
			mask = textureCoverage(scene.masks(float64(frame) / textureFPS))
			im := textureTile(atlas, frame)
			a := textureSignal(im)
			for p, v := range a {
				average30[p] += v / 30
			}
			l1, l2 := textureMoments(a, mask)
			observe("L1", "max_blurred_mean_delta", l1)
			observe("L2", "max_local_std_delta", l2)
			entropy, delta := textureEntropy(im, mask)
			observe("L4", "max_entropy_deficit_bits", 1-entropy)
			observe("L4", "max_binary_probability_delta", delta)
			a2, b2, repeat := textureRepetition(im)
			observe("L4", "max_grain_lag_correlation", max(math.Abs(a2), math.Abs(b2), repeat))
			if frame < 10 {
				for p, v := range a {
					average[p] += v / 10
				}
			}
			if previous != nil {
				diff := make([]float64, candidatePixels)
				for p, v := range a {
					if v != previous[p] {
						diff[p] = 1
					}
				}
				observe("L4", "max_diff_rate_delta", textureMeanDifference(diff, mask))
			}
			previous = a
			// Full frequency and 8-direction response checks on every frame.
			{
				peak, gabor, rim := textureSeparation(t, a, mask)
				observe("L3", "max_fft_peak_pair_fraction", peak)
				observe("L3", "max_gabor_mask_correlation", gabor)
				observe("L3", "max_gabor_rim_correlation", rim)
				observe("L3", "max_checker_mask_correlation", textureCheckerCorrelation(a, mask))
				observe("L3", "max_checker_demodulation_correlation", textureCheckerDemodulation(a, mask))
			}
			if sample == 0 {
				textureWriteDiagnostic(t, dir, "frame-"+string(rune('a'+frame))+".png", im)
			}
		}
		observe("L4", "max_ten_frame_mean_delta", textureMeanDifference(textureGaussian(average), mask))
		observe("L4", "max_thirty_frame_mean_delta", textureMeanDifference(textureGaussian(average30), mask))
		if sample == 0 {
			static, err := textureStatic(t.Context(), answer, uint64(4100+sample))
			if err != nil {
				t.Fatal(err)
			}
			textureWriteDiagnostic(t, dir, "static.png", static)
			textureWriteDiagnostic(t, dir, "atlas.png", atlas)
			meanImage := image.NewGray(image.Rect(0, 0, frameWidth, frameHeight))
			for p, v := range average {
				meanImage.Pix[p] = uint8(v + .5)
			}
			textureWriteDiagnostic(t, dir, "mean-10.png", meanImage)
			for p, v := range average30 {
				meanImage.Pix[p] = uint8(v + .5)
			}
			textureWriteDiagnostic(t, dir, "mean-30.png", meanImage)
			// A solid glyph must fail both brightness and variance controls.
			control := textureSignal(textureTile(atlas, 0))
			for p, ink := range mask {
				if ink {
					control[p] = textureDark
				}
			}
			l1, l2 := textureMoments(control, mask)
			if l1 < 1.5 || l2 < 1.5 {
				t.Fatal("L1/L2 control was not detected")
			}
			for p := range control {
				control[p] = float64((p % frameWidth / 2) % 2)
			}
			if peak, _, _ := textureSeparation(t, control, mask); peak < .8 {
				t.Fatal("periodic carrier control was not detected")
			}
			for p := range control {
				v := 1.
				if (p%frameWidth+p/frameWidth)%2 != 0 {
					v = -1
				}
				if mask[p] {
					v = -v
				}
				control[p] = v
			}
			if textureCheckerDemodulation(control, mask) < .5 {
				t.Fatal("BPSK phase control was not detected")
			}
			for p := range control {
				control[p] = 0
				if mask[p] {
					control[p] = 1
				}
			}
			if textureMeanDifference(control, mask) < .02 {
				t.Fatal("stationary-background difference control was not detected")
			}
		}
	}
	failed := false
	for name, gate := range gates {
		for key, limit := range gate.Limits {
			v, ok := gate.Values[key]
			if !ok || math.IsNaN(v) || math.IsInf(v, 0) || v >= limit {
				gate.Status = "FAIL"
				failed = true
			}
		}
		t.Logf("%s: %+v", name, *gate)
	}
	report := map[string]any{"renderer": textureVersion, "samples": 10, "frames_per_sample": 30, "gates": gates, "human_readability": "NOT_RUN", "ocr_vlm_optical_flow": "NOT_RUN", "visual_absence_of_outlines": "NOT_RUN", "scope": "aggregate diagnostics only; 2px material grains sampled nearest at output resolution; live sequence covers TTL without replay; independent static engine remains historical/offline"}
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "metrics.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if failed {
		t.Fatal("Texture statistical gate FAIL; see metrics.json; no security/readability approval")
	}
}
