package main

import (
	"encoding/json"
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestR042CoherenceConfiguration(t *testing.T) {
	if textureFPS != 30 || textureGrain != 2 {
		t.Fatal("cadence/grain")
	}
	for level, p := range textureProfiles {
		if p.Refresh < .02 || p.Refresh > .04 || 1000/(30*p.Refresh) < 800 {
			t.Fatal("refresh/lifetime", level, p.Refresh)
		}
	}
	var motion textureMotion
	for frame := 0; frame < 60; frame++ {
		bx, by := textureVelocity(frame, 0)
		for layer := 1; layer < textureLayers; layer++ {
			x, y := textureVelocity(frame, layer)
			if bx*x+by*y > 0 || x*x+y*y < 1 || x*x+y*y > 4 {
				t.Fatal("directions", frame, layer)
			}
		}
		motion.step(1. / 30)
	}
	for _, offset := range motion.offsets {
		if offset != [2]int{} {
			t.Fatal("nonclosed motion", offset)
		}
	}
}

func TestR042IntegerMotionAndLifetime(t *testing.T) {
	changed, total := 0, 0
	for y := 0; y < 48; y++ {
		for x := 0; x < 132; x++ {
			for frame := 1; frame <= 60; frame++ {
				if textureBit(42, 0, x, y, frame) != textureBit(42, 0, x, y, frame-1) {
					changed++
				}
				total++
			}
		}
	}
	rate := float64(changed) / float64(total)
	if rate < .02 || rate > .04 {
		t.Fatal("actual flip rate", rate)
	}
	t.Logf("actual flips %.6f; mean inter-flip lifetime %.2f ms (cycling cells 1000ms)", rate, 1000/(30*rate))
}

// Trace actual final pixels. The inclusive score keeps disocclusions; the
// continuous score additionally checks that the same layer was visible.
func textureIntegerAgreement(a, b *image.Paletted, ao, bo []uint8, previous, current textureMotion) ([2]float64, [2]float64) {
	var count, match, stable, stableMatch [2]int
	for y := 0; y < textureNoiseHeight; y++ {
		for x := 0; x < textureNoiseWidth; x++ {
			owner := int(bo[y*textureNoiseWidth+x])
			o, p := current.offsets[owner], previous.offsets[owner]
			px, py := x-o[0]+p[0], y-o[1]+p[1]
			if px < 0 || px >= textureNoiseWidth || py < 0 || py >= textureNoiseHeight {
				continue
			}
			k := 0
			if owner > 0 && owner <= letterCount {
				k = 1
			}
			count[k]++
			same := a.ColorIndexAt(px*2, py*2) == b.ColorIndexAt(x*2, y*2)
			if same {
				match[k]++
			}
			if ao[py*textureNoiseWidth+px] == uint8(owner) {
				stable[k]++
				if same {
					stableMatch[k]++
				}
			}
		}
	}
	var all, visible [2]float64
	for k := range all {
		all[k] = float64(match[k]) / float64(count[k])
		visible[k] = float64(stableMatch[k]) / float64(stable[k])
	}
	return all, visible
}

func TestR042CoherenceL7(t *testing.T) {
	dir := os.Getenv("EPOCHA_TEXTURE_L7_OUT")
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
			flow, err := newTextureFlow(answer, level, uint64(4201+sample))
			if err != nil {
				t.Fatal(err)
			}
			before, _, err := flow.next(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			minAll, maxAll, minVisible, maxVisible := [2]float64{1, 1}, [2]float64{}, [2]float64{1, 1}, [2]float64{}
			for frame := 1; frame < 60; frame++ {
				motion := flow.motion
				owners := append([]uint8(nil), flow.owners...)
				after, _, err := flow.next(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				if frame%15 != 0 {
					all, visible := textureIntegerAgreement(before, after, owners, flow.owners, motion, flow.motion)
					for k := range all {
						minAll[k] = min(minAll[k], all[k])
						maxAll[k] = max(maxAll[k], all[k])
						minVisible[k] = min(minVisible[k], visible[k])
						maxVisible[k] = max(maxVisible[k], visible[k])
						if all[k] < .94 || all[k] > .98 {
							failed = true
						}
					}
				}
				before = after
			}
			name := level + "-" + string(rune('0'+sample))
			results[name] = map[string]any{"all_min": minAll, "all_max": maxAll, "continuous_min": minVisible, "continuous_max": maxVisible}
			t.Log(name, "inclusive", minAll, maxAll, "continuous", minVisible, maxVisible)
		}
	}
	status := "PASS"
	if failed {
		status = "FAIL"
	}
	raw, _ := json.MarshalIndent(map[string]any{"status": status, "results": results, "threshold": [2]float64{.94, .98}, "human_readability": "NOT_RUN", "occlusion": "included in all; continuous reported separately"}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "l7.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if failed {
		t.Fatal("L7 inclusive final pixels outside 94–98%; not accepted")
	}
}

func TestR045TextureEverySingleFrameL1L2(t *testing.T) {
	dir := os.Getenv("EPOCHA_TEXTURE_L7_OUT")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	results := map[string]any{}
	worstMu, worstSigma := 0., 0.
	for sample, answer := range []string{"AC7DFQ", "H4P7RG", "MW9WMQ", "G9RYPJ", "H6J3K6", "A3MAF9"} {
		flow, err := newTextureFlow(answer, "hell", uint64(4201+sample))
		if err != nil {
			t.Fatal(err)
		}
		values := make([][2]float64, 60)
		for frame := 0; frame < 60; frame++ {
			tile, mask, err := flow.next(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			mu, sigma := textureMoments(textureSignal(tile), textureCoverage(mask))
			values[frame] = [2]float64{mu, sigma}
			worstMu = max(worstMu, mu)
			worstSigma = max(worstSigma, sigma)
		}
		results[string(rune('0'+sample))] = values
	}
	raw, _ := json.MarshalIndent(map[string]any{"samples": 6, "frames": 60, "max_delta_mu": worstMu, "max_delta_sigma": worstSigma, "results": results}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "single-frames.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Log("L1/L2 worst", worstMu, worstSigma)
	if math.IsNaN(worstMu) || math.IsNaN(worstSigma) || worstMu >= 1.5 || worstSigma >= 1.5 {
		t.Fatal("L1/L2 single-frame gate FAIL")
	}
}

func TestR042LiveGlyphGeometry(t *testing.T) {
	for _, c := range textureAlphabet {
		flow, err := newTextureFlow(string([]rune{c, c, c, c, c, c}), "hell", 4201)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range flow.scene.base.Glyphs {
			box := textureInkBounds(&image.Alpha{Pix: g, Stride: frameWidth, Rect: image.Rect(0, 0, frameWidth, frameHeight)})
			height := float64(box.Dy()) / frameHeight
			if height < .68 || height > .75 {
				t.Fatal("cap height", height)
			}
		}
		for frame := 0; frame < 60; frame++ {
			if reason := validateTexture(flow.scene.masks(float64(frame) / 30)); reason != "" {
				t.Fatal(c, frame, reason)
			}
		}
	}
}

func TestR045L7RejectsFrozenAndBoiling(t *testing.T) {
	flow, err := newTextureFlow("AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := flow.next(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	b := image.NewPaletted(a.Rect, a.Palette)
	for y := 0; y < textureNoiseHeight; y++ {
		for x := 0; x < textureNoiseWidth; x++ {
			v := uint8(textureHash(uint64(y*textureNoiseWidth+x)) & 1)
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					b.SetColorIndex(x*2+dx, y*2+dy, v)
				}
			}
		}
	}
	frozen, _ := textureIntegerAgreement(a, a, flow.owners, flow.owners, textureMotion{}, textureMotion{})
	boiling, _ := textureIntegerAgreement(a, b, flow.owners, flow.owners, textureMotion{}, textureMotion{})
	for k := range frozen {
		if frozen[k] != 1 || boiling[k] < .4 || boiling[k] > .6 {
			t.Fatal("L7 negative controls", frozen, boiling)
		}
	}
}
