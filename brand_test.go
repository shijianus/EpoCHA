package main

import (
	"encoding/xml"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBrandAssetsStandalone(t *testing.T) {
	h := newHandler()
	for _, name := range []string{"mark", "mark-light", "mark-mono", "signature", "signature-light", "signature-mono"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/epocanvas-"+name+".svg", nil))
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "image/svg+xml") {
			t.Fatalf("brand asset %s is not served as SVG: %d", name, w.Code)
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
					t.Fatalf("asset %s is not self-contained path artwork", name)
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
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/brand", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "epocanvas-signature.svg") {
		t.Fatal("brand preview is missing")
	}
}

func TestEntryBrandsUseCurrentArtwork(t *testing.T) {
	asset, err := assets.ReadFile("web/epocanvas-mark.svg")
	if err != nil {
		t.Fatal(err)
	}
	art := string(asset)
	start := strings.Index(art, "<g ")
	end := strings.LastIndex(art, "</svg>")
	if start < 0 || end <= start {
		t.Fatal("missing standalone artwork")
	}
	art = strings.NewReplacer("\n", "", "\r", "").Replace(art[start:end])
	brand := `<span class="epocha-brand" aria-hidden="true"><svg viewBox="0 0 48 48" focusable="false">` + art + `</svg><small>EpoCanvas</small></span>`
	for _, file := range []string{"widget.js", "hold.js"} {
		b, err := assets.ReadFile("web/" + file)
		if err != nil || strings.Count(string(b), brand) != 1 {
			t.Fatalf("%s must use the exact current standalone mark and brand name", file)
		}
	}
}
