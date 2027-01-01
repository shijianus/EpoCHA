package main

import (
	"math"
	"testing"
)

func TestR042CoherenceConfiguration(t *testing.T) {
	if textureFPS != 30 || textureGrain != 2 {
		t.Fatal("physical cadence or sharp grain changed")
	}
	for level, p := range textureProfiles {
		if p.Refresh < .10 || p.Refresh > .14 {
			t.Errorf("%s refresh %.4f outside 10–14%%", level, p.Refresh)
		}
		life := 1000 / (textureFPS * p.Refresh)
		if life < 200 || life > 280 || math.IsNaN(life) {
			t.Errorf("%s redraw interval %.2fms", level, life)
		}
	}
}
