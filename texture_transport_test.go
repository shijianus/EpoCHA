package main

import (
	"bytes"
	"image"
	"math"
	"math/rand/v2"
	"testing"
)

func TestR046ServedFlowMatchesValidatedTransport(t *testing.T) {
	frames, _, _ := textureTransportTrial(t, "AC7DFQ", 4201)
	flow, err := newTextureFlow("AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	for frame := 0; frame < textureFrames; frame++ {
		actual, _, err := flow.next(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(actual.Pix, frames[frame].Pix) {
			t.Fatalf("served frame %d differs from validated transport", frame)
		}
	}
}

func TestR046MaskDriftsInBothIntegerAxes(t *testing.T) {
	f, err := newTextureFlow("AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	seenX := map[int]bool{}
	px, py := 0., 0.
	for frame := 0; frame <= textureFrames; frame++ {
		x, y, angle := f.scene.pose(0, float64(frame)/textureFPS)
		if angle != 0 || int(x)%2 != 0 || int(y)%2 != 0 || math.Abs(x) > 8 || math.Abs(y) > 10 {
			t.Fatal("noninteger mask motion")
		}
		if frame > 0 && (math.Abs(x-px) > 2 || math.Abs(y-py) > 2 || (frame%3 != 0 && (x != px || y != py))) {
			t.Fatal("abrupt mask drift")
		}
		seenX[int(x)] = true
		px, py = x, y
	}
	if len(seenX) < 8 {
		t.Fatal("mask still only drifts vertically")
	}
}

// Experimental final-pixel transport. Never used to serve a challenge until
// the spatial and temporal gates pass together. All state stays server-side.
func textureTransportTrial(t *testing.T, answer string, seed uint64) ([]*image.Paletted, []candidateFrame, [][]uint8) {
	t.Helper()
	for attempt := 0; attempt < 4; attempt++ {
		trialSeed := seed
		if attempt > 0 {
			trialSeed = textureHash(seed ^ uint64(attempt)*0x91e10da5c79e7b1d)
		}
		frames, masks, owners, worst := textureTransportAttempt(t, answer, trialSeed)
		if worst < 1.4 {
			return frames, masks, owners
		}
		t.Logf("rejected transport attempt=%d predicted L1=%.6f", attempt, worst)
	}
	t.Fatal("all four transport fields rejected")
	return nil, nil, nil
}

func textureTransportAttempt(t *testing.T, answer string, seed uint64) ([]*image.Paletted, []candidateFrame, [][]uint8, float64) {
	t.Helper()
	f, err := newTextureFlow(answer, "hell", seed)
	if err != nil {
		t.Fatal(err)
	}
	const cells = textureNoiseWidth * textureNoiseHeight
	const nodes = textureFrames * cells
	parent := make([]int, nodes)
	owners := make([][]uint8, textureFrames)
	masks := make([]candidateFrame, textureFrames)
	for frame := 0; frame < textureFrames; frame++ {
		f.frame = frame
		masks[frame], err = f.currentMask()
		if err != nil {
			t.Fatal(err)
		}
		owners[frame] = append([]uint8(nil), f.owners...)
		previous := (frame + textureFrames - 1) % textureFrames
		for p, owner := range f.owners {
			dx, dy := textureVelocity(previous, int(owner))
			x := (p%textureNoiseWidth - dx + textureNoiseWidth) % textureNoiseWidth
			y := (p/textureNoiseWidth - dy + textureNoiseHeight) % textureNoiseHeight
			parent[frame*cells+p] = previous*cells + y*textureNoiseWidth + x
		}
	}
	state, values := make([]uint8, nodes), make([]uint8, nodes)
	component := make([]int, nodes)
	components := 0
	flip := func(p int) uint8 {
		if textureHash(seed^uint64(p)*0xd1b54a32d192ed03^0x7215ba97)%10000 < 330 {
			return 1
		}
		return 0
	}
	path := make([]int, 0, textureFrames*2)
	for start := 0; start < nodes; start++ {
		if state[start] != 0 {
			continue
		}
		path = path[:0]
		p := start
		for state[p] == 0 {
			state[p] = 1
			path = append(path, p)
			p = parent[p]
		}
		if state[p] == 1 {
			first := len(path) - 1
			for path[first] != p {
				first--
			}
			cycle := path[first:]
			anchor := int(textureHash(seed^uint64(p)^0x4635fbd2) % uint64(len(cycle)))
			root := cycle[anchor]
			values[root] = uint8(textureHash(seed^uint64(root)^0xa15736d1) & 1)
			component[root] = components
			components++
			state[root] = 2
			for k := 1; k < len(cycle); k++ {
				u := cycle[(anchor-k+len(cycle))%len(cycle)]
				values[u] = values[parent[u]] ^ flip(u)
				component[u] = component[parent[u]]
				state[u] = 2
			}
		}
		for i := len(path) - 1; i >= 0; i-- {
			u := path[i]
			if state[u] != 2 {
				values[u] = values[parent[u]] ^ flip(u)
				component[u] = component[parent[u]]
				state[u] = 2
			}
		}
	}
	// Choose the initial polarity of whole transport components. A component
	// flip preserves every temporal equality, including disocclusions and seam.
	coefficients := make([]float64, components*textureFrames)
	weights := make(map[[2]int][]float64)
	var residual [textureFrames]float64
	for frame := 0; frame < textureFrames; frame++ {
		x, y, _ := f.scene.pose(0, float64(frame)/textureFPS)
		key := [2]int{int(x), int(y)}
		w, ok := weights[key]
		if !ok {
			coverage := textureCoverage(masks[frame])
			n := 0
			for _, inside := range coverage {
				if inside {
					n++
				}
			}
			w = make([]float64, candidatePixels)
			for p, inside := range coverage {
				w[p] = -1 / float64(candidatePixels-n)
				if inside {
					w[p] = 1 / float64(n)
				}
			}
			w = textureGaussian(w)
			weights[key] = w
		}
		for p, v := range values[frame*cells : (frame+1)*cells] {
			x, y := p%textureNoiseWidth*2, p/textureNoiseWidth*2
			weight := w[y*frameWidth+x] + w[y*frameWidth+x+1] + w[(y+1)*frameWidth+x] + w[(y+1)*frameWidth+x+1]
			coefficient := (float64(v) - .5) * 138 * weight
			coefficients[component[frame*cells+p]*textureFrames+frame] += coefficient
			residual[frame] += coefficient
		}
	}
	polarity := make([]uint8, components)
	for pass := 0; pass < 32; pass++ {
		changed := false
		for c := 0; c < components; c++ {
			vector := coefficients[c*textureFrames : (c+1)*textureFrames]
			gain := 0.
			for frame, coefficient := range vector {
				before := residual[frame] * residual[frame]
				after := (residual[frame] - 2*coefficient) * (residual[frame] - 2*coefficient)
				gain += before*before + .1*before - after*after - .1*after
			}
			if gain > 1e-12 {
				polarity[c] ^= 1
				changed = true
				for frame, coefficient := range vector {
					residual[frame] -= 2 * coefficient
					vector[frame] = -coefficient
				}
			}
		}
		// Coupled flips can escape a one-component local minimum without
		// changing any transport edge. Work is bounded independently of data.
		worst := 0.
		for _, v := range residual {
			worst = max(worst, math.Abs(v))
		}
		if worst > 1.1 {
			for pair := 0; pair < 4096; pair++ {
				key := textureHash(seed ^ uint64(pass)*0xd1b54a32d192ed03 ^ uint64(pair))
				a := int(key % uint64(components))
				b := int(textureHash(key) % uint64(components))
				if a == b {
					continue
				}
				va, vb := coefficients[a*textureFrames:(a+1)*textureFrames], coefficients[b*textureFrames:(b+1)*textureFrames]
				gain := 0.
				for frame := range residual {
					before := residual[frame] * residual[frame]
					after := residual[frame] - 2*(va[frame]+vb[frame])
					after *= after
					gain += before*before + .1*before - after*after - .1*after
				}
				if gain > 1e-12 {
					polarity[a] ^= 1
					polarity[b] ^= 1
					changed = true
					for frame := range residual {
						residual[frame] -= 2 * (va[frame] + vb[frame])
						va[frame], vb[frame] = -va[frame], -vb[frame]
					}
				}
			}
		}
		if !changed {
			break
		}
	}
	for p := range values {
		values[p] ^= polarity[component[p]]
	}
	frames := make([]*image.Paletted, textureFrames)
	for frame := range frames {
		im := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), textureLivePalette)
		for p, v := range values[frame*cells : (frame+1)*cells] {
			x, y := p%textureNoiseWidth*2, p/textureNoiseWidth*2
			for yy := 0; yy < 2; yy++ {
				for xx := 0; xx < 2; xx++ {
					im.SetColorIndex(x+xx, y+yy, v)
				}
			}
		}
		frames[frame] = im
	}
	worst := 0.
	for _, v := range residual {
		worst = max(worst, math.Abs(v))
	}
	return frames, masks, owners, worst
}

func TestR046TransportSpatialAndTemporalGates(t *testing.T) {
	failed := false
	for sample, answer := range []string{"AC7DFQ", "H4P7RG", "MW9WMQ", "G9RYPJ", "H6J3K6", "A3MAF9"} {
		frames, masks, owners := textureTransportTrial(t, answer, uint64(4201+sample))
		signals, union := make([][]float64, textureFrames), make([]bool, candidatePixels)
		lo, hi, mu, sigma := 1., 0., 0., 0.
		for frame, tile := range frames {
			signals[frame] = textureSignal(tile)
			for p, inside := range textureCoverage(masks[frame]) {
				union[p] = union[p] || inside
			}
			a, b := textureMoments(textureSignal(tile), textureCoverage(masks[frame]))
			mu, sigma = max(mu, a), max(sigma, b)
			previous := (frame + textureFrames - 1) % textureFrames
			var before, after textureMotion
			for layer := range after.offsets {
				x, y := textureVelocity(previous, layer)
				after.offsets[layer] = [2]int{x, y}
			}
			all, _ := textureIntegerAgreement(frames[previous], tile, owners[previous], owners[frame], before, after)
			for _, v := range all {
				lo, hi = min(lo, v), max(hi, v)
			}
		}
		t.Logf("sample=%d L7 inclusive incl seam=%.6f..%.6f L1=%.6f L2=%.6f", sample, lo, hi, mu, sigma)
		if lo < .94 || hi > .98 || mu >= 1.5 || sigma >= 1.5 || math.IsNaN(mu) || math.IsNaN(sigma) {
			failed = true
		}
		dx, dy := textureBestSequenceShift(signals)
		mean := make([]float64, candidatePixels)
		for frame := 1; frame < textureFrames; frame++ {
			for y := 8; y < frameHeight-8; y++ {
				for x := 8; x < frameWidth-8; x++ {
					p := y*frameWidth + x
					mean[p] += math.Abs(signals[frame][p]-signals[frame-1][(y-dy)*frameWidth+x-dx]) / (textureFrames - 1)
				}
			}
		}
		delta, snr, corr := textureCropMetrics(mean, union)
		t.Logf("sample=%d constant global L5 dx=%d dy=%d delta=%.6f SNR=%.6f correlation=%.6f", sample, dx, dy, delta, snr, corr)
		if delta >= 1.5 || snr >= .3 || corr >= .15 {
			failed = true
		}
	}
	if failed {
		t.Fatal("experimental transport rejected; do not adopt or publish")
	}
}

func TestR046TransportHoldout(t *testing.T) {
	rng := rand.New(rand.NewPCG(4206001, 4206002))
	for sample := 0; sample < 24; sample++ {
		answer := make([]byte, letterCount)
		for i := range answer {
			answer[i] = textureAlphabet[rng.IntN(len(textureAlphabet))]
		}
		seed := rng.Uint64()
		frames, masks, owners := textureTransportTrial(t, string(answer), seed)
		actual, err := newTextureFlow(string(answer), "hell", seed)
		if err != nil {
			t.Fatal(err)
		}
		lo, hi, mu, sigma := 1., 0., 0., 0.
		for frame, tile := range frames {
			served, _, err := actual.next(t.Context())
			if err != nil || !bytes.Equal(served.Pix, tile.Pix) {
				t.Fatalf("holdout=%d frame=%d actual transport differs: %v", sample, frame, err)
			}
			a, b := textureMoments(textureSignal(tile), textureCoverage(masks[frame]))
			mu, sigma = max(mu, a), max(sigma, b)
			previous := (frame + textureFrames - 1) % textureFrames
			var before, after textureMotion
			for layer := range after.offsets {
				x, y := textureVelocity(previous, layer)
				after.offsets[layer] = [2]int{x, y}
			}
			all, _ := textureIntegerAgreement(frames[previous], tile, owners[previous], owners[frame], before, after)
			for _, v := range all {
				lo, hi = min(lo, v), max(hi, v)
			}
		}
		t.Logf("holdout=%d L7=%.6f..%.6f L1=%.6f L2=%.6f", sample, lo, hi, mu, sigma)
		if lo < .94 || hi > .98 || mu >= 1.5 || sigma >= 1.5 || math.IsNaN(mu) || math.IsNaN(sigma) {
			t.Errorf("holdout %d rejected; do not adopt or publish", sample)
		}
	}
}
