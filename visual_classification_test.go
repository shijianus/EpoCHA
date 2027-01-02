package main

import (
	"context"
	"encoding/json"
 "encoding/binary"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestR031RejectCandidatesOutsideHellBeforeSideEffects(t *testing.T) {
	e := testEngine(t)
	enableVisualTestSite(t, e, candidateModes)
	ctx := context.Background()
	old, err := e.issue(ctx, "test", "https://test.example", "classic", "text-recognition", "visual")
	if err != nil {
		t.Fatal(err)
	}
	c, _ := e.parse(old.Token, "challenge")
	budget := e.renderBudgets["test"]
	called := false
	e.generateQuestion = func(string, string, string) (generated, error) { called = true; return generated{}, errRejected }
	h := newAPIHandler(e, "https://test.example", "test", "test-secret")
	for _, level := range []string{"classic", "easy", "standard", "enhanced"} {
		for _, mode := range allVisualModes() {
			if mode == "texture" {
				continue
			}
			body, _ := json.Marshal(map[string]string{"site_key": "test", "origin": "https://test.example", "type": "letters-veil", "mode": "visual", "level": level, "render_mode": mode, "replace_challenge": old.Token})
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/api/challenge", strings.NewReader(string(body)))
			r.Header.Set("Origin", "https://test.example")
			h.ServeHTTP(w, r)
			if w.Code != 400 || strings.TrimSpace(w.Body.String()) != `{"error":"request-rejected"}` {
				t.Fatalf("%s/%s: status=%d", mode, level, w.Code)
			}
		}
	}
	if called {
		t.Fatal("invalid render combination reached generation")
	}
	var state, count int
	if err = e.db.QueryRow("SELECT state FROM challenges WHERE id=?", c.ID).Scan(&state); err != nil || state != 0 {
		t.Fatal("invalid replacement consumed previous challenge", err)
	}
	if err = e.db.QueryRow("SELECT COUNT(*) FROM challenges").Scan(&count); err != nil || count != 1 {
		t.Fatal("invalid requests created challenges", err)
	}
	if len(e.renderSlots) != 0 || e.renderBudgets["test"] != budget {
		t.Fatal("invalid combinations spent render budget")
	}
}

func TestR033CatalogAndDefaultFollowAuthorizedOrder(t *testing.T) {
	for _, tc := range []struct {
		name               string
		global, site, want []string
	}{
		{"priority", allVisualModes(), []string{"texture", "relief", "adaptive-negative"}, []string{"adaptive-negative", "relief", "texture"}},
		{"relief", allVisualModes(), []string{"negative", "relief"}, []string{"relief", "negative"}},
		{"historical", allVisualModes(), []string{"adaptive", "texture", "negative"}, []string{"negative", "texture", "adaptive"}},
		{"intersection", []string{"texture"}, []string{"adaptive-negative", "texture"}, []string{"texture"}},
		{"site-disabled", allVisualModes(), nil, []string{}},
		{"global-disabled", nil, []string{"relief"}, []string{}},
		{"no-overlap", []string{"texture"}, []string{"relief"}, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := testEngine(t)
			if err := e.configureVisualModes(allVisualModes()); err != nil {
				t.Fatal(err)
			}
			r032Site(t, e, tc.site)
			if err := e.configureVisualModes(tc.global); err != nil {
				t.Fatal(err)
			}
			h := newAPIHandler(e, "https://test.example", "test", "test-secret")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/api/catalog", nil))
			var response struct {
				Profiles []textProfile    `json:"text_profiles"`
				Modes    []textRenderMode `json:"text_render_modes"`
			}
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || len(response.Profiles) != 5 {
				t.Fatal("missing classified profiles")
			}
			hell := response.Profiles[4]
			if hell.ID != "hell" || hell.RenderModes == nil || response.Modes == nil || len(hell.RenderModes) != len(tc.want) || len(response.Modes) != len(tc.want) {
				t.Fatalf("wrong hell mode arrays: %+v", response)
			}
			for i, id := range tc.want {
				if hell.RenderModes[i].ID != id || response.Modes[i].ID != id {
					t.Fatalf("catalog order: got %+v, want %v", response, tc.want)
				}
			}
			w = httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/api/challenge", strings.NewReader(`{"site_key":"test","origin":"https://test.example","type":"letters","mode":"visual","level":"hell"}`))
			r.Header.Set("Origin", "https://test.example")
			h.ServeHTTP(w, r)
			if len(tc.want) == 0 {
				if hell.DefaultRenderMode != "" || w.Code != 400 || strings.TrimSpace(w.Body.String()) != `{"error":"request-rejected"}` || len(e.renderBudgets) != 0 {
					t.Fatalf("unavailable hell default %q, status %d", hell.DefaultRenderMode, w.Code)
				}
				return
			}
			var q challengeDTO
            payload:=w.Body.Bytes()
            if w.Header().Get("Content-Type")==textureBitsetMIME {
                if len(payload)<12||string(payload[:8])!=textureBitsetMagic{t.Fatal("Texture header")}
                n:=int(binary.LittleEndian.Uint32(payload[8:12]));if n>8192||len(payload)!=12+n+60*textureFrameBytes{t.Fatal("Texture size")}
                payload=payload[12:12+n]
            }
			if hell.DefaultRenderMode != tc.want[0] || w.Code != 200 || json.Unmarshal(payload, &q) != nil || q.Type != "text-recognition" || q.RenderMode != tc.want[0] || q.RendererVersion != visualVersion(tc.want[0]) {
				t.Fatalf("default %q, issued %q, status %d, want %q", hell.DefaultRenderMode, q.RenderMode, w.Code, tc.want[0])
			}
		})
	}
}

func TestR031OriginalDefaultsAndDirectGeneration(t *testing.T) {
	e := testEngine(t)
	for _, level := range []string{"classic", "easy", "standard", "enhanced"} {
		for _, mode := range []string{"", "r027"} {
			q, err := e.issueVisualReplacing(context.Background(), "test", "https://test.example", level, "text-recognition", "visual", "", mode)
			if err != nil || q.RenderMode != "r027" || q.Level != level || q.Presentation != "animated" {
				t.Fatal("original default changed", level, err)
			}
		}
		for _, mode := range allVisualModes() {
			if mode == "texture" {
				continue
			}
			if _, err := generateVisualQuestion("text-recognition", level, mode); err == nil {
				t.Fatal("direct generation accepted candidate outside hell", level, mode)
			}
		}
	}
}

func TestR033RejectOriginalAndUnresolvedHell(t *testing.T) {
	e := testEngine(t)
	for _, kind := range []string{"text-recognition", "letters", "letters-veil"} {
		for _, mode := range []string{"", "r027"} {
			if validRenderSelection(kind, "hell", mode) {
				t.Fatalf("accepted unresolved or original selection %s/%q", kind, mode)
			}
			if _, err := generateVisualQuestion(kind, "hell", mode); !errors.Is(err, errRejected) {
				t.Fatalf("direct generation %s/%q: %v", kind, mode, err)
			}
			if _, err := e.issueVisualReplacing(t.Context(), "test", "https://test.example", "hell", kind, "visual", "", mode); !errors.Is(err, errRejected) {
				t.Fatalf("unconfigured site accepted %s/%q: %v", kind, mode, err)
			}
		}
	}
	if len(e.renderBudgets) != 0 {
		t.Fatal("unavailable hell spent render budget")
	}
}
