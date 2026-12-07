package main

import (
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/draw"
	"testing"
)

func TestCleanReadingAndCase(t *testing.T) {
	prototypes, e := prototypes()
	if e != nil {
		t.Fatal(e)
	}
	f, e := opentype.Parse(gomonobold.TTF)
	if e != nil {
		t.Fatal(e)
	}
	face, e := opentype.NewFace(f, &opentype.FaceOptions{Size: 49, DPI: 72, Hinting: font.HintingFull})
	if e != nil {
		t.Fatal(e)
	}
	defer face.Close()
	for _, answer := range []string{"Ag4mQ2", "bR7nD5", "xH6eK3", "Lp8wF9"} {
		im := image.NewRGBA(image.Rect(0, 0, 264, 96))
		draw.Draw(im, im.Bounds(), image.White, image.Point{}, draw.Src)
		for i, c := range answer {
			d := font.Drawer{Dst: im, Src: image.Black, Face: face, Dot: fixed.P(16+i*40, 65)}
			d.DrawString(string(c))
		}
		got, _ := recognize(im, prototypes)
		if got != answer {
			t.Fatalf("clean fixture %q decoded %q", answer, got)
		}
	}
}

func TestEmptyMaskCannotMatch(t *testing.T) {
	a := pack(make([]bool, 400), 20, 20)
	if a.Count != 0 || distance(a, a) < 1 {
		t.Fatal("empty mask accepted")
	}
}
