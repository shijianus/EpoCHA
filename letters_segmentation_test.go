package main

import (
	"bytes"
	"image/png"
	"math"
	"math/rand/v2"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSegmentationNameAndTechnique(t *testing.T) {
	h := newHandler()
	for _, path := range []string{"/", "/play/text-recognition", "/text-recognition-frame"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "二维扰字") || strings.Contains(w.Body.String(), "文本识别") {
			t.Fatalf("missing accurate name on %s", path)
		}
	}
	item := publishedTypes()[2]
	if item.Name != "二维扰字" || !strings.Contains(item.Variation, "二维") {
		t.Fatalf("technique missing from catalog: %+v", item)
	}
}

func TestSegmentationAllCharactersAndFrames(t *testing.T) {
	pool, err := fogMaskPool()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(fogAlphabet); i += 3 {
		answer := "Aa0" + (fogAlphabet[i:min(i+3, len(fogAlphabet))] + "Z9a")[:3]
		rng := rand.New(rand.NewPCG(uint64(i+1), 227))
		scene := planSegmentation(answer, pool, rng.IntN, false)
		for f := range 12 {
			frame := renderSegmentationFrame(scene, segmentationGroups[6], float64(f)*math.Pi/6)
			if err := (GlyphQualityValidator{}).Validate(frame); err != nil {
				// A rejected random layout must be recovered by the bounded generation path.
				rng2 := rand.New(rand.NewPCG(uint64(i+1), 228))
				if segmentationAtlas(answer, segmentationGroups[6], rng2.IntN) == nil {
					t.Fatalf("batch %d: %v", i, err)
				}
				break
			}
		}
	}
}

func TestSegmentationQualityRejectsPixelDamage(t *testing.T) {
	pool, err := fogMaskPool()
	if err != nil {
		t.Fatal(err)
	}
	fresh := func() *segFrame {
		rng := rand.New(rand.NewPCG(4, 8))
		scene := planSegmentation("Aa0Qm9", pool, rng.IntN, true)
		frame := renderSegmentationFrame(scene, segmentationGroups[6], 0)
		if err := (GlyphQualityValidator{}).Validate(frame); err != nil {
			t.Fatal(err)
		}
		return frame
	}
	for _, damage := range []string{"invisible", "critical", "fusion", "order", "fragments", "missing"} {
		t.Run(damage, func(t *testing.T) {
			f := fresh()
			switch damage {
			case "invisible":
				clear(f.layers[2].ink)
			case "critical":
				for i, critical := range f.layers[2].critical {
					if critical {
						f.layers[2].ink[i] = 0
					}
				}
			case "fusion":
				f.layers[2] = f.layers[1]
			case "order":
				f.layers[2], f.layers[1] = f.layers[1], f.layers[2]
			case "fragments":
				f.fragments[2] = 3
			case "missing":
				f.layers[2].core = nil
			}
			if (GlyphQualityValidator{}).Validate(f) == nil {
				t.Fatal("damaged image accepted")
			}
		})
	}
}

func TestSegmentationPairedGroupsAndBoundedFallback(t *testing.T) {
	for _, answer := range []string{"Aa0Qm9", "Il1O0a", "Z7s5B8", "PRuVn0", "CgMNq2"} {
		var previous []byte
		for _, group := range segmentationGroups {
			rng := rand.New(rand.NewPCG(83, 91))
			im := segmentationAtlas(answer, group, rng.IntN)
			if im == nil {
				t.Fatalf("group %s failed", group.name)
			}
			var buf bytes.Buffer
			if err := png.Encode(&buf, im); err != nil || buf.Len() > 65536 {
				t.Fatal("PNG contract", err, buf.Len())
			}
			if previous != nil && bytes.Equal(previous, im.Pix) {
				t.Fatalf("%s ablation is identical", group.name)
			}
			previous = append(previous[:0], im.Pix...)
		}
	}
	for _, answer := range []string{"", "ABCDEF", "Aa０123", "Aa0abcx"} {
		if segmentationAtlas(answer, segmentationGroups[6], pick) != nil {
			t.Fatal("invalid answer rendered")
		}
	}
	calls := 0
	adversarial := func(n int) int {
		calls++
		if calls > 10000 {
			t.Fatal("unbounded retry")
		}
		return n - 1
	}
	if segmentationAtlas("Aa0Qm9", segmentationGroups[6], adversarial) == nil {
		t.Fatal("bounded fallback failed")
	}
}

func TestSegmentationAblationsKeepBaseGeometry(t *testing.T) {
	pool, err := fogMaskPool()
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(717, 221))
	s := planSegmentation("Taj4ex", pool, rng.IntN, false)
	for f := range 12 {
		phase := float64(f) * math.Pi / 6
		b := renderSegmentationFrame(s, segmentationGroups[1], phase)
		for _, index := range []int{3, 4} {
			other := renderSegmentationFrame(s, segmentationGroups[index], phase)
			for i := range b.layers {
				for j := range b.layers[i].core {
					if b.layers[i].core[j] != other.layers[i].core[j] || b.layers[i].ink[j] != other.layers[i].ink[j] {
						t.Fatal("bridge/fragment ablation changed the real glyph")
					}
				}
			}
		}
	}
}

func TestSegmentationRetainsAllStrokeModes(t *testing.T) {
	pool, err := fogMaskPool()
	if err != nil {
		t.Fatal(err)
	}
	for mode := 0; mode < 5; mode++ {
		rng := rand.New(rand.NewPCG(4, 8))
		s := planSegmentation("Taj4ex", pool, rng.IntN, true)
		s.glyphs[0].mode = mode
		if segmentationSceneAtlas(s, segmentationGroups[6]) == nil {
			t.Fatalf("mode %d cannot pass the quality budget", mode)
		}
	}
}
