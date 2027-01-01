package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVeilGlyphsHaveDistinctUnclippedBrushForms(t *testing.T) {
	forms := veilBrushGlyphs()
	font, err := letterMasks()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for letter, variants := range forms {
		for style, mask := range variants {
			if mask == nil || mask.Bounds() == font[letter].Bounds() && bytes.Equal(mask.Pix, font[letter].Pix) {
				t.Fatalf("%c style %d uses an empty or unmodified font mask", 'A'+letter, style)
			}
			if seen[string(mask.Pix)] {
				t.Fatalf("%c style %d repeats another glyph", 'A'+letter, style)
			}
			seen[string(mask.Pix)] = true
			ink := 0
			for y := 0; y < mask.Bounds().Dy(); y++ {
				for x := 0; x < mask.Bounds().Dx(); x++ {
					if mask.AlphaAt(x, y).A == 0 {
						continue
					}
					ink++
					if !image.Pt(x, y).In(mask.Bounds().Inset(1)) {
						t.Fatalf("%c style %d clipped at %d,%d", 'A'+letter, style, x, y)
					}
				}
			}
			if ink < 170 {
				t.Fatalf("%c style %d lost its brush strokes (%d pixels)", 'A'+letter, style, ink)
			}
		}
	}
}

func TestVeiledLettersAsset(t *testing.T) {
	for _, level := range []string{"easy", "standard", "enhanced"} {
		for sample := 0; sample < 6; sample++ {
			q, err := generate("letters-veil", level)
			if err != nil {
				t.Fatal(err)
			}
			if q.mime != "image/png" || len(q.answer) != letterCount || q.rows != 0 || len(q.text) != 0 || len(q.hints) != 0 {
				t.Fatal("invalid visual question")
			}
			var upper, lower, digit bool
			for _, c := range q.answer {
				switch {
				case c >= 'A' && c <= 'Z':
					upper = true
				case c >= 'a' && c <= 'z':
					lower = true
				case c >= '0' && c <= '9':
					digit = true
				default:
					t.Fatal("unexpected character")
				}
			}
			if !upper || !lower || !digit {
				t.Fatal("fog challenge lacks mixed-case letters or a digit")
			}
			raw, err := base64.StdEncoding.DecodeString(q.image)
			if err != nil || len(raw) > 65536 {
				t.Fatal("asset budget")
			}
			im, err := png.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			if im.Bounds().Dx() != frameWidth*frameColumns || im.Bounds().Dy() != frameHeight*frameRows {
				t.Fatal("atlas geometry")
			}
			low, high, moving := 255, 0, 0
			for y := 0; y < im.Bounds().Dy(); y++ {
				for x := 0; x < im.Bounds().Dx(); x++ {
					r, g, b, _ := im.At(x, y).RGBA()
					if b < g || g < r || b-r > 19*257 {
						t.Fatal("unexpected hue separation")
					}
					y8 := int((r*299 + g*587 + b*114) / 257000)
					low, high = min(low, y8), max(high, y8)
					if x < frameWidth && y < frameHeight && im.At(x, y) != im.At(x+2*frameWidth, y+frameHeight) {
						moving++
					}
				}
			}
			if spread := high - low; spread < 65 || spread > 115 || moving < 2500 {
				t.Fatalf("luminance spread=%d, changed pixels=%d", spread, moving)
			}
		}
	}
}

func TestVeiledLettersUsesOneAttempt(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	const origin = "https://test.example"
	for _, tc := range []struct {
		input   string
		legacy  bool
		accepts bool
	}{
		{"Ab7Rty", false, true},
		{"ab7Rty", false, false},
		{"AB7Rty", false, false},
		{"Ab8Rty", false, false},
		{"Ab７Rty", false, false},
		{"aBcXyZ", true, true},
		{"aBcXy1", true, false},
	} {
		q, err := e.issue(ctx, "test", origin, "easy", "letters-veil", "visual")
		if err != nil {
			t.Fatal(err)
		}
		if q.Type != "text-recognition" || q.Choices != 0 || q.Rows != 0 || len(q.Text) != 0 || len(q.Hints) != 0 || q.Assurance != "experimental-visual" {
			t.Fatal("unexpected public challenge contract")
		}
		raw, err := json.Marshal(q)
		if err != nil {
			t.Fatal(err)
		}
		var public map[string]json.RawMessage
		if err := json.Unmarshal(raw, &public); err != nil {
			t.Fatal(err)
		}
		if string(public["case_sensitive"]) == "true" {
			t.Fatal("mixed-case input contract missing from the public challenge")
		}
		for _, private := range []string{"answer", "verifier", "seed", "glyphs"} {
			if _, ok := public[private]; ok {
				t.Fatalf("challenge disclosed %s", private)
			}
		}
		c, err := e.parse(q.Token, "challenge")
		if err != nil {
			t.Fatal(err)
		}
		var issuedVerifier []byte
		if err := e.db.QueryRow("SELECT verifier FROM challenges WHERE id=?", c.ID).Scan(&issuedVerifier); err != nil {
			t.Fatal(err)
		}
		if len(issuedVerifier) != 33 || issuedVerifier[0] != cleanTextVerifierVersion {
			t.Fatal("fog verifier is missing its version")
		}
		fixture := append([]byte{2}, e.digest("answer/text-recognition-v1", c.ID+":Ab7Rty")...)
		if tc.legacy {
			fixture = e.digest("answer", c.ID+":ABCXYZ")
			if _, err := e.db.Exec("UPDATE challenges SET kind='letters-veil' WHERE id=?", c.ID); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := e.db.Exec("UPDATE challenges SET verifier=? WHERE id=?", fixture, c.ID); err != nil {
			t.Fatal(err)
		}
		work := proof(q.Pow)
		r, err := e.redeem(ctx, q.Token, origin, work, tc.input)
		if tc.accepts {
			if err != nil {
				t.Fatal(err)
			}
			v, err := e.verify(ctx, "test-secret", r.Token)
			if err != nil || !v.Success {
				t.Fatal("business confirmation failed")
			}
			if _, err := e.verify(ctx, "test-secret", r.Token); err == nil {
				t.Fatal("verification accepted a reused response")
			}
		} else if err == nil {
			t.Fatal("incorrect answer accepted")
		}
		replay := "Ab7Rty"
		if tc.legacy {
			replay = "ABCXYZ"
		}
		if _, err := e.redeem(ctx, q.Token, origin, work, replay); err == nil {
			t.Fatal("redeem accepted a reused challenge")
		}
	}
}

func TestVeiledLettersRouteAndArchiveBoundary(t *testing.T) {
	static := newHandler()
	api := newAPIHandler(testEngine(t), "https://test.example", "test", "test-secret")
	for _, path := range []string{"/play/text-recognition", "/play?type=text-recognition", "/text-recognition-frame"} {
		w := httptest.NewRecorder()
		static.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d", path, w.Code)
		}
		embeddable := strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors https:")
		if embeddable != (path == "/text-recognition-frame") {
			t.Fatalf("%s: incorrect framing policy", path)
		}
		if !embeddable && !strings.Contains(w.Body.String(), `data-question="text-recognition"`) {
			t.Fatalf("%s: incorrect entry", path)
		}
	}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest("GET", "/api/material?type=letters-veil&level=easy", nil))
	if w.Code != 400 {
		t.Fatal("archive served an unbound challenge")
	}
}
