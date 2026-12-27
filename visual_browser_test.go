package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestR029BrowserIntegration(t *testing.T) {
	for _, tool := range []string{"node", "chromium"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("BLOCKED: Linux browser tool missing: " + tool)
		}
	}
	e := testEngine(t)
	private, err := os.CreateTemp(t.TempDir(), "answers-*.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer private.Close()
	var mu sync.Mutex
	e.generateQuestion = func(kind, level, mode string) (generated, error) {
		g, err := generateVisualQuestion(kind, level, mode)
		if err == nil && (isLettersType(kind) || kind == "depth-letters") {
			encoded := g.image
			if kind == "depth-letters" {
				encoded = g.frames[0]
			}
			raw, _ := base64.StdEncoding.DecodeString(encoded)
			sum := sha256.Sum256(raw)
			mu.Lock()
			err = json.NewEncoder(private).Encode(map[string]string{"sha256": hex.EncodeToString(sum[:]), "answer": g.answer})
			mu.Unlock()
		}
		return g, err
	}
	var handler http.Handler
	ready := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-ready; handler.ServeHTTP(w, r) }))
	defer s.Close()
	if err = e.configureVisualModes(allVisualModes()); err != nil {
		t.Fatal(err)
	}
	site := siteConfig{ID: "test", Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret")), Origins: []string{s.URL}, Types: []string{"entry", "hold", "text-recognition", "depth-letters"}, VisualModes: allVisualModes()}
	if err = e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	api, static := newAPIHandler(e, s.URL, "test", "test-secret"), newHandler()
	handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) > 5 && r.URL.Path[:5] == "/api/" || r.URL.Path == "/siteverify" {
			api.ServeHTTP(w, r)
		} else {
			static.ServeHTTP(w, r)
		}
	})
	close(ready)
	out := os.Getenv("EPOCHA_R029_BROWSER_OUT")
	if out == "" {
		out = t.TempDir()
	}
	if err = os.MkdirAll(out, 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "docs/r029-browser.mjs", s.URL, out, private.Name())
	log, err := cmd.CombinedOutput()
	if writeErr := os.WriteFile(filepath.Join(out, "run.txt"), log, 0600); writeErr != nil {
		t.Fatal(writeErr)
	}
	if err != nil {
		t.Fatalf("Linux browser: %v\n%s", err, log)
	}
	t.Log(string(log))
}
