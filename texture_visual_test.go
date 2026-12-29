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
	if !ok || len(pal.Palette) != 32 {
		t.Fatal("texture needs 16 balanced contrast pairs")
	}
	for i := 0; i < len(pal.Palette); i += 2 {
		r, green, b, a := pal.Palette[i].RGBA()
		r1, green1, b1, a1 := pal.Palette[i+1].RGBA()
		if a != 65535 || a1 != 65535 || green <= green1 || r+r1 != 348*257 || green+green1 != 348*257 || b+b1 != 348*257 {
			t.Fatal("texture pair must be opaque and average to neutral gray")
		}
	}
	ink := 0
	for _, index := range pal.Pix {
		ink += int(index & 1)
	}
	if ink*2 != candidatePixels {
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
	if g.renderReport.Attempts < 1 || g.renderReport.Attempts > 4 || visualVersion("texture") != "r037.5" || visualPresentation("texture") != "static" {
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

func TestR037TextureSharedCarrier(t *testing.T) {
	var previous []byte
	for seed := range uint64(4) {
		_, a, err := renderTexture("Za7Df0", seed)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(previous, a.Background.Pix) {
			t.Fatal("carrier repeated across seeds")
		}
		previous = a.Background.Pix
		_, b, err := renderTexture("Ii1ljI", seed)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a.Background.Pix, b.Background.Pix) || bytes.Equal(a.Image.Pix, b.Image.Pix) {
			t.Fatal("changing the glyphs must change only the phase selection, not the carrier")
		}
		for y := 0; y < frameHeight; y += 2 {
			for x := 0; x < frameWidth; x += 2 {
				shift := a.Image.RGBAAt(x, y) != a.Background.RGBAAt(x, y)
				for dy := range 2 {
					for dx := range 2 {
						if (a.Image.RGBAAt(x+dx, y+dy) != a.Background.RGBAAt(x+dx, y+dy)) != shift {
							t.Fatal("partial phase change at a seam")
						}
					}
				}
			}
		}
	}
}

func TestR037TextureSpacing(t *testing.T) {
	layouts := make(map[[letterCount - 1]int]bool)
	minGap := frameWidth
	for seed := range uint64(64) {
		_, f, err := renderTexture("Za7Df0", seed)
		if err != nil {
			t.Fatal(err)
		}
		last := 0
		var layout [letterCount - 1]int
		for i, glyph := range f.Glyphs {
			left, right := frameWidth, -1
			for p, a := range glyph {
				if a != 0 {
					left, right = min(left, p%frameWidth), max(right, p%frameWidth)
				}
			}
			if right < left {
				t.Fatal("empty glyph")
			}
			// A straddling cell may extend the stroke by one pixel on either side.
			if i > 0 {
				layout[i-1] = left&^1 - last
				minGap = min(minGap, layout[i-1])
			}
			last = (right | 1) + 1
		}
		layouts[layout] = true
	}
	t.Logf("64 frames, %d gap layouts, minimum clear gap %d px", len(layouts), minGap)
	if len(layouts) < 5 || minGap < 4 {
		t.Fatal("glyphs touch or lost spacing variation")
	}
}

// Pixel centers at 220×80 map to (12*i+1)/10 in the native raster. Measure
// the interpolated red-channel change, not just how many source pixels survive.
func textureSmallSupport(f candidateFrame) int {
	var support [letterCount]int
	for y := range 80 {
		for x := range 220 {
			u, v := 12*x+1, 12*y+1
			p := (v+5)/10*frameWidth + (u+5)/10
			owner := -1
			for i, glyph := range f.Glyphs {
				if glyph[p] != 0 {
					if owner != -1 {
						owner = -1
						break
					}
					owner = i
				}
			}
			if owner < 0 {
				continue
			}
			delta := 0
			for dy, wy := range [2]int{10 - v%10, v % 10} {
				for dx, wx := range [2]int{10 - u%10, u % 10} {
					x0, y0 := u/10+dx, v/10+dy
					delta += wx * wy * (int(f.Image.RGBAAt(x0, y0).R) - int(f.Background.RGBAAt(x0, y0).R))
				}
			}
			if delta >= 4000 || delta <= -4000 {
				support[owner]++
			}
		}
	}
	least := support[0]
	for _, n := range support {
		least = min(least, n)
	}
	return least
}

func TestR037TextureRejectsPhaseOnly(t *testing.T) {
	_, f, err := renderTexture("Ii1ljI", 17)
	if err != nil || validateTexture(f) != "" {
		t.Fatal("missing reference frame", err)
	}
	// A pure inversion of a medium-contrast carrier passes the generic
	// pixel-difference guard. It still has no local contrast gain.
	for p, a := range f.Glyphs[2] {
		if a != 0 {
			x, y := p%frameWidth, p/frameWidth
			c := f.Background.RGBAAt(x, y)
			v := uint8(174 - 20)
			if c.G > 174 {
				v = 174 + 20
			}
			c.R, c.G, c.B = v, v, v
			f.Background.SetRGBA(x, y, c)
			v = uint8(348 - int(v))
			c.R, c.G, c.B = v, v, v
			f.Image.SetRGBA(x, y, c)
		}
	}
	if got := validateTexture(f); got != "texture-contrast" {
		t.Fatalf("weak stroke not caught by the contrast guard: %q", got)
	}
}

func TestR037TexturePhaseAndGeometry(t *testing.T) {
	for i, answer := range []string{"O0oI1l", "Ww9WMW", "Ii1ljI", "g9Qypj", "Za7Df0"} {
		var previous []byte
		for seed := range uint64(10) {
			atlas, report, err := textureAtlas(t.Context(), answer, "hell", seed)
			if err != nil || bytes.Equal(previous, atlas.Pix) {
				t.Fatalf("group %d: missing seed variation: %v (%+v)", i, err, report)
			}
			previous = atlas.Pix
			_, f, err := renderTexture(answer, seed+uint64(report.Attempts-1)*0x9e3779b97f4a7c15)
			if err != nil || validateTexture(f) != "" {
				t.Fatal("invalid accepted texture frame", err)
			}
			if n := textureSmallSupport(f); n < 55 {
				t.Fatalf("group %d seed %d: only %d independent pixels after resampling", i, seed, n)
			}
			inside := textureCoverage(f)
			boundary, missing := 0, 0
			for p, index := range atlas.Pix {
				x, y := p%frameWidth, p/frameWidth
				bg := f.Background.RGBAAt(x, y)
				if atlas.Palette[index] != f.Image.RGBAAt(x, y) {
					t.Fatal("pixel guard differs from PNG raster")
				}
				// Only a mixed cell can change phase across the original outline.
				edge := false
				if x > 0 && y > 0 && x+1 < frameWidth && y+1 < frameHeight {
					for dy := -1; dy <= 1; dy++ {
						for dx := -1; dx <= 1; dx++ {
							edge = edge || inside[p] != inside[p+dy*frameWidth+dx]
						}
					}
				}
				if edge && inside[p] {
					boundary++
					if atlas.Palette[index] == bg {
						missing++
					}
				}
				if !edge && (atlas.Palette[index] != bg) != inside[p] {
					t.Fatal("phase changed outside the edge band")
				}
			}
			if boundary == 0 || missing*100 < 15*boundary || missing*100 > 20*boundary {
				t.Errorf("group %d seed %d: %d/%d inner edge pixels fused with background, want 15–20%%", i, seed, missing, boundary)
			}
			bad := f
			bad.Image = f.Background
			if validateTexture(bad) == "" {
				t.Fatal("background alone counted as a glyph")
			}
			bad = f
			bad.Glyphs[2] = bad.Glyphs[1]
			if validateTexture(bad) == "" {
				t.Fatal("fused glyphs accepted")
			}
		}
	}
}
