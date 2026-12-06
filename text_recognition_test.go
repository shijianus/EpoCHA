package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"math/rand/v2"
	"net/http/httptest"
	"strings"
	"testing"
)

const completeTextAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func TestTextRecognitionSingleCatalogAndAliases(t *testing.T) {
	items := publishedTypes()
	if len(items) != 3 || items[2].ID != "text-recognition" || items[2].Name != "文本识别" {
		t.Fatalf("text recognition is not one neutral catalog item: %v", items)
	}
	h := newHandler()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	page := w.Body.String()
	if strings.Count(page, "<article") != 3 || strings.Contains(page, "流动字母") || strings.Contains(page, "雾纹字母") || !strings.Contains(page, `href="/play/text-recognition"`) {
		t.Fatal("library still presents separate text questions")
	}
	for _, path := range []string{"/play/letters", "/play/letters-veil", "/play?type=letters", "/play?type=letters-veil"} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 308 || !strings.HasPrefix(w.Header().Get("Location"), "/play/text-recognition") {
			t.Fatalf("%s is not a single-entry alias: %d", path, w.Code)
		}
	}
	e := testEngine(t)
	for _, kind := range []string{"letters", "letters-veil", "text-recognition"} {
		q, err := e.issue(context.Background(), "test", "https://test.example", "classic", kind, "visual")
		if err != nil || q.Type != "text-recognition" || !q.CaseSensitive || q.Choices != 0 {
			t.Fatalf("alias %s did not issue the canonical question: %v", kind, err)
		}
	}
}

func TestTextRecognitionFullGlyphCoverage(t *testing.T) {
	if fogAlphabet != completeTextAlphabet {
		t.Fatalf("missing full uppercase, lowercase or digit coverage: %q", fogAlphabet)
	}
	pool, err := fogMaskPool()
	if err != nil {
		t.Fatal(err)
	}
	first := map[byte][32]byte{}
	for i, char := range []byte(completeTextAlphabet) {
		if len(pool[i]) < 3 {
			t.Fatalf("%c lacks font variations", char)
		}
		seen := map[[32]byte]bool{}
		for _, mask := range pool[i] {
			h := sha256.New()
			fmt.Fprint(h, mask.sharp.Bounds())
			h.Write(mask.sharp.Pix)
			var sum [32]byte
			copy(sum[:], h.Sum(nil))
			seen[sum] = true
			ink := 0
			for y := 0; y < mask.sharp.Rect.Dy(); y++ {
				for x := 0; x < mask.sharp.Rect.Dx(); x++ {
					if mask.sharp.AlphaAt(x, y).A > 0 {
						ink++
						if x < 2 || y < 2 || x >= mask.sharp.Rect.Dx()-2 || y >= mask.sharp.Rect.Dy()-2 {
							t.Fatalf("%c clipped font mask", char)
						}
					}
				}
			}
			if ink < 35 {
				t.Fatalf("%c empty or incomplete mask", char)
			}
		}
		if len(seen) < 2 {
			t.Fatalf("%c has no distinct material variation", char)
		}
		first[char] = sha256.Sum256(pool[i][0].sharp.Pix)
	}
	for _, pair := range []string{"O0", "I1", "Il", "l1", "o0"} {
		if first[pair[0]] == first[pair[1]] {
			t.Fatalf("%s shares an identical source mask", pair)
		}
	}
}

func TestTextRecognitionEveryCharacterRendersAtEveryLevel(t *testing.T) {
	for _, level := range []string{"classic", "easy", "standard", "enhanced", "hell"} {
		t.Run(level, func(t *testing.T) {
			covered := map[rune]bool{}
			for offset := 0; offset < len(completeTextAlphabet); offset += 3 {
				part := completeTextAlphabet[offset:min(offset+3, len(completeTextAlphabet))]
				answer := "Aa0" + (part + "Z9a")[:3]
				rng := rand.New(rand.NewPCG(uint64(offset+7), 42))
				atlas := textRecognitionAtlas(answer, level, rng.IntN)
				if atlas == nil || atlas.Bounds().Dx() != frameWidth*frameColumns || atlas.Bounds().Dy() != frameHeight*frameRows {
					t.Fatalf("cannot render batch %d", offset)
				}
				for _, char := range part {
					covered[char] = true
				}
			}
			if len(covered) != 62 {
				t.Fatal("incomplete character rendering coverage")
			}
		})
	}
}

func TestTextRecognitionRandomGeneration(t *testing.T) {
	images, answers := map[[32]byte]bool{}, map[string]bool{}
	covered := map[rune]bool{}
	for _, level := range []string{"classic", "easy", "standard", "enhanced", "hell"} {
		for range 40 {
			g, err := generate("text-recognition", level)
			if err != nil {
				t.Fatalf("%s: %v", level, err)
			}
			if !validTextAnswer(g.answer) {
				t.Fatal("not a mixed six-character answer")
			}
			raw, err := base64.StdEncoding.DecodeString(g.image)
			if err != nil || len(raw) > 65536 {
				t.Fatal("invalid PNG budget")
			}
			if _, err := png.Decode(bytes.NewReader(raw)); err != nil {
				t.Fatal(err)
			}
			h := sha256.Sum256(raw)
			if images[h] {
				t.Fatal("random image repeated within the measured batch")
			}
			images[h], answers[g.answer] = true, true
			for _, char := range g.answer {
				covered[char] = true
			}
		}
	}
	if len(answers) < 198 || len(covered) != 62 {
		t.Fatalf("insufficient batch diversity: %d answers, %d characters", len(answers), len(covered))
	}
	for _, level := range []string{"classic", "easy", "standard", "enhanced", "hell"} {
		rng1, rng2 := rand.New(rand.NewPCG(1, 2)), rand.New(rand.NewPCG(3, 4))
		a, b := textRecognitionAtlas("Az0lI1", level, rng1.IntN), textRecognitionAtlas("Az0lI1", level, rng2.IntN)
		if a == nil || b == nil || bytes.Equal(a.Pix, b.Pix) {
			t.Fatalf("%s fixed image for same answer", level)
		}
	}
}

func TestTextRecognitionVersionAndAtomicConsumption(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	const origin = "https://test.example"
	for _, tc := range []struct {
		input string
		good  bool
	}{{"Az0lI1", true}, {"az0lI1", false}, {"AzOlI1", false}, {"Az０lI1", false}, {"Az0 I1", false}} {
		q, err := e.issue(ctx, "test", origin, "classic", "text-recognition", "visual")
		if err != nil {
			t.Fatal(err)
		}
		c, err := e.parse(q.Token, "challenge")
		if err != nil {
			t.Fatal(err)
		}
		fixture := append([]byte{2}, e.digest("answer/text-recognition-v1", c.ID+":Az0lI1")...)
		if _, err = e.db.Exec("UPDATE challenges SET verifier=? WHERE id=?", fixture, c.ID); err != nil {
			t.Fatal(err)
		}
		work := proof(q.Pow)
		r, err := e.redeem(ctx, q.Token, origin, work, tc.input)
		if (err == nil) != tc.good {
			t.Fatal("case or full-character grading mismatch")
		}
		if _, err = e.redeem(ctx, q.Token, origin, work, "Az0lI1"); err == nil {
			t.Fatal("second guess accepted")
		}
		if tc.good {
			v, err := e.verify(ctx, "test-secret", r.Token)
			if err != nil || !v.Success {
				t.Fatal("business verification")
			}
			if _, err = e.verify(ctx, "test-secret", r.Token); err == nil {
				t.Fatal("response replay accepted")
			}
		}
		for _, invalid := range [][]byte{fixture[1:], append([]byte{1}, fixture[1:]...), append([]byte{2}, e.digest("answer", c.ID+":Az0lI1")...)} {
			if e.matchesAnswer("text-recognition", c.ID, invalid, "Az0lI1") {
				t.Fatal("old version or purpose accepted for canonical text")
			}
		}
		var public map[string]json.RawMessage
		raw, _ := json.Marshal(q)
		if err := json.Unmarshal(raw, &public); err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{"answer", "verifier", "seed", "glyphs"} {
			if _, ok := public[private]; ok {
				t.Fatal("private grading data disclosed")
			}
		}
	}
}

func TestTextRecognitionAliasPoliciesAndReplacement(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	const origin = "https://test.example"
	config := siteConfig{ID: "test", Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret")), Origins: []string{origin}, Types: []string{"letters", "letters-veil"}, Levels: []string{"classic"}}
	if err := e.syncSites([]siteConfig{config}); err != nil {
		t.Fatal(err)
	}
	var types string
	if err := e.db.QueryRow("SELECT types FROM policies WHERE site='test'").Scan(&types); err != nil {
		t.Fatal(err)
	}
	if types != `["text-recognition"]` {
		t.Fatal("aliases not normalized and deduplicated in site policy")
	}
	q, err := e.issue(ctx, "test", origin, "classic", "letters", "visual")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.issue(ctx, "test", origin, "hell", "letters-veil", "visual"); err == nil {
		t.Fatal("alias bypassed level policy")
	}
	newQ, err := e.issueReplacing(ctx, "test", origin, "classic", "text-recognition", "visual", q.Token)
	if err != nil || newQ.Token == q.Token {
		t.Fatal("same type replacement failed")
	}
	c, err := e.parse(q.Token, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	var state int
	if err = e.db.QueryRow("SELECT state FROM challenges WHERE id=?", c.ID).Scan(&state); err != nil || state != 1 {
		t.Fatal("old challenge did not reach its terminal state")
	}
	if _, err = e.redeem(ctx, q.Token, origin, proof(q.Pow), "Az0lI1"); err == nil {
		t.Fatal("replaced challenge accepted")
	}
	config.Types = []string{"entry"}
	if err = e.syncSites([]siteConfig{config}); err != nil {
		t.Fatal(err)
	}
	for _, alias := range []string{"letters", "letters-veil", "text-recognition"} {
		if _, err = e.issue(ctx, "test", origin, "classic", alias, "visual"); err == nil {
			t.Fatal("alias bypassed type policy")
		}
	}
}

func TestTextRecognitionLegacyVerifierCompatibility(t *testing.T) {
	e := testEngine(t)
	for _, kind := range []string{"letters", "letters-veil"} {
		legacy := e.digest("answer", "legacy-id:ABCXYZ")
		if !e.matchesAnswer(kind, "legacy-id", legacy, "aBcXyZ") || e.matchesAnswer(kind, "legacy-id", legacy, "ABCXY1") {
			t.Fatal("unversioned legacy grading changed")
		}
	}
	legacyFog := append([]byte{1}, e.digest("answer/letters-veil-v2", "legacy-id:Ab7Rty")...)
	if !e.matchesAnswer("letters-veil", "legacy-id", legacyFog, "Ab7Rty") || e.matchesAnswer("letters-veil", "legacy-id", legacyFog, "ab7Rty") {
		t.Fatal("version one fog grading changed")
	}
	if e.matchesAnswer("text-recognition", "legacy-id", legacyFog, "Ab7Rty") {
		t.Fatal("legacy fog verifier accepted by canonical type")
	}
}
