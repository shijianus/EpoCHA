package main

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"strings"
	"testing"
)

func TestGeneratedAssetsVaryAndStayBounded(t *testing.T) {
	for _, item := range catalog() {
		if item.Interaction != "choices" {
			continue
		}
		t.Run(item.ID, func(t *testing.T) {
			seen := map[string]bool{}
			for i := 0; i < 24; i++ {
				g, err := generate(item.ID, "enhanced")
				if err != nil {
					t.Fatal(err)
				}
				if seen[g.image] {
					t.Fatal("repeated asset")
				}
				seen[g.image] = true
				b, err := base64.StdEncoding.DecodeString(g.image)
				if err != nil || len(b) > 65536 {
					t.Fatal("asset budget")
				}
				im, err := png.Decode(bytes.NewReader(b))
				if err != nil || im.Bounds().Dx() != 480 || im.Bounds().Dy() != 760 {
					t.Fatal("image dimensions")
				}
				a := strings.Split(g.answer, ",")
				if len(a) != 4 {
					t.Fatal("answer rows")
				}
				for _, v := range a {
					if len(v) != 1 || v[0] < '0' || v[0] > '5' {
						t.Fatal("choice range")
					}
				}
			}
		})
	}
}
