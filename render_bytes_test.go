package main

import (
	"encoding/base64"
	"testing"
)

func TestR030ExactImageByteAccounting(t *testing.T) {
	for n := 0; n < 80; n++ {
		s := base64.StdEncoding.EncodeToString(make([]byte, n))
		if pngPayloadBytes(s) != n {
			t.Fatalf("PNG byte accounting %d", n)
		}
	}
}

func TestR042TextureSequenceByteAccounting(t *testing.T) {
	g := generated{image: base64.StdEncoding.EncodeToString(make([]byte, 17)), textureBits: make([]byte, 54)}
	if got := g.imagePayloadBytes(); got != 71 {
		t.Fatal("texture bits omitted from byte accounting", got)
	}
	if got := (generated{image: base64.StdEncoding.EncodeToString(make([]byte, 17))}).imagePayloadBytes(); got != 17 {
		t.Fatal("single-image accounting changed", got)
	}
}
