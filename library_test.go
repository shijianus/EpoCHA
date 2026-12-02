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
	if page != get("/library") || strings.Count(page, "<article") != 2 {
		t.Fatal("expected two published questions on both library routes")
	}
	for _, path := range []string{"/play", "/play/hold", "/materials"} {
		if !strings.Contains(page, `href="`+path+`"`) {
			t.Fatalf("missing navigation to %s", path)
		}
	}
	archive, _ := assets.ReadFile("web/bank.html")
	if get("/materials") != string(archive) {
		t.Fatal("missing original material collection")
	}
	for _, path := range []string{"/library.css", "/epocanvas-print.svg", "/library-stamp.svg"} {
		get(path)
	}
	if !strings.Contains(get("/hold-frame"), `src="/epocanvas-print.svg"`) ||
		!strings.Contains(page, `src="/epocanvas-print.svg"`) {
		t.Fatal("hold widget and library must show the same artwork")
	}
}
