package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
)

// Exact global optimum: all 289 integer shifts share one displacement across
// all 59 adjacent pairs. Every pixel in the same fixed crop is counted.
func textureBestSequenceShift(frames [][]float64) (int, int) {
	packed := make([][frameHeight][6]uint64, len(frames))
	for i, a := range frames {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, v := range a {
			lo = min(lo, v)
			hi = max(hi, v)
		}
		for p, v := range a {
			if v == hi {
				packed[i][p/frameWidth][(p%frameWidth)/64] |= uint64(1) << uint((p%frameWidth)%64)
			}
		}
	}
	chunk := func(row *[6]uint64, x int) uint64 {
		word, offset := x/64, uint(x%64)
		if offset == 0 {
			return row[word]
		}
		return row[word]>>offset | row[word+1]<<(64-offset)
	}
	best, bx, by := math.MaxInt, 0, 0
	for dy := -8; dy <= 8; dy++ {
		for dx := -8; dx <= 8; dx++ {
			score := 0
			for i := 1; i < len(frames); i++ {
				for y := 8; y < frameHeight-8; y++ {
					for x := 8; x < frameWidth-8; x += 64 {
						n := min(64, frameWidth-8-x)
						diff := chunk(&packed[i][y], x) ^ chunk(&packed[i-1][y-dy], x-dx)
						if n < 64 {
							diff &= (uint64(1) << uint(n)) - 1
						}
						score += bits.OnesCount64(diff)
					}
				}
			}
			if score < best {
				best, bx, by = score, dx, dy
			}
		}
	}
	return bx, by
}

func TestR045GlobalSequenceAlignmentL5(t *testing.T) {
	dir := os.Getenv("EPOCHA_TEXTURE_L5_OUT")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	failed := false
	results := map[string]any{}
	for sample, answer := range []string{"AC7DFQ", "H4P7RG", "MW9WMQ", "G9RYPJ", "H6J3K6", "A3MAF9"} {
		flow, err := newTextureFlow(answer, "hell", uint64(4201+sample))
		if err != nil {
			t.Fatal(err)
		}
		frames := make([][]float64, 60)
		union := make([]bool, candidatePixels)
		for i := range frames {
			tile, mask, err := flow.next(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			frames[i] = textureSignal(tile)
			coverage := textureCoverage(mask)
			for p, v := range coverage {
				union[p] = union[p] || v
			}
		}
		dx, dy := textureBestSequenceShift(frames)
		mean := make([]float64, candidatePixels)
		for i := 1; i < 60; i++ {
			for y := 8; y < frameHeight-8; y++ {
				for x := 8; x < frameWidth-8; x++ {
					p := y*frameWidth + x
					mean[p] += math.Abs(frames[i][p]-frames[i-1][(y-dy)*frameWidth+x-dx]) / 59
				}
			}
		}
		delta, snr, corr := textureCropMetrics(mean, union)
		status := "PASS"
		if delta >= 1.5 || snr >= .3 || corr >= .15 {
			status = "FAIL"
			failed = true
		}
		name := fmt.Sprintf("global-60-%d", sample)
		textureAttackImages(t, dir, name, mean)
		results[name] = map[string]any{"status": status, "dx": dx, "dy": dy, "delta_mu": delta, "snr": snr, "correlation": corr}
		t.Log(name, status, dx, dy, delta, snr, corr)
	}
	raw, _ := json.MarshalIndent(map[string]any{"frames": 60, "pairs": 59, "search": "one constant global shift over all 289 candidates; full pixels; common 8px crop", "results": results}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "global-60.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if failed {
		t.Fatal("L5 constant global alignment FAIL; no anti-recognition acceptance")
	}
}

func TestR045GlobalShiftMatchesPairReference(t *testing.T) {
	flow, err := newTextureFlow("AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := flow.next(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := flow.next(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	fa, fb := textureSignal(a), textureSignal(b)
	x, y := textureBestSequenceShift([][]float64{fa, fb})
	rx, ry, _ := textureBestShiftReference(fb, fa)
	if x != rx || y != ry {
		t.Fatal("global optimum changed reference", x, y, rx, ry)
	}
}

func TestR045GlobalAttackDetectsVulnerableControl(t *testing.T) {
	flow, err := newTextureFlow("AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	mask := textureCoverage(flow.scene.base)
	frames := make([][]float64, 60)
	for frame := range frames {
		a := make([]float64, candidatePixels)
		for p := range a {
			x, y := p%frameWidth/2, p/frameWidth/2
			v := textureBit(101, 0, x+frame, y, 0)
			if mask[p] {
				v = textureBit(102, 0, x-frame, y, 0)
			}
			a[p] = float64(textureDark) + float64(v)*(textureLight-textureDark)
		}
		frames[frame] = a
	}
	dx, dy := textureBestSequenceShift(frames)
	mean := make([]float64, candidatePixels)
	for i := 1; i < len(frames); i++ {
		for y := 8; y < frameHeight-8; y++ {
			for x := 8; x < frameWidth-8; x++ {
				p := y*frameWidth + x
				mean[p] += math.Abs(frames[i][p]-frames[i-1][(y-dy)*frameWidth+x-dx]) / 59
			}
		}
	}
	delta, snr, corr := textureCropMetrics(mean, mask)
	if delta < 1.5 || snr < .3 || corr < .15 {
		t.Fatal("global attack failed vulnerable control", dx, dy, delta, snr, corr)
	}
	t.Log("vulnerable control detected", dx, dy, delta, snr, corr)
}
