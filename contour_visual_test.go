package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"math/rand/v2"
	"testing"
)

func TestR036ContourPublic(t *testing.T) {
	e := testEngine(t)
	enableVisualTestSite(t, e, []string{"contour"})
	var answer string
	e.generateQuestion = func(kind, level, mode string) (generated, error) {
		g, err := generateVisualQuestion(kind, level, mode)
		answer = g.answer
		return g, err
	}
	q, err := e.issueVisualReplacing(t.Context(), "test", "https://test.example", "hell", "text-recognition", "visual", "", "contour")
	if err != nil || q.RendererVersion != "r036.3" || q.RenderMode != "contour" || q.Presentation != "static" || !validTextAnswer(answer) {
		t.Fatal("missing live static contour", err)
	}
	public, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{answer, `"answer"`, `"seed"`, `"glyphs"`, `"verifier"`, `"mask"`} {
		if bytes.Contains(public, []byte(s)) {
			t.Fatal("private material in public challenge")
		}
	}
	raw, err := base64.StdEncoding.DecodeString(q.Image)
	if err != nil {
		t.Fatal(err)
	}
	checkContourPNG(t, raw, answer)
}

func checkContourPNG(t *testing.T, raw []byte, answer string) image.Image {
	t.Helper()
	if len(raw) > 65536 || bytes.Contains(raw, []byte(answer)) {
		t.Fatal("image budget or private text")
	}
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil || im.Bounds() != image.Rect(0, 0, 264, 96) {
		t.Fatal("static PNG contract", err)
	}
	// A valid PNG can still carry a text chunk or bytes after IEND.
	for rest := raw[8:]; ; {
		if len(rest) < 12 || uint64(binary.BigEndian.Uint32(rest))+12 > uint64(len(rest)) {
			t.Fatal("truncated PNG chunk")
		}
		size := 12 + int(binary.BigEndian.Uint32(rest))
		kind := string(rest[4:8])
		rest = rest[size:]
		if kind == "IEND" && len(rest) == 0 {
			break
		}
		if kind != "IHDR" && kind != "PLTE" && kind != "IDAT" {
			t.Fatal("non-image data in PNG")
		}
	}
	var darkColumns int
	paper := map[uint32]bool{}
	for x := range frameWidth {
		_, g, _, _ := im.At(x, 1).RGBA()
		paper[g] = true
		for y := 10; y < 86; y++ {
			_, g, _, _ := im.At(x, y).RGBA()
			if g < 120*257 {
				darkColumns++
				break
			}
		}
	}
	if len(paper) < 8 || darkColumns < 235 {
		t.Fatalf("flat paper or isolated columns: %d shades, %d dark columns", len(paper), darkColumns)
	}
	return im
}

func TestR036ContourAllCharactersSurvive(t *testing.T) {
	for i, char := range fogAlphabet {
		answer := []byte("Aa0Aa0")
		answer[i%len(answer)] = byte(char)
		atlas, report, err := contourAtlas(t.Context(), string(answer), "hell", uint64(1000+i))
		if err != nil || atlas.Bounds() != image.Rect(0, 0, frameWidth, frameHeight) || report.Attempts < 1 || report.Attempts > 4 {
			t.Fatalf("character %q at offset %d: %+v, %v", char, i, report, err)
		}
	}
}

func TestR036ContourBoundsAndReplay(t *testing.T) {
	for i := 0; i < len(fogAlphabet); i += 3 {
		answer := "Aa0" + (fogAlphabet[i:min(i+3, len(fogAlphabet))] + "m4Y")[:3]
		seed := uint64(71 + i)
		im, report, err := contourAtlas(t.Context(), answer, "hell", seed)
		if err != nil || report.Attempts < 1 || report.Attempts > 4 || im.Bounds() != image.Rect(0, 0, 264, 96) {
			t.Fatalf("alphabet offset %d: %+v, %v", i, report, err)
		}
	}
	for i, answer := range []string{"O0oI1l", "m0GyaD", "Ww9WMW", "Ii1ljI", "g9Qypj"} {
		a, _, err := contourAtlas(t.Context(), answer, "hell", uint64(i))
		if err != nil {
			t.Fatal(i, err)
		}
		b, _, err := contourAtlas(t.Context(), answer, "hell", uint64(i))
		if err != nil || !bytes.Equal(a.Pix, b.Pix) {
			t.Fatal("unstable replay", i, err)
		}
		c, _, err := contourAtlas(t.Context(), answer, "hell", uint64(i+1))
		if err != nil || bytes.Equal(a.Pix, c.Pix) {
			t.Fatal("repeated seed variant", i, err)
		}
	}
}

func TestR036ContourProjectedOverlap(t *testing.T) {
	for group, answer := range []string{"m0GyaD", "Ii1ljI", "Ww9WMW", "O0oI1l", "Qgj7pq"} {
		for seed := range uint64(20) {
			_, report, err := contourAtlas(t.Context(), answer, "hell", seed)
			if err != nil {
				t.Fatalf("group %d seed %d: %v (%+v)", group, seed, err, report)
			}
			// Measure the individual outlines, not the dark columns of the
			// composite: a full-width curve alone would pass the latter.
			_, frame, err := renderContour(answer, seed+uint64(report.Attempts-1)*0x9e3779b97f4a7c15)
			if err != nil || validateContour(frame) != "" {
				t.Fatal("cannot reproduce accepted layout", err)
			}
			var prev image.Rectangle
			for i, edge := range frame.Glyphs {
				var span image.Rectangle
				for p, a := range edge {
					if a >= 128 {
						x := p % frameWidth
						span = span.Union(image.Rect(x, 0, x+1, 1))
					}
				}
				if i > 0 {
					n := min(prev.Dx(), span.Dx())
					overlap := prev.Intersect(span).Dx()
					if n == 0 || overlap*10 < n || overlap*4 > n {
						t.Fatalf("group %d seed %d pair %d: strong overlap %d/%d outside 10–25%%", group, seed, i, overlap, n)
					}
				}
				prev = span
			}
		}
	}
}

func TestR036ContourCurveSpread(t *testing.T) {
	rng := rand.New(rand.NewPCG(36, 1))
	rows := map[int]bool{}
	for range 32 {
		curves := contourCurves(rng)
		for _, x := range []int{6, frameWidth - 7} {
			runs, width := 0, 0
			for y := range frameHeight {
				if curves.AlphaAt(x, y).A < 128 {
					width = 0
					continue
				}
				if width == 0 {
					runs++
				}
				width++
				if width > 4 {
					t.Fatal("curve wider than an outline at the margin")
				}
			}
			if runs != 3 {
				t.Fatalf("got %d distinct curves at column %d, want 3", runs, x)
			}
		}
		for y := range frameHeight {
			if curves.AlphaAt(frameWidth/2, y).A >= 128 {
				rows[y] = true
			}
		}
	}
	if len(rows) < 20 {
		t.Fatalf("curve crossings confined to %d middle-column rows", len(rows))
	}
}

func TestR036ContourQualityAndRejection(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if im, report, err := contourAtlas(ctx, "Gm2jD6", "hell", 1); im != nil || report.Attempts != 0 || !errors.Is(err, context.Canceled) {
		t.Fatal("canceled render produced an image")
	}
	for _, tc := range [][2]string{{"Gm2jD6", "easy"}, {"abcdef", "hell"}, {"Gm2jD!", "hell"}} {
		if im, _, err := contourAtlas(t.Context(), tc[0], tc[1], 1); im != nil || err == nil {
			t.Fatal("invalid renderer input accepted")
		}
	}
	var good int
	for seed := range uint64(16) {
		im, f, err := renderContour("Gm2jD6", seed)
		if err != nil {
			t.Fatal(err)
		}
		if validateContour(f) != "" {
			continue
		}
		good++
		if f.RemovedRatio <= 0 || f.RemovedRatio > .08 || f.FeatureRatio < .18 {
			t.Fatal("missing edge breaks or hollow core")
		}
		for p, index := range im.Pix {
			if im.Palette[index] != f.Image.RGBAAt(p%264, p/264) {
				t.Fatal("guard did not inspect the final pixel")
			}
		}
		bad := f
		bad.Glyphs[1] = f.Glyphs[0]
		if validateContour(bad) == "" {
			t.Fatal("fused glyphs accepted")
		}
		bad = f
		bad.Image = bad.Background
		if validateContour(bad) == "" {
			t.Fatal("background alone counted as glyphs")
		}
		bad = f
		bad.FeatureRatio = 0
		if validateContour(bad) == "" {
			t.Fatal("solid fallback accepted")
		}
	}
	if good < 12 {
		t.Fatalf("only %d/16 layouts met the pixel guards", good)
	}
}
