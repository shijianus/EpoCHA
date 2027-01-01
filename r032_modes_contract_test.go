package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func r032Site(t *testing.T, e *engine, modes []string) siteConfig {
	t.Helper()
	site := siteConfig{ID: "test", Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret")), Origins: []string{"https://test.example"}, VisualModes: modes}
	if err := e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	return site
}

func TestR032CatalogReliefIdentityAndPolicy(t *testing.T) {
	e := testEngine(t)
	if err := e.configureVisualModes(allVisualModes()); err != nil {
		t.Fatal(err)
	}
	r032Site(t, e, allVisualModes())
	h := newAPIHandler(e, "https://test.example", "test", "test-secret")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/catalog", nil))
	var catalog struct {
		Profiles []textProfile    `json:"text_profiles"`
		Modes    []textRenderMode `json:"text_render_modes"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &catalog) != nil || len(catalog.Profiles) != 5 {
		t.Fatal("classified catalog missing")
	}
	wantModes := []string{"adaptive-negative", "relief", "negative", "deconstructed", "contour", "fragmented", "gestalt", "texture", "adaptive", "slide", "flashlight"}
	hellCatalog := slices.DeleteFunc(slices.Clone(catalog.Modes), func(m textRenderMode) bool { return !slices.Contains(m.Levels, "hell") })
	for i, profile := range catalog.Profiles {
		if profile.ID != candidateLevels[i] || profile.Name == "" {
			t.Fatalf("profile identity changed: %+v", profile)
		}
		if profile.ID != "hell" {
			count := 1
			if profile.ID == "enhanced" {
				count = 2
			}
			if profile.DefaultRenderMode != "r027" || len(profile.RenderModes) != count || profile.RenderModes[0].ID != "r027" || profile.RenderModes[0].Group != "baseline" || !slices.Equal(profile.RenderModes[0].Levels, candidateLevels[:4]) {
				t.Fatalf("original scope/default changed: %+v", profile)
			}
			continue
		}
		if profile.DefaultRenderMode != wantModes[0] || len(profile.RenderModes) != len(wantModes) || !reflect.DeepEqual(profile.RenderModes, hellCatalog) {
			t.Fatalf("hell default/modes disagree with catalog: %+v", profile)
		}
		for j, mode := range profile.RenderModes {
			group := "historical"
			if j < 2 || wantModes[j] == "slide" || wantModes[j] == "flashlight" {
				group = "candidate"
			}
			if mode.ID != wantModes[j] || mode.Group != group || !slices.Equal(mode.Levels, []string{"hell"}) || mode.Assurance != "experimental-visual" || mode.Presentation != visualPresentation(mode.ID) {
				t.Errorf("hell mode %d: %+v", j, mode)
			}
			if mode.ID == "relief" && !strings.Contains(mode.Name, "曲面留白") || mode.ID == "adaptive-negative" && !strings.Contains(mode.Name, "曲面正负空间") {
				t.Errorf("candidate identity: %+v", mode)
			}
		}
	}
	if !slices.Contains(allVisualModes(), "relief") {
		t.Error("relief missing from server mode allowlist")
	}
	if err := e.configureVisualModes([]string{"relief"}); err != nil {
		t.Fatalf("relief server opt-in rejected: %v", err)
	}
	r032Site(t, e, nil)
	if err := e.visualModeAllowed(context.Background(), "test", "relief"); err == nil {
		t.Fatal("global opt-in bypassed site policy")
	}
	r032Site(t, e, []string{"relief"})
	if err := e.visualModeAllowed(context.Background(), "test", "relief"); err != nil {
		t.Fatal("double opt-in rejected", err)
	}
	if err := e.configureVisualModes(nil); err != nil {
		t.Fatal(err)
	}
	if err := e.visualModeAllowed(context.Background(), "test", "relief"); err == nil {
		t.Fatal("site opt-in bypassed global policy")
	}
}

func TestR032ModeVersionsPreserveLegacy(t *testing.T) {
	for _, tc := range []struct{ mode, version, presentation string }{
		{"r027", "r027", "animated"},
		{"negative", "r028-r029", "static"},
		{"deconstructed", "r028-r029", "static"},
		{"contour", "r036.3", "static"},
		{"fragmented", "r028-r029", "static"},
		{"gestalt", "r028-r029", "static"},
		{"texture", "r041.1", "animated"},
		{"adaptive", "r034.2", "animated"},
		{"adaptive-negative", "r033.1", "static"},
		{"relief", "r032.1", "static"},
	} {
		if got := visualVersion(tc.mode); got != tc.version {
			t.Errorf("%s version = %s, want %s", tc.mode, got, tc.version)
		}
		if got := visualPresentation(tc.mode); got != tc.presentation {
			t.Errorf("%s presentation = %s, want %s", tc.mode, got, tc.presentation)
		}
	}
}

func TestR032ReliefRejectsNonHellBeforeSideEffects(t *testing.T) {
	e := testEngine(t)
	if err := e.configureVisualModes([]string{"relief"}); err != nil {
		t.Fatalf("relief server opt-in rejected: %v", err)
	}
	r032Site(t, e, []string{"relief"})
	ctx := context.Background()
	old, err := e.issue(ctx, "test", "https://test.example", "classic", "text-recognition", "visual")
	if err != nil {
		t.Fatal(err)
	}
	claim, err := e.parse(old.Token, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	budget := e.renderBudgets["test"]
	before := e.renderSnapshot().Groups
	called := false
	e.generateQuestion = func(string, string, string) (generated, error) {
		called = true
		return generated{}, errRejected
	}
	h := newAPIHandler(e, "https://test.example", "test", "test-secret")
	for _, level := range []string{"classic", "easy", "standard", "enhanced"} {
		for _, kind := range []string{"text-recognition", "letters", "letters-veil"} {
			if validRenderSelection(kind, level, "relief") {
				t.Fatalf("invalid selection accepted: %s/%s", kind, level)
			}
			if _, err := generateVisualQuestionContext(nil, kind, level, "relief"); !errors.Is(err, errRejected) {
				t.Fatalf("direct generation did not reject before context use: %s/%s: %v", kind, level, err)
			}
			body, _ := json.Marshal(map[string]string{"site_key": "test", "origin": "https://test.example", "type": kind, "mode": "visual", "level": level, "render_mode": "relief", "replace_challenge": old.Token})
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/api/challenge", strings.NewReader(string(body)))
			r.Header.Set("Origin", "https://test.example")
			h.ServeHTTP(w, r)
			if w.Code != 400 || strings.TrimSpace(w.Body.String()) != `{"error":"request-rejected"}` {
				t.Fatalf("%s/%s: status=%d body=%s", kind, level, w.Code, w.Body.String())
			}
		}
	}
	for _, kind := range []string{"text-recognition", "letters", "letters-veil"} {
		body, _ := json.Marshal(map[string]string{"site_key": "test", "origin": "https://test.example", "type": kind, "mode": "visual", "level": "hell", "render_mode": "r027", "replace_challenge": old.Token})
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/challenge", strings.NewReader(string(body)))
		r.Header.Set("Origin", "https://test.example")
		h.ServeHTTP(w, r)
		if w.Code != 400 || strings.TrimSpace(w.Body.String()) != `{"error":"request-rejected"}` {
			t.Fatalf("%s/hell accepted r027: status=%d", kind, w.Code)
		}
	}
	for _, kind := range []string{"entry", "hold"} {
		if _, err := e.issueVisualReplacing(ctx, "test", "https://test.example", "hell", kind, "visual", old.Token, "relief"); !errors.Is(err, errRejected) {
			t.Fatalf("relief accepted another type: %s: %v", kind, err)
		}
	}
	var state, count int
	if err := e.db.QueryRow("SELECT state FROM challenges WHERE id=?", claim.ID).Scan(&state); err != nil || state != 0 {
		t.Fatal("invalid replacement consumed previous challenge", err)
	}
	for _, table := range []string{"challenges", "challenge_renders"} {
		if err := e.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil || count != 1 {
			t.Fatal("invalid requests changed ledger", table, count, err)
		}
	}
	if called || len(e.renderSlots) != 0 || e.renderBudgets["test"] != budget || !reflect.DeepEqual(before, e.renderSnapshot().Groups) {
		t.Fatal("invalid selections reached generation or spent render budget/telemetry")
	}
}
