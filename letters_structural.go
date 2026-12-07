package main

import (
	"image"
	"image/color"
	"math"
)

const (
	structuralMinContrast  = 32
	structuralMargin       = 3
	structuralOcclusionMax = .12
)

var structuralPalette = func() color.Palette {
	palette := make(color.Palette, 16)
	for i := range palette {
		shade := uint8(61 + i*11)
		palette[i] = color.RGBA{shade - 9, shade, shade + 14, 255}
	}
	return palette
}()

var structuralProfile = fogProfile{
	rotation: .32, offset: 5, jitter: 5, warp: 3.0,
	modeWeights: [5]int{21, 23, 14, 23, 19},
}

func planStructuralFog(answer string, pool [len(fogAlphabet)][]fogMask, sample func(int) int, reserve bool) fogScene {
	profile := structuralProfile
	if reserve {
		profile.rotation, profile.offset, profile.jitter, profile.warp = .19, 4, 3, 2.1
	}
	// Preserve the familiar terminals in the print set for case and digit distinctions.
	for i := range pool {
		pool[i] = pool[i][:3]
	}
	scene := planFog(answer, profile, pool, sample)
	for i := range scene.glyphs {
		g := &scene.glyphs[i]
		g.sx *= .88
		g.ink += 58
	}
	return scene
}

func structuralFogAtlas(scene fogScene) *image.Paletted {
	atlas := image.NewPaletted(image.Rect(0, 0, frameWidth*frameColumns, frameHeight*frameRows), structuralPalette)
	for frame := range frameColumns * frameRows {
		phase := 2 * math.Pi * float64(frame) / (frameColumns * frameRows)
		origin := image.Pt(frame%frameColumns*frameWidth, frame/frameColumns*frameHeight)
		tile := atlas.SubImage(image.Rect(0, 0, frameWidth, frameHeight).Add(origin)).(*image.Paletted)
		if !renderStructuralFrame(tile, scene, phase) {
			return nil
		}
	}
	return atlas
}

func structuralFields(scene fogScene, phase float64, paper, veil *[frameWidth * frameHeight]float32) {
	var backdrop, upper, lower, seam [frameWidth]float64
	for x := range backdrop {
		u := float64(x)
		backdrop[x] = 42 + 20*math.Sin(u/43+scene.drift-phase) + 9*math.Sin(u/23+scene.phase+phase)
		upper[x] = 36 + 14*math.Sin(u/44+scene.phase+phase) + 5*math.Sin(u/16+scene.drift-phase)
		lower[x] = 61 + 12*math.Sin(u/49+scene.drift-phase) + 7*math.Cos(u/21+scene.phase+2*phase)
		seam[x] = upper[x] - 11 + 3*math.Cos(u/34+scene.drift+phase)
	}
	for y := range frameHeight {
		for x := range frameWidth {
			i := y*frameWidth + x
			v, u := float64(y), float64(x)
			cloud := 11 * math.Cos((u+.61*v)/61+scene.phase-phase)
			broad := 27 * fogFalloff(v-backdrop[x], 25)
			ribbon := fogFalloff(v-upper[x], 8)
			cross := .77 * fogFalloff(v-lower[x], 7)
			fibre := fogFalloff(v-seam[x], 2.8)
			paper[i] = float32(194 + cloud - broad + 36*max(ribbon, cross) - 17*fibre)
			veil[i] = float32(max(ribbon, cross))
		}
	}

}

func renderStructuralFrame(tile *image.Paletted, scene fogScene, phase float64) bool {
	var paper, veil, ink [frameWidth * frameHeight]float32
	structuralFields(scene, phase, &paper, &veil)
	for _, glyph := range scene.glyphs {
		if !paintStructuralGlyph(&ink, &veil, glyph, phase) {
			return false
		}
	}
	for y := range frameHeight {
		row := tile.PixOffset(tile.Rect.Min.X, tile.Rect.Min.Y+y)
		for x := range frameWidth {
			i := y*frameWidth + x
			tone := float64(paper[i] - ink[i])
			tile.Pix[row+x] = uint8(min(15, max(0, int(math.Round((tone-61)/11)))))
		}
	}
	return true
}

type structuralPixel struct {
	index      int
	alpha, fog float64
	core       bool
}

func paintStructuralGlyph(ink, veil *[frameWidth * frameHeight]float32, g fogGlyph, phase float64) bool {
	return paintStructuralControl(ink, veil, g, phase, false, nil, 0)
}

func paintStructuralControl(ink, veil *[frameWidth * frameHeight]float32, g fogGlyph, phase float64, clearEdges bool, layer *segLayer, char byte) bool {
	wave := phase + g.phase
	bounds := g.mask.sharp.Bounds()
	mx, my := float64(bounds.Dx()-1)/2, float64(bounds.Dy()-1)/2
	cx := g.x + 1.2*math.Sin(wave)
	cy := g.baseline + (my-g.mask.baseline)*g.sy + 1.8*math.Cos(wave)
	sin, cos := math.Sincos(g.tilt + .042*math.Sin(wave))
	radius := int(math.Ceil(math.Hypot(mx*g.sx, my*g.sy))) + 9
	var pixels [frameWidth * 16]structuralPixel
	count, coreCount := 0, 0
	var fogCounts [11]int
	for y := int(cy) - radius; y <= int(cy)+radius; y++ {
		dy := float64(y) - cy
		bend := g.warp * math.Sin(dy/11+wave)
		for x := int(cx) - radius; x <= int(cx)+radius; x++ {
			dx := float64(x) - cx
			u := (cos*dx+sin*dy-.57*g.shear*dy-bend)/g.sx + mx
			v := (cos*dy-sin*dx+1.75*math.Sin(dx/11+wave+.055*dy))/g.sy + my
			sharp := sampleFogAlpha(g.mask.sharp, u, v)
			soft := sampleFogAlpha(g.mask.soft, u, v)
			if max(sharp, soft) < .025 {
				continue
			}
			core := sharp >= .54
			if x < structuralMargin || x >= frameWidth-structuralMargin || y < structuralMargin || y >= frameHeight-structuralMargin {
				if core {
					return false
				}
				continue
			}
			i := y*frameWidth + x
			fog := float64(veil[i])
			// Protect joins near the middle and keep terminals visible at both ends.
			if math.Abs(v-my) < 3.2 || v < 8 || v > float64(bounds.Dy()-9) {
				fog *= .34
			}
			alpha := structuralStroke(g, u, v, sharp, soft, wave, fog)
			if clearEdges {
				alpha = (alpha - .38*fog*soft) / (1 - .38*fog)
			}
			if layer != nil {
				layer.core[i] = core
				layer.critical[i] = core && protectedFogFeature(char, (u-5)/float64(max(1, bounds.Dx()-10)), (v-5)/float64(max(1, bounds.Dy()-10)))
			}
			if count == len(pixels) {
				return false
			}
			pixels[count] = structuralPixel{i, alpha, fog, core}
			count++
			if core {
				coreCount++
				fogCounts[int(10*fog)]++
			}
		}
	}
	budget := int(float64(coreCount) * structuralOcclusionMax)
	cutoff := 10
	for cutoff > 5 && fogCounts[cutoff] <= budget {
		budget -= fogCounts[cutoff]
		cutoff--
	}
	visible, overlaps := 0, 0
	for _, p := range pixels[:count] {
		wash := .36 * p.fog
		if p.fog < 1 && g.mode != fogBroken {
			wash *= .84
		}
		if int(10*p.fog) > cutoff {
			wash += .45 * (p.fog - .50) * 2
		}
		depth := p.alpha * g.ink * (1 - wash)
		if layer != nil {
			layer.ink[p.index] = float32(depth)
		}
		if p.core && depth >= structuralMinContrast {
			visible++
			if ink[p.index] >= structuralMinContrast {
				overlaps++
			}
		}
		ink[p.index] = max(ink[p.index], float32(depth))
	}
	return coreCount >= 54 && visible*4 >= coreCount*3 && overlaps*12 <= coreCount
}

func structuralStroke(g fogGlyph, u, v, sharp, soft, wave, fog float64) float64 {
	variation := math.Sin(u/7 + .12*v + wave)
	width := max(0, variation) * .49
	alpha := sharp + width*(math.Max(sharp, soft)-sharp) + min(0, variation)*.23*(sharp-soft)
	switch g.mode {
	case fogOutline:
		edge := max(0, soft-.63*sharp)
		alpha = max(.43*sharp, min(1, 2.1*edge))
	case fogDouble:
		echo := sampleFogAlpha(g.mask.soft, u-1.45, v+.85)
		alpha = min(1, .81*alpha+.24*echo)
	case fogPartial:
		alpha = max(.53*sharp, alpha*(.72+.28*fogFalloff(v-g.mask.baseline*.54, 11)))
	}
	return alpha + .38*fog*(soft-alpha)
}
