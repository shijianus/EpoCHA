package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLetterAtlas(t *testing.T) {
	var previous string
	for _, level := range []string{"easy", "standard", "enhanced"} {
		g, err := generate("letters", level)
		if err != nil {
			t.Fatal(err)
		}
		if g.mime != "image/png" || g.rows != 0 || len(g.answer) != 6 || g.image == previous {
			t.Fatal("invalid or repeated letter asset")
		}
		previous = g.image
		for _, c := range g.answer {
			if c < 'A' || c > 'Z' {
				t.Fatal("invalid alphabet")
			}
		}
		data, err := base64.StdEncoding.DecodeString(g.image)
		if err != nil || len(data) > 65536 {
			t.Fatal("asset budget")
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if b := img.Bounds(); b.Dx() != 264*4 || b.Dy() != 96*3 {
			t.Fatal("atlas geometry", b)
		}
		// Track movement in each letter cell and in the surrounding paper.
		for cell := -1; cell < 6; cell++ {
			x0, y0, w, h := 0, 4, 264, 10
			if cell >= 0 {
				x0, y0, w, h = 12+40*cell, 23, 40, 50
			}
			changed := 0
			for y := y0; y < y0+h; y++ {
				for x := x0; x < x0+w; x++ {
					if img.At(x, y) != img.At(x+264*2, y+96) {
						changed++
					}
				}
			}
			if changed < 20 {
				t.Fatalf("cell %d is static", cell)
			}
		}
	}
}

func TestLetterOverprintCrossesPaperAndInk(t *testing.T) {
	masks, err := letterMasks()
	if err != nil {
		t.Fatal(err)
	}
	var glyphs [letterCount]movingGlyph
	for i, letter := range "AIOQSW" {
		glyphs[i] = movingGlyph{mask: masks[letter-'A'], height: 46, width: 29, phase: float64(i)}
	}
	first := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), letterPalette)
	later := image.NewPaletted(first.Bounds(), letterPalette)
	renderLetterFrame(first, 0, 0, &glyphs, 0, 0.4, 1, 1)
	renderLetterFrame(later, 0, 0, &glyphs, math.Pi, 0.4, 1, 1)

	for _, img := range []*image.Paletted{first, later} {
		paper, ink, shifted := 0, 0, 0
		for y := 0; y < frameHeight; y++ {
			for x := 0; x < frameWidth; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r <= g+25*257 || r <= b+18*257 {
					continue
				}
				if r >= 180*257 {
					paper++
				} else if g < 125*257 {
					ink++
					if first.ColorIndexAt(x, y) != later.ColorIndexAt(x, y) {
						shifted++
					}
				}
			}
		}
		if paper < 200 || ink < 90 || shifted < 75 {
			t.Fatalf("moving overprint coverage: paper=%d ink=%d shifted=%d", paper, ink, shifted)
		}
	}
}

func TestAll26LetterSilhouettesSurviveAndMove(t *testing.T) {
	masks, err := letterMasks()
	if err != nil {
		t.Fatal(err)
	}
	for i, mask := range masks {
		var glyphs [letterCount]movingGlyph
		for n := range glyphs {
			glyphs[n] = movingGlyph{mask: mask, height: 48, width: 30, tilt: 0.10, phase: float64(n)}
		}
		im := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), letterPalette)
		var first []bool
		for f := 0; f < frameColumns*frameRows; f++ {
			renderLetterFrame(im, 0, 0, &glyphs, float64(f)*2*math.Pi/12, 0.4, 1, 1.2)
			shape := make([]bool, frameWidth*frameHeight)
			var ink [letterCount]int
			changed := 0
			for y := 0; y < frameHeight; y++ {
				for x := 0; x < frameWidth; x++ {
					v := im.ColorIndexAt(x, y)
					pos := y*frameWidth + x
					shape[pos] = v >= letterInk && v <= letterOverprint
					if shape[pos] {
						column := (x - 12) % 40
						if x < 12 || x >= frameWidth-12 || column < 2 || column >= 38 || y < 14 || y >= 82 {
							t.Fatalf("%c touches a render boundary", 'A'+i)
						}
						ink[(x-12)/40]++
					}
					if first != nil && shape[pos] != first[pos] {
						changed++
					}
				}
			}
			for cell, count := range ink {
				if count < 180 {
					t.Fatalf("%c lost its strokes in frame %d cell %d: %d pixels", 'A'+i, f, cell, count)
				}
			}
			if f == 0 {
				first = shape
			} else if f == 6 && changed < letterCount*40 {
				t.Fatalf("%c silhouette stayed still", 'A'+i)
			}
		}
	}
}

func TestLettersUseBoundVerifierAndOneAttempt(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	const origin = "https://test.example"
	for _, tc := range []struct {
		input    string
		accepted bool
	}{
		{"aAzZiI", true}, {"AAZZIO", false}, {"AAZZI1", false}, {"ＡAZZII", false}, {"AAZ ZII", false},
	} {
		q, err := e.issue(ctx, "test", origin, "easy", "letters", "visual")
		if err != nil {
			t.Fatal(err)
		}
		if q.Choices != 0 || q.Rows != 0 || len(q.Text) != 0 || len(q.Hints) != 0 || q.Assurance != "experimental-visual" {
			t.Fatal("letter contract")
		}
		c, err := e.parse(q.Token, "challenge")
		if err != nil {
			t.Fatal(err)
		}
		// Use a known private digest in this isolated DB to exercise the real redeem path.
		if _, err = e.db.Exec("UPDATE challenges SET kind='letters',verifier=? WHERE id=?", e.digest("answer", c.ID+":AAZZII"), c.ID); err != nil {
			t.Fatal(err)
		}
		p := proof(q.Pow)
		r, err := e.redeem(ctx, q.Token, origin, p, tc.input)
		if (err == nil) != tc.accepted {
			t.Fatal("wrong grading result")
		}
		if _, err = e.redeem(ctx, q.Token, origin, p, "AAZZII"); err == nil {
			t.Fatal("second guess accepted")
		}
		if tc.accepted {
			v, err := e.verify(ctx, "test-secret", r.Token)
			if err != nil || !v.Success || v.Assurance != "experimental-visual" {
				t.Fatal("site verification")
			}
			if replay, err := e.verify(ctx, "test-secret", r.Token); err == nil && replay.Success {
				t.Fatal("response proof reused")
			}
		}
	}
}

func TestLettersRoutes(t *testing.T) {
	h := newHandler()
	for _, path := range []string{"/play/text-recognition", "/play?type=text-recognition", "/text-recognition-frame", "/cold-scan.js", "/letters-frame.js", "/letters.css"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatal(path, w.Code)
		}
		if strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors https:") != (path == "/text-recognition-frame") {
			t.Fatal(path, "embedding policy")
		}
	}
}

func TestLettersPublishedCatalogAndArchiveBoundary(t *testing.T) {
	h := newAPIHandler(testEngine(t), "https://test.example", "test", "test-secret")
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	var listing struct {
		Published []catalogItem `json:"published_types"`
		Archive   []catalogItem `json:"types"`
	}
	if err := json.Unmarshal(get("/api/catalog").Body.Bytes(), &listing); err != nil {
		t.Fatal(err)
	}
	if len(listing.Published) != 3 || listing.Published[2].ID != "text-recognition" || len(listing.Archive) != len(catalog()) {
		t.Fatal("wrong catalog")
	}
	if get("/api/material?type=letters&level=easy").Code != 400 {
		t.Fatal("unbound letter atlas served by archive")
	}
}
