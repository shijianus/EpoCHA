package main

import (
	"context"
	"crypto/sha256"
	"testing"
)

func TestR030AnimationIsTwelveDistinctFrames(t *testing.T) {
	for _, level := range candidateLevels {
		atlas, _, err := adaptiveAtlas(context.Background(), "Oo0Il1", "adaptive", level, 42)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[[32]byte]bool{}
		for frame := 0; frame < 12; frame++ {
			buf := make([]byte, 0, candidatePixels)
			for y := 0; y < 96; y++ {
				start := (frame/4*96+y)*atlas.Stride + frame%4*264
				buf = append(buf, atlas.Pix[start:start+264]...)
			}
			sum := sha256.Sum256(buf)
			if seen[sum] {
				t.Fatal("repeated static frame", level, frame)
			}
			seen[sum] = true
		}
	}
}
