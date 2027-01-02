package main

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestR045TextureCompactSequence(t *testing.T) {
	g, err := generateTextureSequence(t.Context(), "AC7DFQ", "hell", 4201)
	if err != nil { t.Fatal(err) }
	if g.textureFrames < 60 || g.textureFrames > 75 || g.image != "" || len(g.textureImages) != 0 || g.mime != "application/vnd.epocha.texture-bitset" {
		t.Fatalf("Texture must use 60–75 bitset frames without PNG/base64: frames=%d mime=%s chunks=%d", g.textureFrames, g.mime, len(g.textureImages))
	}
	if n := g.imagePayloadBytes(); n == 0 || n > 90000 { t.Fatal("frame budget", n) }
}

func TestR045TextureLoadingHTML(t *testing.T) {
	r := httptest.NewRequest("GET", "/text-recognition-frame?level=hell&render_mode=texture", nil)
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, r)
	if !bytes.Contains(w.Body.Bytes(), []byte("从左到右输入六位大写字母或数字（不区分大小写）。")) || strings.Contains(w.Body.String(), ">动画速度<") || strings.Contains(w.Body.String(), "六位字符，区分大小写") {
		t.Fatal("Texture first HTML paints stale instruction or controls")
	}
}
