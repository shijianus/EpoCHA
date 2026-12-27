package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestR038CatalogAndRoutes(t *testing.T) {
	items := publishedTypes()
	if len(items) != 4 || items[0].ID != "entry" || items[1].ID != "hold" || items[2] != textRecognitionType || items[3].ID != "depth-letters" || items[3].Name != "三维扰字" || items[3].Assurance != "experimental-visual" {
		t.Fatal("depth letters must be a separate fourth question")
	}
	if canonicalQuestionType("depth-letters") != "depth-letters" || slices.Contains(allVisualModes(), "depth-letters") {
		t.Fatal("3D was added as a 2D alias or mode")
	}
	h := newHandler()
	for path, want := range map[string]string{
		"/":                        `href="/play/depth-letters"`,
		"/play/depth-letters":      `data-question="depth-letters"`,
		"/play?type=depth-letters": `data-question="depth-letters"`,
		"/depth-letters-frame":     `maxlength="4"`,
		"/depth-letters.js":        "drawImage",
		"/hold.js":                 "mountDepthLetters",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("missing integration: %s", path)
		}
	}
	w := httptest.NewRecorder()
	newAPIHandler(testEngine(t), "https://test.example", "test", "").ServeHTTP(w, httptest.NewRequest("GET", "/api/material?type=depth-letters&level=standard", nil))
	if w.Code != 400 {
		t.Fatal("archive exposed a standalone challenge")
	}
	path := filepath.Join(t.TempDir(), "trial.json")
	if err := initConfig(path, "https://test.example"); err != nil {
		t.Fatal(err)
	}
	cfg, err := readConfig(path)
	if err != nil || !slices.Equal(cfg.Sites[0].Types, []string{"entry", "hold", "text-recognition", "depth-letters"}) {
		t.Fatal("new trial site must explicitly authorize all four questions")
	}
}

func TestR038SingleViewSampling(t *testing.T) {
	if depthAlphabet != "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" || len(depthAlphabet) != 32 {
		t.Fatal("unexpected alphabet")
	}
	// An identical histogram is not enough: two pixels reading one random bit
	// would create spatial correlations even with perfectly balanced colors.
	const pixels = 264 * 96
	for start := 0; start < len(depthAlphabet); start += 4 {
		mask, err := depthMask(depthAlphabet[start : start+4])
		if err != nil || mask.Bounds() != image.Rect(0, 0, 264, 96) {
			t.Fatal("missing glyph mask")
		}
		for view := -8; view <= 8; view++ {
			seen := make([]bool, 6*pixels)
			var face [4]int
			var walls, far int
			for y := range 96 {
				for x := range 264 {
					src := depthSource(mask, x, y, view)
					if src < 0 || src >= len(seen) || seen[src] {
						t.Fatalf("view %d reuses a sample or reads outside the texture", view)
					}
					seen[src] = true
					switch layer := src / pixels; layer {
					case 0:
						far++
						if src != y*264+(x+view+264)%264 {
							t.Fatal("background parallax changed")
						}
					case 5:
						if x < 2 || x >= 262 || y < 2 || y >= 94 || src%pixels != y*264+x-view || mask.AlphaAt(x-view, y).A != 255 {
							t.Fatal("clipped or misplaced front surface")
						}
						face[(x-view)/66]++
					default:
						walls++
					}
					if mask.AlphaAt(x-view, y).A != 0 && src/pixels != 5 {
						t.Fatal("a front voxel was hidden")
					}
				}
			}
			if slices.Min(face[:]) < 300 || far < pixels/2 || (view == 0 && walls != 0) || ((view == -8 || view == 8) && walls == 0) {
				t.Fatalf("missing foreground, extrusion or background at view %d", view)
			}
		}
	}
}

func TestR038EncodedViews(t *testing.T) {
	mask, err := depthMask("AK28")
	if err != nil {
		t.Fatal(err)
	}
	// A known test texture lets the assertion cover final PNG pixels, not
	// just the ray lookup. Neither a second ink pass nor edge blending is OK.
	noise := make([]byte, 6*264*96/8)
	for i := range noise {
		noise[i] = byte(i*73 + i/67)
	}
	frames, err := renderDepthFrames(t.Context(), mask, noise)
	if err != nil || len(frames) != 17 {
		t.Fatal("incomplete set of views")
	}
	total, size := 0, 0
	var palette [2][4]uint32
	for n, encoded := range frames {
		raw, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || len(raw) == 0 || (size != 0 && size != len(raw)) {
			t.Fatal("frame is missing or has variable size")
		}
		size = len(raw)
		total += size
		im, err := png.Decode(bytes.NewReader(raw))
		p, ok := im.(*image.Paletted)
		if err != nil || !ok || p.Bounds() != mask.Bounds() || len(p.Palette) != 2 || !p.Opaque() {
			t.Fatal("not a single opaque two-color view")
		}
		for i, c := range p.Palette {
			r, g, b, a := c.RGBA()
			if n == 0 {
				palette[i] = [4]uint32{r, g, b, a}
			} else if palette[i] != [4]uint32{r, g, b, a} {
				t.Fatal("palette changed across views")
			}
		}
		for y := range 96 {
			for x := range 264 {
				src := depthSource(mask, x, y, n-8)
				if p.ColorIndexAt(x, y) != noise[src/8]>>(src%8)&1 {
					t.Fatal("a pixel contains data other than its assigned texture bit")
				}
			}
		}
	}
	if total > 65536 || palette[0] == palette[1] {
		t.Fatal("invalid media budget or palette")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if frames, err := renderDepthFrames(ctx, mask, noise); err == nil || len(frames) != 0 {
		t.Fatal("cancelled request returned frames")
	}
}

func TestR038IssueReplaceAndRedeem(t *testing.T) {
	e := testEngine(t)
	ctx := t.Context()
	const origin = "https://test.example"
	const kind = "depth-letters"
	site := siteConfig{ID: "test", Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret")), Origins: []string{origin}}
	issue := func(replace string) (challengeDTO, error) {
		return e.issueReplacing(ctx, "test", origin, "standard", kind, "visual", replace)
	}
	if _, err := issue(""); err == nil {
		t.Fatal("unconfigured site opted in")
	}
	for _, types := range [][]string{nil, {"text-recognition"}, {kind, "text-recognition"}} {
		site.Types = types
		if err := e.syncSites([]siteConfig{site}); err != nil {
			t.Fatal(err)
		}
		if len(types) < 2 {
			if _, err := issue(""); err == nil {
				t.Fatal("legacy policy opted in")
			}
		}
	}
	for _, level := range []string{"easy", "classic", "hell", "enhanced"} {
		if _, err := e.issue(ctx, "test", origin, level, kind, "visual"); err == nil {
			t.Fatal("unsupported level accepted")
		}
	}
	for _, mode := range []string{"r027", "adaptive", "texture"} {
		if _, err := e.issueVisualReplacing(ctx, "test", origin, "standard", kind, "visual", "", mode); err == nil {
			t.Fatal("2D mode accepted")
		}
	}
	var answer string
	e.generateQuestion = func(k, l, mode string) (generated, error) {
		g, err := generateVisualQuestion(k, l, mode)
		answer = g.answer
		return g, err
	}
	old, err := issue("")
	if err != nil || len(old.Frames) != 17 || old.Image != "" || old.Mime != "image/png" || old.Presentation != "animated" || old.RendererVersion != "r038.1" || old.Type != kind || old.CaseSensitive || old.Choices != 0 || old.Assurance != "experimental-visual" {
		t.Fatal("bad depth challenge")
	}
	data, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for key := range fields {
		switch key {
		case "renderer_version", "presentation", "challenge", "expires", "type", "mode", "level", "instruction", "frames", "mime", "rows", "choices", "pow", "assurance":
		default:
			t.Fatalf("unexpected public field: %s", key)
		}
	}
	first := answer
	if _, err = e.issueReplacing(ctx, "test", origin, "standard", "text-recognition", "visual", old.Token); err == nil {
		t.Fatal("cross-type replacement accepted")
	}
	q, err := issue(old.Token)
	if err != nil || len(q.Frames) != 17 || q.Frames[0] == old.Frames[0] {
		t.Fatal("refresh failed to issue fresh random views")
	}
	if _, err = e.redeem(ctx, old.Token, origin, proof(old.Pow), first); err == nil {
		t.Fatal("replaced challenge accepted")
	}
	c, err := e.parse(q.Token, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	var verifier []byte
	if err = e.db.QueryRow("SELECT verifier FROM challenges WHERE id=?", c.ID).Scan(&verifier); err != nil || len(verifier) != sha256.Size+1 || verifier[0] != 3 {
		t.Fatal("invalid depth verifier")
	}
	if !e.matchesAnswer(kind, c.ID, verifier, answer) || e.matchesAnswer(kind, c.ID, verifier[1:], answer) || e.matchesAnswer(kind, c.ID, append([]byte{3}, e.digest(textAnswerPurpose, c.ID+":"+answer)...), answer) {
		t.Fatal("verifier isolation failed")
	}
	for _, invalid := range []string{"", "1A0O", "abcd ", "ＡB23", "é23", "aB\n3"} {
		if _, ok := normalizeDepthAnswer(invalid); ok {
			t.Fatal("invalid input normalized")
		}
	}
	r, err := e.redeem(ctx, q.Token, origin, proof(q.Pow), strings.ToLower(answer))
	if err != nil || r.Assurance != "experimental-visual" {
		t.Fatal("correct response rejected")
	}
	if _, err = e.redeem(ctx, q.Token, origin, proof(q.Pow), answer); err == nil {
		t.Fatal("challenge replay accepted")
	}
	if result, err := e.verify(ctx, "test-secret", r.Token); err != nil || !result.Success {
		t.Fatal("business verification failed")
	}
	if _, err = e.verify(ctx, "test-secret", r.Token); err == nil {
		t.Fatal("response replay accepted")
	}
	q, err = issue("")
	if err != nil {
		t.Fatal(err)
	}
	wrong := "ABCD"
	if answer == wrong {
		wrong = "ABCE"
	}
	if _, err = e.redeem(ctx, q.Token, origin, proof(q.Pow), wrong); err == nil {
		t.Fatal("wrong answer accepted")
	}
	if _, err = e.redeem(ctx, q.Token, origin, proof(q.Pow), answer); err == nil {
		t.Fatal("second attempt accepted")
	}
	e.generateQuestion = func(k, l, mode string) (generated, error) {
		g, err := generateVisualQuestion(k, l, mode)
		site.Types = nil
		if syncErr := e.syncSites([]siteConfig{site}); syncErr != nil {
			t.Fatal(syncErr)
		}
		return g, err
	}
	if _, err = issue(""); err == nil {
		t.Fatal("site revoked during generation still issued a challenge")
	}
}
