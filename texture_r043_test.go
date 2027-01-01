package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestR043EnhancedCatalogAndScope(t *testing.T) {
	e := testEngine(t)
	if err := e.configureVisualModes(allVisualModes()); err != nil { t.Fatal(err) }
	r032Site(t, e, allVisualModes())
	w := httptest.NewRecorder()
	newAPIHandler(e, "https://test.example", "test", "test-secret").ServeHTTP(w, httptest.NewRequest("GET", "/api/catalog", nil))
	var catalog struct { Profiles []textProfile `json:"text_profiles"` }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &catalog) != nil { t.Fatal("catalog failed") }
	for _, p := range catalog.Profiles {
		if p.ID == "enhanced" {
			if len(p.RenderModes) != 2 || p.RenderModes[0].ID != "r027" || p.RenderModes[1].ID != "texture-r041" || p.DefaultRenderMode != "r027" { t.Fatalf("high difficulty needs original and frozen copy: %+v", p) }
		} else {
			for _, m := range p.RenderModes { if m.ID == "texture-r041" { t.Fatal("copy escaped enhanced") } }
		}
	}
	for _, level := range candidateLevels {
		if got := validRenderSelection("text-recognition", level, "texture-r041"); got != (level == "enhanced") { t.Fatalf("selection %s = %v", level, got) }
	}
	if !slices.Contains(allVisualModes(), "texture-r041") { t.Fatal("copy missing from explicit authorization") }
	if visualVersion("texture-r041") != "r041.1" || visualPresentation("texture-r041") != "animated" { t.Fatal("frozen identity changed") }
}

func TestR043BaselinePixelReceipt(t *testing.T) {
	for _, fixture := range []struct{answer string; seed uint64}{{"AC7DFQ",41},{"34679A",42},{"MNPQRT",43}} {
		atlas, _, err := renderTexture(fixture.answer, fixture.seed)
		if err != nil { t.Fatal(err) }
		t.Logf("baseline %s %d %x",fixture.answer,fixture.seed,sha256.Sum256(atlas.Pix))
	}
}

func TestR043PolicyBeforeGenerationAndConsumption(t *testing.T) {
	e := testEngine(t)
	if err := e.configureVisualModes(allVisualModes()); err != nil { t.Fatal(err) }
	r032Site(t,e,allVisualModes())
	ctx := context.Background()
	q,err := e.issueVisualReplacing(ctx,"test","https://test.example","enhanced","text-recognition","visual","","r027")
	if err != nil { t.Fatal(err) }
	calls:=0
	e.generateQuestion=func(kind,level,mode string)(generated,error){ calls++;return generated{},errRejected }
	for _,level:=range []string{"classic","easy","standard","hell"} {
		if _,err:=e.issueVisualReplacing(ctx,"test","https://test.example",level,"text-recognition","visual",q.Token,"texture-r041");err==nil {t.Fatal("invalid copy level accepted")}
	}
	if calls!=0 {t.Fatal("invalid copy reached generation")}
	c,err:=e.parse(q.Token,"challenge");if err!=nil {t.Fatal(err)}
	var state int
	if err=e.db.QueryRow("SELECT state FROM challenges WHERE id=?",c.ID).Scan(&state);err!=nil||state!=0 {t.Fatal("invalid request consumed previous challenge",err)}
}
