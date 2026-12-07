package main

import (
	"context"
	"encoding/json"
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

func TestR031CatalogClassifiesModesByLevel(t *testing.T) {
	e := testEngine(t)
	enableVisualTestSite(t, e, []string{"negative"})
	h := newAPIHandler(e, "https://test.example", "test", "test-secret")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/catalog", nil))
	var response struct {
		Profiles []struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Default string `json:"default_render_mode"`
			Modes   []struct {
				ID     string   `json:"id"`
				Group  string   `json:"group"`
				Levels []string `json:"levels"`
			} `json:"render_modes"`
		} `json:"text_profiles"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || len(response.Profiles) != 5 {
		t.Fatal("missing classified profiles")
	}
	for i, p := range response.Profiles {
		if p.ID != candidateLevels[i] || p.Name == "" || p.Default != "r027" {
			t.Fatal("profile identity/default")
		}
		expected := 1
		if p.ID == "hell" {
			expected = 2
		}
		if len(p.Modes) != expected || p.Modes[0].ID != "r027" || p.Modes[0].Group != "baseline" {
			t.Fatal("mode grouping or policy leak", p.ID)
		}
		if p.ID == "hell" && (p.Modes[1].ID != "negative" || len(p.Modes[1].Levels) != 1 || p.Modes[1].Levels[0] != "hell") {
			t.Fatal("candidate level scope")
		}
	}
}

func TestR031OriginalDefaultsAndDirectGeneration(t *testing.T) {
	e := testEngine(t)
	for _, level := range candidateLevels {
		for _, mode := range []string{"", "r027"} {
			q, err := e.issueVisualReplacing(context.Background(), "test", "https://test.example", level, "text-recognition", "visual", "", mode)
			if err != nil || q.RenderMode != "r027" || q.Level != level || q.Presentation != "animated" {
				t.Fatal("original default changed", level, err)
			}
		}
		if level != "hell" {
			for _, mode := range allVisualModes() {
				if _, err := generateVisualQuestion("text-recognition", level, mode); err == nil {
					t.Fatal("direct generation accepted candidate outside hell", level, mode)
				}
			}
		}
	}
}
