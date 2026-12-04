package main

import (
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestFirstQuestionFrozen(t *testing.T) {
	legacyBrand, err := os.ReadFile("testdata/entry-brand-r006.html")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"widget.js":  "a9b325e258946f0c06faa958460e7c191e9c2cee68add38aa4e9e2a444928598",
		"embed.css":  "53ed547fd3550290279992f0f347ec5823dbdc90731cc223b740a0a1e65186d0",
		"frame.js":   "f50d9b93c477ea2f8cc0359bc5d0eafe5ab327d90bdcdbedeb4cc128d741b72a",
		"frame.html": "3d8c1d59d531d36e2fb09bad66d300539c7ac0cfd21b52b19043213b9991255a",
		"frame.css":  "00d68da0cf0c325483e1c2fbb4492f675a03620832089c3e3672cd0eb561d9c5",
		"play.html":  "bcab4fcf3d510aa66d52e96a33815a18490e324668df5a844ebac3b0d9d52f52",
		"site.js":    "ddc738293e0136845f36e43e24a188d99b6e050f9ab6a1529d08e9224e7a1bef",
		"site.css":   "bc9672591075795cec02d67931e0487eef5834699bc2099e0ce614d7c29c8bae",
		"bank.html":  "424f8fed3adbb2519e35ae9685aa5bd387ba254f784ef564d8ef6ab6ad342946",
	}
	for file, digest := range want {
		b, err := assets.ReadFile("web/" + file)
		if file == "widget.js" {
			source := string(b)
			start := strings.Index(source, `<span class="epocha-brand" aria-hidden="true">`)
			if start < 0 {
				t.Fatal("missing entry brand")
			}
			end := strings.Index(source[start:], "</span>")
			if end < 0 {
				t.Fatal("missing entry brand boundary")
			}
			b = []byte(source[:start] + string(legacyBrand) + source[start+end+len("</span>"):])
		}
		if file == "embed.css" {
			b = []byte(strings.ReplaceAll(string(b), ".epocha-brand svg{display:block;width:48px;height:44.4px;margin-bottom:0;flex:none}", ".epocha-brand svg{display:block;width:32px;height:32px;margin-bottom:4px;flex:none}"))
		}
		if file == "play.html" {
			b = []byte(strings.ReplaceAll(string(b), `href="/epocanvas-mark.svg"`, `href="/icon.svg"`))
		}
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != digest {
			t.Fatalf("first question changed: %s", file)
		}
	}
}

func TestHoldPublicRoutes(t *testing.T) {
	h := newHandler()
	for _, path := range []string{"/play/hold", "/play?type=hold", "/hold-frame", "/hold.js", "/hold-frame.js", "/hold.css", "/hold-page.js", "/hold-page.css", "/epocanvas-logo.svg", "/epocanvas-scan.svg"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d", path, w.Code)
		}
		csp := w.Header().Get("Content-Security-Policy")
		if path == "/hold-frame" {
			if !strings.Contains(csp, "frame-ancestors https:") {
				t.Fatal("hold frame cannot embed")
			}
		} else if !strings.Contains(csp, "frame-ancestors 'none'") {
			t.Fatal("unexpected embedding permission")
		}
	}
	for _, path := range []string{"/play", "/play?type=entry"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		original, _ := assets.ReadFile("web/play.html")
		if w.Body.String() != string(original) {
			t.Fatalf("first page changed at %s", path)
		}
	}
}
