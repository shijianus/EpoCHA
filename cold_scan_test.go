package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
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
			active := step / 2
			for i, n := range total {
				// A dark decoy may cross a hidden location. The counterfactual
				// below tests for actual glyph leakage at every alpha value.
				if n == 0 || i != active && visible[i]*100 > 30*n {
					t.Fatalf("sample %d fragment %d position %d: visible %d/%d", index, step, i, visible[i], n)
				}
			}
			pct := visible[active] * 100 / total[active]
			if step%2 == 0 {
				if pct < 88 {
					t.Fatalf("sample %d fragment %d: complete view lost core contrast: %d%%", index, step, pct)
				}
				b := f.layers[active].bounds.Inset(-2)
				for y := b.Min.Y; y < b.Max.Y; y++ {
					for x := b.Min.X; x < b.Max.X; x++ {
						actual := decoded.At(ox+x, oy+y)
						if color.RGBAModel.Convert(actual) != f.image.At(x, y) {
							t.Fatalf("sample %d fragment %d: extra stroke or clipped feature in reading area", index, step)
						}
					}
				}
			} else if pct < 50 || pct > 95 {
				t.Fatalf("sample %d fragment %d: partial view has %d%% visible core", index, step, pct)
			}
			if extra < 120 || extra > 1600 {
				t.Fatalf("fragment %d: unexpected moving ink budget %d", step, extra)
			}
		}
	}
}

func TestR034HiddenInkDoesNotAffectPublicPixels(t *testing.T) {
	s, err := planAdaptive("O1b2iW", "adaptive", "hell", 319)
	if err != nil {
		t.Fatal(err)
	}
	for step := range 12 {
		phase := float64(step) * math.Pi / 6
		f := renderAdaptiveFrame(s, phase)
		isolated := renderAdaptiveFrame(s, phase)
		for i, l := range isolated.layers {
			if i == step/2 {
				continue
			}
			for p, a := range l.ink {
				if a != 0 {
					isolated.image.Pix[p] = isolated.background[p]
				}
			}
			clear(l.ink)
			isolated.layers[i].bounds = image.Rectangle{}
		}
		original := coldScanSlice(f, step, phase, s.phase)
		withoutHidden := coldScanSlice(isolated, step, phase, s.phase)
		if original != "" || withoutHidden != "" {
			t.Fatalf("fragment %d: unexpected scan rejection %q / %q", step, original, withoutHidden)
		}
		if !bytes.Equal(f.image.Pix, isolated.image.Pix) {
			t.Fatalf("fragment %d depends on hidden glyph pixels", step)
		}
	}
}

func TestR034VisibleMotion(t *testing.T) {
	for seed := range uint64(12) {
		s, err := planAdaptive("Ii0Oz7", "adaptive", "hell", seed)
		if err != nil {
			t.Fatal(err)
		}
		for i := range s.glyphs {
			phase := float64(i) * math.Pi / 3
			start := renderAdaptiveFrame(s, phase).layers[i]
			end := renderAdaptiveFrame(s, phase+math.Pi/6).layers[i]
			dy := end.bounds.Min.Y - start.bounds.Min.Y
			if dy == 0 || dy < -4 || dy > 4 {
				t.Fatalf("seed %d position %d: visible displacement %d", seed, i, dy)
			}
		}
	}
}

func TestR034RejectsDamagedScan(t *testing.T) {
	s, err := planAdaptive("Oi0Iz7", "adaptive", "hell", 7)
	if err != nil {
		t.Fatal(err)
	}
	for step := range 2 {
		phase := float64(step) * math.Pi / 6
		f := renderAdaptiveFrame(s, phase)
		if reason := coldScanSlice(f, step, phase, s.phase); reason != "" {
			t.Fatal(reason)
		}
		if step == 0 {
			l := f.layers[0]
			changed := 0
			for p, a := range l.ink {
				if a == 0 && image.Pt(p%frameWidth, p/frameWidth).In(l.bounds) {
					f.image.Pix[p] = 11
					changed++
				}
			}
			if changed == 0 || validateColdScan(f, step) != "scan-structure" {
				t.Fatal("extra ink filling the reading area did not trigger a rejection")
			}
		}
		copy(f.image.Pix, f.background)
		if validateColdScan(f, step) == "" {
			t.Fatalf("fragment %d accepted a blank image", step)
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
