package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"testing"
)

func decodeTexture(t *testing.T, g generated) *image.Paletted {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(g.image)
	if err != nil || g.mime != "image/png" || len(raw) > 65536 || !validTextAnswer(g.answer) || g.instruction != fogInstruction {
		t.Fatal("invalid static texture payload", err)
	}
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil || im.Bounds() != image.Rect(0, 0, 264, 96) {
		t.Fatal("not a native-size PNG", err)
	}
	for rest := raw[8:]; ; {
		if len(rest) < 12 || uint64(binary.BigEndian.Uint32(rest))+12 > uint64(len(rest)) {
			t.Fatal("invalid PNG chunk")
		}
		kind := string(rest[4:8])
		rest = rest[12+int(binary.BigEndian.Uint32(rest)):]
		if kind == "IEND" && len(rest) == 0 {
			break
		}
		if kind != "IHDR" && kind != "PLTE" && kind != "IDAT" {
			t.Fatal("unexpected data in texture PNG")
		}
	}
	pal, ok := im.(*image.Paletted)
	if !ok || len(pal.Palette) != 2 {
		t.Fatal("texture must use exactly two shared colors, no ink overlay")
	}
	r, g0, b, a := pal.Palette[0].RGBA()
	r1, g1, b1, a1 := pal.Palette[1].RGBA()
	if a != 65535 || a1 != 65535 || g0 < g1+128*257 || r+r1 != g0+g1 || b+b1 != g0+g1 {
		t.Fatal("texture pair must be opaque, contrasting and average to neutral gray")
	}
	if bytes.Count(pal.Pix, []byte{1})*2 != candidatePixels {
		t.Fatal("unequal final PNG duty cycle")
	}
	return pal
}

func TestR037TextureLive(t *testing.T) {
	g, err := generateVisualQuestion("text-recognition", "hell", "texture")
	if err != nil {
		t.Fatal(err)
	}
	decodeTexture(t, g)
	if g.renderReport.Attempts < 1 || g.renderReport.Attempts > 4 || visualVersion("texture") != "r037.1" || visualPresentation("texture") != "static" {
		t.Fatal("texture not using the bounded static renderer")
	}
	for _, level := range []string{"classic", "easy", "standard", "enhanced"} {
		if _, err := generateVisualQuestion("text-recognition", level, "texture"); !errors.Is(err, errRejected) {
			t.Fatal("texture outside hell", level, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if g, err := generateVisualQuestionContext(ctx, "text-recognition", "hell", "texture"); !errors.Is(err, context.Canceled) || g.image != "" {
		t.Fatal("canceled request issued a texture")
	}
}
