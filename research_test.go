package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestR032ResearchNamespace(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "r032"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{"index.html": "R032", "evaluation-plan.json": "{}", "ground-truth.json": "private"} {
		if err := os.WriteFile(filepath.Join(root, "r032", name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "r032", "ground-truth.json"), filepath.Join(root, "r032", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	h := researchHandler(root)
	for path, want := range map[string]int{
		"/research/r032/": 200, "/research/r032/evaluation-plan.json": 200,
		"/research/r032/ground-truth.json": 404, "/research/r032/private/ground-truth.json": 404,
		"/research/r032/manifest.json": 404, "/research/r032/../ground-truth.json": 404,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Fatalf("%s: %d, want %d", path, w.Code, want)
		}
	}
}

func TestR030ResearchBoundary(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "index.html"), []byte("study"), 0600)
	os.WriteFile(filepath.Join(root, "ground-truth.json"), []byte("private"), 0600)
	os.Symlink(filepath.Join(root, "ground-truth.json"), filepath.Join(root, "manifest.json"))
	h := researchHandler(root)
	for _, path := range []string{"/research", "/research/ground-truth.json", "/research/private/ground-truth.json", "/research/manifest.json", "/research/../ground-truth.json"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		want := 404
		if path == "/research" {
			want = 200
		}
		if w.Code != want {
			t.Fatal(path, w.Code)
		}
	}
}
