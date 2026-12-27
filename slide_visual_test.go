package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"slices"
	"strings"
	"testing"
)

func TestR039SlideOptInAndRedemption(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	const origin = "https://test.example"
	issue := func(mode string) (challengeDTO, error) {
		return e.issueVisualReplacing(ctx, "test", origin, "hell", "text-recognition", "visual", "", mode)
	}
	if err := e.configureVisualModes([]string{"slide", "texture"}); err != nil {
		t.Fatal(err)
	}
	r032Site(t, e, []string{"texture"})
	if _, err := issue("slide"); !errors.Is(err, errRejected) {
		t.Fatal("slide requires site opt-in")
	}
	r032Site(t, e, []string{"slide", "texture"})
	if err := e.configureVisualModes([]string{"texture"}); err != nil {
		t.Fatal(err)
	}
	if _, err := issue("slide"); !errors.Is(err, errRejected) {
		t.Fatal("slide requires global opt-in")
	}
	if err := e.configureVisualModes([]string{"slide", "texture"}); err != nil {
		t.Fatal(err)
	}
	modes := e.textRenderModes(ctx, "test")
	if len(modes) != 2 || modes[0].ID != "texture" || modes[1].ID != "slide" || modes[1].Group != "candidate" ||
		modes[1].Presentation != "interactive" || !slices.Equal(modes[1].Levels, []string{"hell"}) {
		t.Fatalf("unexpected catalog or changed default: %+v", modes)
	}
	for _, level := range candidateLevels[:4] {
		if _, err := generateVisualQuestion("text-recognition", level, "slide"); !errors.Is(err, errRejected) {
			t.Fatalf("slide allowed at %s", level)
		}
	}
	for _, kind := range []string{"entry", "hold"} {
		if validRenderSelection(kind, "hell", "slide") {
			t.Fatalf("slide allowed for %s", kind)
		}
	}
	var answer string
	e.generateQuestion = func(kind, level, mode string) (generated, error) {
		g, err := generateVisualQuestion(kind, level, mode)
		answer = g.answer
		return g, err
	}
	q, err := issue("slide")
	if err != nil || !validTextAnswer(answer) || q.RenderMode != "slide" || q.RendererVersion != "r039.1" ||
		q.Presentation != "interactive" || !q.CaseSensitive || q.Assurance != "experimental-visual" ||
		q.Mime != "image/png" || !strings.Contains(q.Instruction, "滑动") {
		t.Fatal("invalid interactive challenge", err)
	}
	public, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{answer, `"answer"`, `"seed"`, `"glyphs"`, `"verifier"`, `"mask"`} {
		if bytes.Contains(public, []byte(value)) {
			t.Fatal("private data in slide challenge")
		}
	}
	p := proof(q.Pow)
	r, err := e.redeem(ctx, q.Token, origin, p, answer)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.redeem(ctx, q.Token, origin, p, answer); err == nil {
		t.Fatal("challenge was reusable")
	}
	if v, err := e.verify(ctx, "test-secret", r.Token); err != nil || !v.Success {
		t.Fatal("business verification failed", err)
	}
}

func TestR039SlidePlates(t *testing.T) {
	for i, answer := range []string{"Oo0Il1", "gJ7ypq", "MWwm8B", "1i1IjJ"} {
		seed := uint64(i + 1)
		atlas, report, err := slideAtlas(context.Background(), answer, "hell", seed)
		if err != nil || report.Attempts < 1 || report.Attempts > 4 {
			t.Fatalf("case %d: %v %+v", i, err, report)
		}
		g, err := encodeFogLetters(atlas, answer)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.StdEncoding.DecodeString(g.image)
		if err != nil || len(raw) > 65536 {
			t.Fatal("slide PNG budget")
		}
		im, err := png.Decode(bytes.NewReader(raw))
		if err != nil || im.Bounds() != image.Rect(0, 0, 528, 96) {
			t.Fatal("expected two 264x96 plates", err)
		}
		scene, err := planAdaptive(answer, "adaptive-negative", "hell", seed+uint64(report.Attempts-1)*0x9e3779b97f4a7c15)
		if err != nil {
			t.Fatal(err)
		}
		scene.mode = "slide"
		want := renderAdaptiveFrame(scene, 0)
		if reason := validateAdaptive(want); reason != "" {
			t.Fatal(reason)
		}
		var counts [2][16]int
		for y := range frameHeight {
			for x := range frameWidth {
				var intensity uint8
				for layer := range 2 {
					r, g, b, a := im.At(x+layer*frameWidth, y).RGBA()
					if r != g || g != b || a != 65535 || (r>>8)%17 != 0 {
						t.Fatal("unexpected plate color")
					}
					counts[layer][(r>>8)/17]++
					intensity ^= uint8(r >> 8)
				}
				if intensity != 17*want.image.ColorIndexAt(x, y) {
					t.Fatalf("window lost a pixel at %d,%d", x, y)
				}
			}
		}
		for _, layer := range counts {
			for _, count := range layer {
				if count < 1000 || count > 2200 {
					t.Fatal("expected two grain plates, not a clear backing image")
				}
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if im, _, err := slideAtlas(ctx, "Ab1Cd2", "hell", 1); im != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled generation returned an asset")
	}
	if im, _, err := slideAtlas(context.Background(), "Ab1Cd2", "easy", 1); im != nil || !errors.Is(err, errRejected) {
		t.Fatal("slide renderer must reject non-hell levels")
	}
}
