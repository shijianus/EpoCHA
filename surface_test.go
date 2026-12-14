package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"testing"
)

func TestR033SurfaceCrossesInkAndDisplacesStrokes(t *testing.T) {
	for _, answer := range []string{"lvn00T", "Oo0Il1", "WWWWa0", "Aa0bZ9", "wwi1Gg"} {
		for seed := uint64(0); seed < 24; seed++ {
			atlas, report, err := adaptiveAtlas(context.Background(), answer, "adaptive-negative", "hell", seed)
			if err != nil || report.Attempts < 1 || report.Attempts > 4 {
				t.Fatalf("seed %d: %v %+v", seed, err, report)
			}
			s, err := planAdaptive(answer, "adaptive-negative", "hell", seed+uint64(report.Attempts-1)*0x9e3779b97f4a7c15)
			if err != nil {
				t.Fatal(err)
			}
			frame := renderAdaptiveFrame(s, 0)
			if !bytes.Equal(atlas.Pix, frame.image.Pix) || validateAdaptive(frame) != "" {
				t.Fatal("live atlas differs from inspected frame or failed quality checks")
			}
			// Relief uses the same layout with the original sampling coordinates.
			plain := renderReliefFrame(s)
			var shades [2]map[byte]int
			for i := range shades {
				shades[i] = make(map[byte]int)
			}
			for _, bg := range frame.background {
				_, green, _, _ := atlas.Palette[bg].RGBA()
				side := 0
				if green < 128*257 {
					side = 1
				}
				shades[side][bg]++
			}
			for side, counts := range shades {
				var substantial int
				for _, n := range counts {
					if n >= 80 {
						substantial++
					}
				}
				if substantial < 4 {
					t.Fatalf("flat background on side %d, seed %d: %v", side, seed, counts)
				}
			}
			for i, l := range frame.layers {
				var dark, light, offset int
				for p, a := range l.ink {
					if a < 180 {
						continue
					}
					_, green, _, _ := atlas.Palette[frame.background[p]].RGBA()
					if green < 128*257 {
						dark++
						if plain.layers[i].ink[p] < 120 {
							offset++
						}
					} else {
						light++
					}
				}
				if min(dark, light) < 8 || offset < 2 {
					t.Fatalf("seed %d glyph %d: dark=%d light=%d shifted=%d", seed, i, dark, light, offset)
				}
			}
		}
	}
}

func TestR033StaticBatch(t *testing.T) {
	largest, attempts := 0, 0
	for range 500 {
		g, err := generateVisualQuestion("text-recognition", "hell", "adaptive-negative")
		if err != nil {
			t.Fatalf("generation: %v %+v", err, g.renderReport)
		}
		data, err := base64.StdEncoding.DecodeString(g.image)
		if err != nil || len(data) > 65536 || !validTextAnswer(g.answer) {
			t.Fatal("invalid question or PNG budget")
		}
		im, err := png.Decode(bytes.NewReader(data))
		if err != nil || im.Bounds() != image.Rect(0, 0, 264, 96) {
			t.Fatal("single-frame PNG required")
		}
		largest = max(largest, len(data))
		attempts += g.renderReport.Attempts
	}
	t.Logf("questions=500 attempts=%d maximum_png_bytes=%d", attempts, largest)
}
