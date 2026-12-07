package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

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
