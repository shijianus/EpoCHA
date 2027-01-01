package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestR042WebGLRealFrames(t *testing.T) {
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
	atlases := map[string]*image.Paletted{}
	for _, level := range candidateLevels {
		atlas, _, err := renderTextureFlow(t.Context(), "AC7DFQ", level, 4201)
		if err != nil {
			t.Fatal(err)
		}
		atlases[level] = atlas
	}
	static := newHandler()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fixture":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<!doctype html><canvas width="264" height="96"></canvas><script src="/texture-playback.js"></script><script>globalThis.fixtureReady=true</script>`)
		case "/atlas":
			atlas := atlases[r.URL.Query().Get("level")]
			if atlas == nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			_ = png.Encode(w, atlas)
		case "/pixels":
			atlas := atlases[r.URL.Query().Get("level")]
			if atlas == nil {
				http.NotFound(w, r)
				return
			}
			frames := make([][]uint8, textureFrames)
			for i := range frames {
				tile := textureTile(atlas, i)
				a := make([]uint8, candidatePixels)
				for p, index := range tile.Pix {
					a[p] = uint8(textureDark + int(index)*(textureLight-textureDark))
				}
				frames[i] = a
			}
			_ = json.NewEncoder(w).Encode(frames)
		default:
			static.ServeHTTP(w, r)
		}
	}))
	defer s.Close()
	log, err := exec.CommandContext(t.Context(), "node", "docs/texture-webgl.mjs", s.URL, out).CombinedOutput()
	_ = os.WriteFile(filepath.Join(out, "browser.log"), log, 0600)
	if err != nil {
		t.Fatalf("Linux WebGL: %v\n%s", err, log)
	}
	t.Log(string(log))
	// L5 uses frames read from the real fragment shader, not a substitute
	// renderer. They have already been compared byte-for-byte to the atlas.
	metrics := map[string]any{}
	for _, level := range candidateLevels {
		raw, err := os.ReadFile(filepath.Join(out, level+"-browser-frames.bin"))
		if err != nil || len(raw) != 31*candidatePixels {
			t.Fatal(err)
		}
		frames := make([][]float64, 31)
		for i := range frames {
			frames[i] = make([]float64, candidatePixels)
			for p := range frames[i] {
				frames[i][p] = float64(raw[i*candidatePixels+p])
			}
		}
		scene, _ := newTextureScene("AC7DFQ", level, rand.New(rand.NewPCG(4201, 4201^0x4201face)))
		mask := textureCoverage(scene.masks(.5))
		for _, reverse := range []bool{false, true} {
			mean, shifts := textureAlignedMean(frames, reverse)
			name := fmt.Sprintf("%s-real-reverse-%t", level, reverse)
			textureAttackImages(t, out, name, mean)
			delta, snr, corr := textureCropMetrics(mean, mask)
			status := "PASS"
			if delta >= 1.5 || snr >= .3 || corr >= .15 {
				status = "FAIL"
				t.Errorf("real WebGL L5 %s delta=%f snr=%f correlation=%f", level, delta, snr, corr)
			}
			metrics[name] = map[string]any{"status": status, "mean_gray_delta": delta, "pooled_snr": snr, "mask_correlation": corr, "shifts": shifts}
		}
	}
	raw, _ := json.MarshalIndent(metrics, "", "  ")
	if err := os.WriteFile(filepath.Join(out, "l5-real.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
}
