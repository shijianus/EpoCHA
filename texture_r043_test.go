package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestR043EnhancedCatalogAndScope(t *testing.T) {
	e := testEngine(t)
	if err := e.configureVisualModes(allVisualModes()); err != nil {
		t.Fatal(err)
	}
	r032Site(t, e, allVisualModes())
	w := httptest.NewRecorder()
	newAPIHandler(e, "https://test.example", "test", "test-secret").ServeHTTP(w, httptest.NewRequest("GET", "/api/catalog", nil))
	var catalog struct {
		Profiles []textProfile `json:"text_profiles"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &catalog) != nil {
		t.Fatal("catalog failed")
	}
	for _, p := range catalog.Profiles {
		if p.ID == "enhanced" {
			if len(p.RenderModes) != 2 || p.RenderModes[0].ID != "r027" || p.RenderModes[1].ID != "texture-r041" || p.DefaultRenderMode != "r027" {
				t.Fatalf("high difficulty needs original and frozen copy: %+v", p)
			}
		} else {
			for _, m := range p.RenderModes {
				if m.ID == "texture-r041" {
					t.Fatal("copy escaped enhanced")
				}
			}
		}
	}
	for _, level := range candidateLevels {
		if got := validRenderSelection("text-recognition", level, "texture-r041"); got != (level == "enhanced") {
			t.Fatalf("selection %s = %v", level, got)
		}
	}
	if !slices.Contains(allVisualModes(), "texture-r041") {
		t.Fatal("copy missing from explicit authorization")
	}
	if visualVersion("texture-r041") != "r041.1" || visualPresentation("texture-r041") != "animated" {
		t.Fatal("frozen identity changed")
	}
}

func TestR043BaselinePixelReceipt(t *testing.T) {
	for _, fixture := range []struct {
		answer string
		seed   uint64
		hash   string
	}{{"AC7DFQ", 41, "327fc855cdc0ccf5039f7d619a769406799e83064b4b9e76ac017d93c005ea71"}, {"34679A", 42, "58eb3da50cac146740ecf9dfd9f431e5ae1786055133105760ca93e164bb99f9"}, {"MNPQRT", 43, "e4fe8b8c484b4015e428c116dcdfbaaba3163beea7aba0c721d1087bcd6936b5"}} {
		atlas, _, err := renderFrozenTexture(fixture.answer, fixture.seed)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(atlas.Pix)) != fixture.hash {
			t.Fatal("copy changed frozen baseline pixels")
		}
	}
}

func TestR043CopyConsumptionAndAuthorization(t *testing.T) {
	e := testEngine(t)
	if err := e.configureVisualModes([]string{frozenTextureMode}); err != nil {
		t.Fatal(err)
	}
	r032Site(t, e, []string{frozenTextureMode})
	var answer string
	e.generateQuestion = func(kind, level, mode string) (generated, error) {
		g, err := generateVisualQuestion(kind, level, mode)
		answer = g.answer
		return g, err
	}
	q, err := e.issueVisualReplacing(t.Context(), "test", "https://test.example", "enhanced", textRecognitionType.ID, "visual", "", frozenTextureMode)
	if err != nil || q.CaseSensitive || q.RendererVersion != "r041.1" || q.Expires-time.Now().Unix() < 295 {
		t.Fatal("copied contract changed", err)
	}
	public, _ := json.Marshal(q)
	for _, value := range []string{answer, `"answer"`, `"seed"`, `"mask"`, `"verifier"`} {
		if bytes.Contains(public, []byte(value)) {
			t.Fatal("private data in copy")
		}
	}
	work := proof(q.Pow)
	if _, err = e.redeem(t.Context(), q.Token, "https://other.example", work, answer); err == nil {
		t.Fatal("wrong origin accepted")
	}
	r, err := e.redeem(t.Context(), q.Token, "https://test.example", work, strings.ToLower(answer))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.redeem(t.Context(), q.Token, "https://test.example", work, answer); err == nil {
		t.Fatal("challenge replay")
	}
	if _, err = e.verify(t.Context(), "wrong-secret", r.Token); err == nil {
		t.Fatal("wrong secret accepted")
	}
	if v, err := e.verify(t.Context(), "test-secret", r.Token); err != nil || !v.Success {
		t.Fatal("business verify", err)
	}
	if _, err = e.verify(t.Context(), "test-secret", r.Token); err == nil {
		t.Fatal("response replay")
	}
	for _, global := range []bool{false, true} {
		if global {
			if err = e.configureVisualModes([]string{frozenTextureMode}); err != nil {
				t.Fatal(err)
			}
			r032Site(t, e, nil)
		} else {
			if err = e.configureVisualModes(nil); err != nil {
				t.Fatal(err)
			}
		}
		if _, err = e.issueVisualReplacing(t.Context(), "test", "https://test.example", "enhanced", textRecognitionType.ID, "visual", "", frozenTextureMode); err == nil {
			t.Fatal("copy bypassed explicit authorization")
		}
	}
}

func TestR043PolicyBeforeGenerationAndConsumption(t *testing.T) {
	e := testEngine(t)
	if err := e.configureVisualModes(allVisualModes()); err != nil {
		t.Fatal(err)
	}
	r032Site(t, e, allVisualModes())
	ctx := context.Background()
	q, err := e.issueVisualReplacing(ctx, "test", "https://test.example", "enhanced", "text-recognition", "visual", "", "r027")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	e.generateQuestion = func(kind, level, mode string) (generated, error) { calls++; return generated{}, errRejected }
	for _, level := range []string{"classic", "easy", "standard", "hell"} {
		if _, err := e.issueVisualReplacing(ctx, "test", "https://test.example", level, "text-recognition", "visual", q.Token, "texture-r041"); err == nil {
			t.Fatal("invalid copy level accepted")
		}
	}
	if calls != 0 {
		t.Fatal("invalid copy reached generation")
	}
	c, err := e.parse(q.Token, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	var state int
	if err = e.db.QueryRow("SELECT state FROM challenges WHERE id=?", c.ID).Scan(&state); err != nil || state != 0 {
		t.Fatal("invalid request consumed previous challenge", err)
	}
}
