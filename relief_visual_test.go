package main

import (
	"context"
	"crypto/sha256"
	"image"
	"testing"
)

func TestR032ReliefCoverageAndQuality(t *testing.T) {
	answers := []string{"Oo0Il1", "Zz2Ss5", "Bb8Pp9", "Cc0Vv1", "Ss5Vv2"}
	for _, c := range fogAlphabet {
		a := []byte("Aa0bZ9")
		a[3] = byte(c)
		answers = append(answers, string(a))
	}
	for i, answer := range answers {
		atlas, report, err := reliefAtlas(t.Context(), answer, "hell", uint64(i+71))
		if err != nil || atlas == nil || report.Attempts < 1 || report.Attempts > 4 {
			t.Fatalf("sample %d: %v %+v", i, err, report)
		}
		if atlas.Bounds() != image.Rect(0, 0, 264, 96) {
			t.Fatal("relief must use the existing single-frame contract")
		}
		if _, err := encodeFogLetters(atlas, answer); err != nil {
			t.Fatal(err)
		}
	}
	a, _, err := reliefAtlas(t.Context(), "Aa0bZ9", "hell", 120)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := reliefAtlas(t.Context(), "Aa0bZ9", "hell", 121)
	if err != nil || sha256.Sum256(a.Pix) == sha256.Sum256(b.Pix) {
		t.Fatal("same-answer scenes must vary", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, report, err := reliefAtlas(ctx, "Aa0bZ9", "hell", 1); err == nil || report.Attempts != 0 {
		t.Fatal("cancelled work started", err, report)
	}
	for _, level := range []string{"classic", "easy", "standard", "enhanced", "invalid"} {
		if _, _, err := reliefAtlas(t.Context(), "Aa0bZ9", level, 1); err == nil {
			t.Fatalf("non-hell relief accepted: %s", level)
		}
	}
}

func TestR032ReliefGuardRejectsDamage(t *testing.T) {
	scene, err := planAdaptive("Oo0Il1", "adaptive-negative", "hell", 71)
	if err != nil {
		t.Fatal(err)
	}
	frame := renderReliefFrame(scene)
	if reason := validateRelief(frame); reason != "" {
		t.Fatal(reason)
	}
	for _, damage := range []string{"contrast", "clip", "order", "polarity"} {
		f := renderReliefFrame(scene)
		switch damage {
		case "contrast":
			copy(f.image.Pix, f.background)
		case "clip":
			f.layers[0].bounds.Min.X = 0
		case "order":
			f.layers[1].bounds = f.layers[0].bounds
		case "polarity":
			for p := range f.background {
				f.background[p] = 0
				if f.layers[0].ink[p] > 180 {
					f.image.Pix[p] = 11
				}
			}
		}
		if validateRelief(f) == "" {
			t.Fatalf("damage accepted: %s", damage)
		}
	}
}
