package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLibraryAndArtwork(t *testing.T) {
	handler := newHandler()
	get := func(path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d", path, w.Code)
		}
		return w.Body.String()
	}
	page := get("/")
	if page != get("/library") || strings.Count(page, "<article") != len(publishedTypes()) {
		t.Fatal("library does not match the playable catalog")
	}
	for _, path := range []string{"/play", "/play/hold", "/play/text-recognition", "/play/depth-letters", "/materials"} {
		if !strings.Contains(page, `href="`+path+`"`) {
			t.Fatalf("missing navigation to %s", path)
		}
	}
	archive, _ := assets.ReadFile("web/bank.html")
	if get("/materials") != string(archive) {
		t.Fatal("missing original material collection")
	}
	for _, path := range []string{"/library.css", "/epocha-icon.svg", "/library-stamp.svg"} {
		get(path)
	}
	if !strings.Contains(get("/hold-frame"), `src="/epocha-icon.svg"`) ||
		!strings.Contains(page, `src="/epocha-icon.svg"`) {
		t.Fatal("hold widget and library must show the same artwork")
	}
}
