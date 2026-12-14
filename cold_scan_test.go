package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"math"
	"slices"
	"testing"
)

func TestR034PublicScan(t *testing.T) {
	for index, answer := range []string{"Oo0Il1", "WWWWa0", "Aa0bZ9", "y7Gqj8", "Il1Oo0"} {
		seed := uint64(index + 17)
		atlas, report, err := adaptiveAtlas(t.Context(), answer, "adaptive", "hell", seed)
		if err != nil {
			t.Fatal(err, report)
		}
		question, err := encodeFogLetters(atlas, answer)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.StdEncoding.DecodeString(question.image)
		if err != nil || len(raw) > 65536 {
			t.Fatal("invalid asset", err)
		}
		decoded, err := png.Decode(bytes.NewReader(raw))
		if err != nil || decoded.Bounds() != image.Rect(0, 0, 1056, 288) {
			t.Fatal("invalid scan geometry", err)
		}
		// Compare the actual wire pixels with private glyph support, including narrow characters.
		s, err := planAdaptive(answer, "adaptive", "hell", seed+uint64(report.Attempts-1)*0x9e3779b97f4a7c15)
		if err != nil {
			t.Fatal(err)
		}
		for step := range 12 {
			f := renderAdaptiveFrame(s, float64(step)*math.Pi/6)
			ox, oy := step%4*264, step/4*96
			var extra int
			var total, visible [6]int
			for p, bg := range f.background {
				ink := decoded.At(ox+p%264, oy+p/264)
				dark := adaptiveContrast(ink, adaptivePalette[bg]) >= 4.5
				blank := true
				for i, l := range f.layers {
					if l.ink[p] > 0 {
						blank = false
					}
					if l.ink[p] >= 180 {
						total[i]++
						if dark {
							visible[i]++
						}
					}
				}
				if dark && blank {
					extra++
				}
			}
			for i, n := range total {
				want := i == step/2 || step%2 == 1 && i == step/2+1
				if n == 0 || want && visible[i]*100 < 88*n || !want && visible[i]*100 > 30*n {
					t.Fatalf("sample %d fragment %d position %d: visible %d/%d, want lit=%v", index, step, i, visible[i], n, want)
				}
			}
			if extra < 120 || extra > 1600 {
				t.Fatalf("fragment %d: unexpected moving ink budget %d", step, extra)
			}
		}
	}
}

func TestR034GlyphMotionLoops(t *testing.T) {
	s, err := planAdaptive("K8eQx0", "adaptive", "hell", 87)
	if err != nil {
		t.Fatal(err)
	}
	first, last := renderAdaptiveFrame(s, 0), renderAdaptiveFrame(s, 2*math.Pi)
	var low, high [6]int
	for i, l := range first.layers {
		if !slices.Equal(l.ink, last.layers[i].ink) {
			t.Fatalf("position %d: discontinuity at cycle boundary", i)
		}
		low[i], high[i] = l.bounds.Min.Y, l.bounds.Min.Y
	}
	for step := 1; step < 12; step++ {
		f := renderAdaptiveFrame(s, float64(step)*math.Pi/6)
		for i, l := range f.layers {
			low[i] = min(low[i], l.bounds.Min.Y)
			high[i] = max(high[i], l.bounds.Min.Y)
		}
	}
	for i := range low {
		if high[i]-low[i] < 5 || high[i]-low[i] > 12 {
			t.Errorf("position %d: vertical excursion %d", i, high[i]-low[i])
		}
	}
}
