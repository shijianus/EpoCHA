package main

import (
	"image"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestR041TextureAlphabetGeometry(t *testing.T) {
	if textureAlphabet != "34679ACDEFGHJKMNPQRTUVWXY" || len(textureAlphabet) != 25 {
		t.Fatal("wrong alphabet")
	}
	for _, c := range textureAlphabet {
		for seed := range uint64(8) {
			for _, static := range []bool{false, true} {
				f, err := textureLayout(strings.Repeat(string(c), 6), rand.New(rand.NewPCG(seed, seed+1)), static)
				if err != nil || validateTexture(f) != "" {
					t.Fatalf("glyph %c seed %d static=%v: %v", c, seed, static, err)
				}
				for _, g := range f.Glyphs {
					m := &image.Alpha{Pix: g, Stride: frameWidth, Rect: image.Rect(0, 0, frameWidth, frameHeight)}
					box := textureInkBounds(m)
					if box.Empty() || !box.In(image.Rect(2, 2, frameWidth-2, frameHeight-2)) {
						t.Fatal("clipped glyph")
					}
					if !static && (box.Dy() < 57 || box.Dy() > 68) {
						t.Fatalf("cap height outside 60–70%%: %v", box)
					}
				}
			}
		}
	}
}

func TestR041TextureNoiseLifetime(t *testing.T) {
	rng := rand.New(rand.NewPCG(41, 42))
	f := newTextureNoise(rng)
	before := append([]uint8(nil), f...)
	selected := refreshTextureNoise(f, rng)
	changed := 0
	for i, b := range before {
		if f[i] != b {
			changed++
		}
	}
	selection := float64(selected) / float64(len(f))
	// Redrawing a fair bit leaves it unchanged half the time.
	mutation := float64(changed) / float64(len(f))
	if selection < .15 || selection > .25 || mutation < .07 || mutation > .13 {
		t.Fatalf("redrawn=%f changed=%f", selection, mutation)
	}
	if textureFPS < 30 || textureFPS > 60 || textureGrain != 2 || textureSpeed != 2 {
		t.Fatal("playback settings outside contract")
	}
}
