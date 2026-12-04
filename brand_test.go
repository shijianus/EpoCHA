package main

import (
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBrandAssetsStandalone(t *testing.T) {
	h := newHandler()
	// Hashes identify the original files supplied by the user, including whitespace.
	groups := []struct {
		paths []string
		hash  string
	}{
		{[]string{"/epocha-icon.svg", "/icon.svg", "/epocanvas-mark.svg", "/epocanvas-mark-light.svg", "/epocanvas-mark-mono.svg", "/epocanvas-scan.svg"}, "cd32af9b078cf4c7a5fed8436766dd3bd8cd928db6aa632e57c70246c54b0ed6"},
		{[]string{"/epocha-logo.svg", "/epocanvas-logo.svg", "/epocanvas-signature.svg", "/epocanvas-signature-light.svg", "/epocanvas-signature-mono.svg"}, "fc317076793f2840885bff30ac361197e55b4300846e3968687dfde0ed2eb50f"},
	}
	for _, group := range groups {
		for _, path := range group.paths {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "image/svg+xml") {
				t.Fatalf("brand asset %s is not served as SVG: %d", path, w.Code)
			}
			if fmt.Sprintf("%x", sha256.Sum256(w.Body.Bytes())) != group.hash {
				t.Fatalf("%s must serve the exact user-supplied SVG", path)
			}
			d := xml.NewDecoder(strings.NewReader(w.Body.String()))
			var paths int
			for {
				token, err := d.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				if element, ok := token.(xml.StartElement); ok {
					switch element.Name.Local {
					case "text", "image", "script", "foreignObject", "style":
						t.Fatalf("asset %s is not self-contained path artwork", path)
					case "path":
						paths++
					}
					for _, a := range element.Attr {
						if a.Name.Local == "href" && !strings.HasPrefix(a.Value, "#") {
							t.Fatal("external asset reference")
						}
					}
				}
			}
			if paths == 0 {
				t.Fatal("empty brand asset")
			}
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/brand", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "epocha-logo.svg") {
		t.Fatal("brand preview is missing")
	}
}

func TestEntryBrandsUseCurrentArtwork(t *testing.T) {
	asset, err := assets.ReadFile("web/epocha-logo.svg")
	if err != nil {
		t.Fatal(err)
	}
	art := string(asset)
	start := strings.Index(art, "</title>")
	end := strings.LastIndex(art, "</svg>")
	if start < 0 || end <= start {
		t.Fatal("missing standalone artwork")
	}
	art = strings.NewReplacer("\n", "", "\r", "").Replace(art[start+len("</title>") : end])
	brand := `<span class="epocha-brand" aria-hidden="true"><svg viewBox="0 0 80 74" focusable="false">` + art + `</svg></span>`
	for _, file := range []string{"widget.js", "hold.js"} {
		b, err := assets.ReadFile("web/" + file)
		if err != nil || strings.Count(string(b), brand) != 1 {
			t.Fatalf("%s must inline the exact user-supplied artwork", file)
		}
	}
}
