package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestR045BitsetBrowserPixels(t *testing.T) {
	for _, tool := range []string{"chromium", "node"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("BLOCKED: " + tool + " missing")
		}
	}
	out := os.Getenv("EPOCHA_TEXTURE_BROWSER_OUT")
	if out == "" {
		out = t.TempDir()
	}
	if err := os.MkdirAll(out, 0700); err != nil {
		t.Fatal(err)
	}
	g, err := generateTextureSequence(t.Context(), "AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	flow, _ := newTextureFlow("AC7DFQ", "hell", 4201)
	hashes := make([]string, 60)
	for frame := 0; frame < 60; frame++ {
		tile, _, err := flow.next(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		rgba := make([]byte, candidatePixels*4)
		for p, v := range tile.Pix {
			r, g, b, a := tile.Palette[v].RGBA()
			rgba[4*p], rgba[4*p+1], rgba[4*p+2], rgba[4*p+3] = byte(r>>8), byte(g>>8), byte(b>>8), byte(a>>8)
		}
		h := sha256.Sum256(rgba)
		hashes[frame] = hex.EncodeToString(h[:])
	}
	static := newHandler()
	e := testEngine(t)
	var api http.Handler
	ready := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fixture":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><canvas width="264" height="96"></canvas><script src="/texture-playback.js"></script><script>globalThis.fixtureReady=true</script>`)
		case "/bits":
			sendTextureBits(w, r, challengeDTO{RenderMode: "texture", RendererVersion: textureVersion, TextureFrames: 60, TextureBits: g.textureBits, Mime: g.mime})
		case "/hashes":
			_ = json.NewEncoder(w).Encode(hashes)
		default:
			if len(r.URL.Path) >= 5 && r.URL.Path[:5] == "/api/" {
				<-ready
				api.ServeHTTP(w, r)
			} else {
				static.ServeHTTP(w, r)
			}
		}
	}))
	defer s.Close()
	if err = e.configureVisualModes([]string{"texture"}); err != nil {
		t.Fatal(err)
	}
	if err = e.syncSites([]siteConfig{{ID: "test", Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret")), Origins: []string{s.URL}, VisualModes: []string{"texture"}}}); err != nil {
		t.Fatal(err)
	}
	api = newAPIHandler(e, s.URL, "test", "test-secret")
	close(ready)
	log, err := exec.CommandContext(t.Context(), "node", "docs/texture-bitset-browser.mjs", s.URL, out).CombinedOutput()
	_ = os.WriteFile(filepath.Join(out, "browser.log"), log, 0600)
	if err != nil {
		t.Fatalf("Linux bitset browser: %v\n%s", err, log)
	}
	t.Log(string(log))
}
