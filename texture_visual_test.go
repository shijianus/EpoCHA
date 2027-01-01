package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"testing"
)

func decodeTexture(t *testing.T, g generated) *image.Paletted {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(g.image)
	if err != nil || g.mime != "image/png" || len(raw) > 65536 || !validTextureAnswer(g.answer) {
		t.Fatal("invalid Texture payload", err)
	}
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil || im.Bounds() != image.Rect(0, 0, frameWidth*textureColumns, frameHeight*textureChunkRows) {
		t.Fatal("invalid Texture atlas dimensions", err)
	}
	pal, ok := im.(*image.Paletted)
	if !ok || len(pal.Palette) != len(textureLivePalette) {
		t.Fatal("invalid Texture palette")
	}
	for i, c := range pal.Palette {
		if c != textureLivePalette[i] {
			t.Fatal("palette mismatch")
		}
	}
	return pal
}

func TestR041TextureLive(t *testing.T) {
	g, err := generateVisualQuestion("text-recognition", "hell", "texture")
	if err != nil {
		t.Fatal(err)
	}
	decodeTexture(t, g)
	if g.instruction != textureInstruction || visualVersion("texture") != "r042.3" || visualPresentation("texture") != "animated" {
		t.Fatal("Texture metadata")
	}
	for _, level := range []string{"classic", "easy", "standard", "enhanced"} {
		if g, err := generateVisualQuestion("text-recognition", level, "texture"); err != nil {
			t.Fatal(err)
		} else {
			decodeTexture(t, g)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if g, err := generateVisualQuestionContext(ctx, "text-recognition", "hell", "texture"); !errors.Is(err, context.Canceled) || g.image != "" {
		t.Fatal("canceled render issued an asset")
	}
}

func TestR041TextureDeterminismAndIndependentStatic(t *testing.T) {
	a, f, err := renderTexture("AC7DFQ", 41)
	if err != nil || validateTexture(f) != "" {
		t.Fatal("invalid reference", err)
	}
	b, _, err := renderTexture("AC7DFQ", 41)
	if err != nil || !bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("non-reproducible private fixture", err)
	}
	c, _, err := renderTexture("AC7DFQ", 42)
	if err != nil || bytes.Equal(a.Pix, c.Pix) {
		t.Fatal("seed variation missing", err)
	}
	still, err := textureStatic(t.Context(), "AC7DFQ", 41)
	if err != nil {
		t.Fatal(err)
	}
	for i := range textureFrames {
		if bytes.Equal(still.Pix, textureTile(a, i).Pix) {
			t.Fatal("static is a frozen noise frame")
		}
	}
	bad := f
	bad.Glyphs[2] = nil
	if validateTexture(bad) == "" {
		t.Fatal("missing glyph accepted")
	}
}
