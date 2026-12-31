package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestR037TextureQuietPaper(t *testing.T) {
	for seed := range uint64(16) {
		_, f, err := renderTexture("AC7DFG", seed)
		if err != nil || !textureCellRaster(f) {
			t.Fatal("carrier must use the same two gray values and 4x4 cells", err)
		}
		for p := range candidatePixels {
			x, y := p%frameWidth, p/frameWidth
			for _, c := range []color.RGBA{f.Background.RGBAAt(x, y), f.Image.RGBAAt(x, y)} {
				if c.R != c.G || c.G != c.B || c.A != 255 || (c.G != textureDark && c.G != textureLight) {
					t.Fatal("unequal carrier or glyph contrast")
				}
			}
		}
	}
}

func TestR037TextureTypeSize(t *testing.T) {
	for _, char := range textureAlphabet {
		answer := strings.Repeat(string(char), letterCount)
		atlas, report, err := textureAtlas(t.Context(), answer, "hell", 3750)
		if err != nil || atlas == nil || report.Attempts < 1 || report.Attempts > 4 {
			t.Fatalf("synthetic %c: %v (%+v)", char, err, report)
		}
		_, f, err := renderTexture(answer, 3750+uint64(report.Attempts-1)*0x9e3779b97f4a7c15)
		if err != nil || validateTexture(f) != "" {
			t.Fatal("accepted geometry cannot be replayed", err)
		}
		for _, glyph := range f.Glyphs {
			var box image.Rectangle
			for p, a := range glyph {
				if a != 0 {
					box = box.Union(image.Rect(p%frameWidth, p/frameWidth, p%frameWidth+1, p/frameWidth+1))
				}
			}
			if box.Dy() < 40 || box.Dy() > 84 || !box.In(image.Rect(4, 4, 260, 92)) {
				t.Fatalf("synthetic %c: unsupported glyph bounds %v", char, box)
			}
		}
	}
}

func TestR037TextureSmallContrastGuard(t *testing.T) {
	_, f, err := renderTexture("AC7DFG", 3700)
	if err != nil || validateTexture(f) != "" {
		t.Fatal("missing reference frame", err)
	}
	bad := f
	bad.Image = image.NewRGBA(f.Image.Bounds())
	copy(bad.Image.Pix, f.Image.Pix)
	for p, a := range f.Glyphs[2] {
		if a != 0 {
			x, y := p%frameWidth, p/frameWidth
			bad.Image.SetRGBA(x, y, f.Background.RGBAAt(x, y))
		}
	}
	if validateTexture(bad) == "" {
		t.Fatal("erased glyph passed the native and resampled support guards")
	}
}

// Export only a fixed synthetic sample. Both tones always change together.
func TestR037TextureContrastSheet(t *testing.T) {
	atlas, _, err := textureAtlas(t.Context(), "AC7DFG", "hell", 3750)
	if err != nil {
		t.Fatal(err)
	}
	dir := os.Getenv("EPOCHA_R037_SHEET_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	file, err := os.OpenFile(filepath.Join(dir, "texture-contrast.png"), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, atlas)
	if closeErr := file.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
}

func TestR037TextureVisibleContrast(t *testing.T) {
	for i, char := range textureAlphabet {
		answer := []byte("AC7DFG")
		answer[i%letterCount] = byte(char)
		seed := uint64(3700 + i)
		atlas, report, err := textureAtlas(t.Context(), string(answer), "hell", seed)
		if err != nil {
			t.Fatal(err)
		}
		_, f, err := renderTexture(string(answer), seed+uint64(report.Attempts-1)*0x9e3779b97f4a7c15)
		if err != nil || atlas == nil {
			t.Fatal(err)
		}
		for _, glyph := range f.Glyphs {
			var box image.Rectangle
			for p, a := range glyph {
				if a != 0 {
					box = box.Union(image.Rect(p%frameWidth, p/frameWidth, p%frameWidth+1, p/frameWidth+1))
				}
			}
			if !textureSmallPhaseSupport(f, glyph, box) {
				t.Fatal("missing 220x80 phase support")
			}
		}
	}
}
