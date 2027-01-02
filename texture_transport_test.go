package main

import (
    "context"
    "image"
    "math"
    "math/rand/v2"
    "testing"
)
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

// Validate the actual served compositor on a deterministic holdout, retaining
// all visible pixels and the loop seam. No private motion data is published.
func TestR046TransportHoldout(t *testing.T) {
    rng := rand.New(rand.NewPCG(4206001, 4206002))
    for sample := 0; sample < 24; sample++ {
        answer := make([]byte, letterCount)
        for i := range answer {
            answer[i] = textureAlphabet[rng.IntN(len(textureAlphabet))]
        }
        actual, err := newTextureFlow(string(answer), "hell", rng.Uint64())
        if err != nil { t.Fatal(err) }
        lo, hi, mu, sigma := 1., 0., 0., 0.
        frames := make([]*image.Paletted, textureFrames)
        owners := make([][]uint8, textureFrames)
        masks := make([]candidateFrame, textureFrames)
        for frame := range frames {
            frames[frame], masks[frame], err = actual.next(t.Context())
            if err != nil { t.Fatalf("holdout=%d generation rejected: %v", sample, err) }
            owners[frame] = append([]uint8(nil), actual.owners...)
        }
        for frame, tile := range frames {
            a, b := textureMoments(textureSignal(tile), textureCoverage(masks[frame]))
            mu, sigma = max(mu, a), max(sigma, b)
            previous := (frame + textureFrames - 1) % textureFrames
            var before, after textureMotion
            for layer := range after.offsets {
                x, y := textureVelocity(previous, layer)
                after.offsets[layer] = [2]int{x, y}
            }
            all, _ := textureIntegerAgreement(frames[previous], tile, owners[previous], owners[frame], before, after)
            for _, v := range all { lo, hi = min(lo, v), max(hi, v) }
        }
        t.Logf("holdout=%d L7 incl seam=%.6f..%.6f L1=%.6f L2=%.6f attempts=%d", sample, lo, hi, mu, sigma, actual.attempts)
        if lo < .94 || hi > .98 || mu >= 1.5 || sigma >= 1.5 || math.IsNaN(mu) || math.IsNaN(sigma) {
            t.Errorf("holdout %d rejected; do not publish", sample)
        }
    }
}

func TestR046TransportCancelled(t *testing.T) {
    ctx, cancel := context.WithCancel(t.Context())
    cancel()
    g, err := generateTextureSequence(ctx, "AC7DFQ", "hell", 4201)
    if err != context.Canceled || len(g.textureBits) != 0 {
        t.Fatal("cancelled transport published pixels", err)
    }
}
