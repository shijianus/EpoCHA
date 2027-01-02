package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestR045TextureCompactSequence(t *testing.T) {
	g, err := generateTextureSequence(t.Context(), "AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	if g.textureFrames < 60 || g.textureFrames > 75 || g.image != "" || g.mime != "application/vnd.epocha.texture-bitset" {
		t.Fatalf("Texture must use 60–75 bitset frames without PNG/base64: frames=%d mime=%s", g.textureFrames, g.mime)
	}
	if n := g.imagePayloadBytes(); n == 0 || n > 90000 {
		t.Fatal("frame budget", n)
	}
}

func TestR045TextureHTTPBudget(t *testing.T) {
	e := testEngine(t)
	enableVisualTestSite(t, e, []string{"texture"})
	for _, encoding := range []string{"identity", "gzip"} {
		body := `{"site_key":"test","origin":"https://test.example","type":"text-recognition","mode":"visual","level":"hell","render_mode":"texture","prepare":true}`
		r := httptest.NewRequest(http.MethodPost, "/api/challenge", strings.NewReader(body))
		r.Header.Set("Origin", "https://test.example")
		r.Header.Set("Accept-Encoding", encoding)
		w := httptest.NewRecorder()
		started := time.Now()
		newAPIHandler(e, "https://test.example", "test", "test-secret").ServeHTTP(w, r)
		elapsed := time.Since(started)
		if w.Code != 200 || w.Header().Get("Content-Type") != textureBitsetMIME || w.Body.Len() > 90000 {
			t.Fatal("binary response", w.Code, w.Body.Len())
		}
		raw := w.Body.Bytes()
		if encoding == "gzip" {
			z, err := gzip.NewReader(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			raw, err = io.ReadAll(io.LimitReader(z, 90001))
			if err != nil {
				t.Fatal(err)
			}
			if err = z.Close(); err != nil {
				t.Fatal(err)
			}
		}
		if len(raw) < 12 || string(raw[:8]) != textureBitsetMagic {
			t.Fatal("binary header")
		}
		n := int(binary.LittleEndian.Uint32(raw[8:12]))
		if n > 8192 || len(raw) != 12+n+60*textureFrameBytes {
			t.Fatal("binary length", n, len(raw))
		}
		var meta map[string]any
		if err := json.Unmarshal(raw[12:12+n], &meta); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"image", "texture_images", "texture_bits", "answer", "seed", "mask", "verifier"} {
			if _, ok := meta[key]; ok {
				t.Fatal("forbidden public field", key)
			}
		}
		if meta["requires_activation"] != true || meta["texture_frames"] != float64(60) {
			t.Fatal("activation/frame metadata")
		}
		t.Logf("%s response=%d bytes (%.3f decimal KB), decoded=%d, frames=60, handler=%v", encoding, w.Body.Len(), float64(w.Body.Len())/1000, len(raw), elapsed)
	}
}

func TestR045TextureLoadingHTML(t *testing.T) {
	r := httptest.NewRequest("GET", "/text-recognition-frame?level=hell&render_mode=texture", nil)
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, r)
	if !bytes.Contains(w.Body.Bytes(), []byte("从左到右输入六位大写字母或数字（不区分大小写）。")) || strings.Contains(w.Body.String(), ">动画速度<") || strings.Contains(w.Body.String(), "六位字符，区分大小写") {
		t.Fatal("Texture first HTML paints stale instruction or controls")
	}
}

func TestR045TextureLoopAndScope(t *testing.T) {
	flow, err := newTextureFlow("AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	first, _, err := flow.next(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for frame := 1; frame <= 60; frame++ {
		tile, _, err := flow.next(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if frame == 60 && !bytes.Equal(first.Pix, tile.Pix) {
			t.Fatal("loop does not close exactly")
		}
	}
	for _, mode := range []string{"r027", "contour", "relief", "adaptive"} {
		r := httptest.NewRequest("GET", "/text-recognition-frame?level=hell&render_mode="+mode, nil)
		w := httptest.NewRecorder()
		newHandler().ServeHTTP(w, r)
		if !bytes.Contains(w.Body.Bytes(), []byte("六位字符，区分大小写")) || !bytes.Contains(w.Body.Bytes(), []byte(">动画速度<")) {
			t.Fatal("other mode initial HTML changed", mode)
		}
	}
}
