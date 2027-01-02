package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"testing"
)

func decodeTexture(t *testing.T, g generated) *image.Paletted {
	t.Helper()
	if g.mime != textureBitsetMIME || len(g.textureBits) != 60*textureFrameBytes || g.image != "" || len(g.textureImages) != 0 || !validTextureAnswer(g.answer) {
		t.Fatal("invalid Texture bitset")
	}
	pal := image.NewPaletted(image.Rect(0, 0, frameWidth*textureColumns, frameHeight*textureRows), textureLivePalette)
	for frame := 0; frame < 60; frame++ {
		tile := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), textureLivePalette)
		for y := 0; y < frameHeight; y++ {
			for x := 0; x < frameWidth; x++ {
				bit := (y/2)*textureNoiseWidth + x/2
				tile.SetColorIndex(x, y, (g.textureBits[frame*textureFrameBytes+bit/8]>>uint(7-bit%8))&1)
			}
		}
		texturePutTile(pal, tile, frame)
	}

	return pal
}

func TestR041TextureLive(t *testing.T) {
	g, err := generateVisualQuestion("text-recognition", "hell", "texture")
	if err != nil {
		t.Fatal(err)
	}
	decodeTexture(t, g)
	if g.instruction != textureInstruction || visualVersion("texture") != textureVersion || visualPresentation("texture") != "animated" {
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
