package main

import (
	"context"
	"errors"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"
)

const adaptiveVersion = "r034.2"

var adaptiveModes = []string{"adaptive", "adaptive-negative"}

// These are visual profiles, not measured human difficulty or security levels.
type adaptiveProfile struct{ tilt, warp, baseline, gap, motion float64 }

var adaptiveProfiles = map[string]adaptiveProfile{
	"classic":  {.025, .25, 1.2, 12, .30},
	"easy":     {.045, .55, 1.8, 11, .45},
	"standard": {.070, .85, 2.4, 10, .60},
	"enhanced": {.095, 1.15, 3.0, 9, .75},
	"hell":     {.120, 1.45, 3.6, 8, .90},
}

type adaptiveGlyph struct {
	mask                             fogMask
	bounds                           image.Rectangle
	char                             byte
	x, baseline, sx, sy, tilt, phase float64
}
type adaptiveScene struct {
	glyphs  [6]adaptiveGlyph
	profile adaptiveProfile
	mode    string
	scan    bool
	phase   float64
}
type adaptiveLayer struct {
	ink      []uint8
	critical []bool
	bounds   image.Rectangle
}
type adaptiveFrame struct {
	image      *image.Paletted
	background []uint8
	layers     [6]adaptiveLayer
}
type renderReport struct {
	Attempts int            `json:"attempts"`
	Reasons  map[string]int `json:"reasons"`
}

var adaptivePalette = color.Palette{
	color.RGBA{241, 247, 252, 255}, color.RGBA{229, 240, 248, 255}, color.RGBA{214, 232, 243, 255},
	color.RGBA{193, 219, 235, 255}, color.RGBA{167, 201, 222, 255}, color.RGBA{137, 180, 207, 255},
	color.RGBA{104, 154, 185, 255}, color.RGBA{73, 128, 164, 255}, color.RGBA{45, 100, 140, 255},
	color.RGBA{24, 75, 115, 255}, color.RGBA{20, 61, 94, 255}, color.RGBA{18, 47, 73, 255},
	color.RGBA{15, 38, 60, 255}, color.RGBA{58, 111, 134, 255}, color.RGBA{112, 170, 188, 255}, color.RGBA{251, 253, 255, 255},
}

func planAdaptive(answer, mode, level string, seed uint64) (adaptiveScene, error) {
	s := adaptiveScene{mode: mode, scan: mode == "adaptive" && level == "hell"}
	p, ok := adaptiveProfiles[level]
	if !ok || !validTextAnswer(answer) || (mode != "adaptive" && mode != "adaptive-negative") {
		return s, errRejected
	}
	s.profile = p
	pool, err := fogMaskPool()
	if err != nil {
		return s, err
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x30adab71))
	signed := func() float64 { return rng.Float64()*2 - 1 }
	s.phase = rng.Float64() * 2 * math.Pi
	var widths [6]float64
	var gaps [5]float64
	total := 0.
	for i, c := range answer {
		style := rng.IntN(2)
		if ambiguousFogChar(byte(c)) {
			style = 0
		}
		mask := pool[strings.IndexRune(fogAlphabet, c)][style]
		b := image.Rectangle{}
		found := false
		for y := 0; y < mask.sharp.Rect.Dy(); y++ {
			for x := 0; x < mask.sharp.Rect.Dx(); x++ {
				if mask.sharp.AlphaAt(x, y).A > 30 {
					if !found {
						b = image.Rect(x, y, x+1, y+1)
						found = true
					} else {
						b = b.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
		}
		scale := .96 + .035*signed()
		g := adaptiveGlyph{mask: mask, bounds: b, char: byte(c), sx: scale * (.95 + .045*signed()), sy: scale,
			baseline: 65 + p.baseline*(.65*math.Sin(float64(i)*.9+s.phase)+.35*signed()), tilt: p.tilt * signed(), phase: rng.Float64() * 2 * math.Pi}
		if mode == "adaptive-negative" {
			g.baseline = 65 + p.baseline*math.Cos(float64(i)*.65+s.phase)
			g.tilt *= .7
		}
		g.sx = min(g.sx, 38/float64(b.Dx()))
		reach := math.Max(math.Abs(float64(b.Min.Y)-mask.baseline), math.Abs(float64(b.Max.Y)-mask.baseline)) * g.sy
		envelope := math.Abs(g.tilt)*reach*g.sx + p.warp*g.sx + 1
		if mode == "adaptive" {
			envelope += p.motion*.65 + .018*reach*g.sx
		}
		s.glyphs[i] = g
		widths[i] = float64(b.Dx())*g.sx + 2*envelope
		total += widths[i]
		if i < 5 {
			gaps[i] = p.gap + 3*rng.Float64()
			total += gaps[i]
		}
	}
	// Fit the measured ink, without normalizing every character to one cell.
	fit := min(1., 238/total)
	x := (264 - total*fit) / 2
	for i := range s.glyphs {
		g := &s.glyphs[i]
		g.sx *= fit
		g.sy *= fit
		g.x = x + widths[i]*fit/2
		x += widths[i] * fit
		if i < 5 {
			x += gaps[i] * fit
		}
	}
	return s, nil
}

func renderAdaptiveFrame(s adaptiveScene, phase float64) adaptiveFrame {
	f := adaptiveFrame{image: image.NewPaletted(image.Rect(0, 0, 264, 96), adaptivePalette), background: make([]uint8, candidatePixels)}
	negative := s.mode == "adaptive-negative"
	if negative {
		for x := 0; x < 264; x++ {
			surfaceColumn(&f, x, s.phase)
		}
		copy(f.image.Pix, f.background)
	}
	for y := 0; !negative && y < 96; y++ {
		for x := 0; x < 264; x++ {
			p := y*264 + x
			t := float64(x)
			ribbon := 47 + 17*math.Sin(t/80+s.phase)
			bg := uint8(0)
			if math.Abs(float64(y)-ribbon) < 18 {
				bg = 1
			}
			if math.Abs(float64(y)-ribbon-2*math.Sin(phase+t/65)) < .8 {
				bg = 3
			}
			f.background[p] = bg
			f.image.Pix[p] = bg
		}
	}
	for i, g := range s.glyphs {
		layer := adaptiveLayer{ink: make([]uint8, candidatePixels), critical: make([]bool, candidatePixels)}
		cx := g.x
		baseline := g.baseline
		tilt := g.tilt
		warpPhase := g.phase + phase*.35
		if s.scan {
			// Integer harmonics keep the wrap continuous. Each glyph has its own phase.
			t := phase + g.phase
			cx += .65 * s.profile.motion * math.Cos(2*t)
			// Keep the visible pair away from a turning point, including at the wrap.
			drift := phase - (float64(2*i)+.5)*math.Pi/6 + .24*math.Sin(g.phase)
			if math.Cos(g.phase) < 0 {
				drift += math.Pi
			}
			baseline += 4.1*math.Sin(drift) + .35*math.Sin(2*drift+s.phase)
			tilt += .018 * math.Sin(t)
			warpPhase = g.phase + phase + .4*math.Sin(2*t)
		} else if s.mode == "adaptive" {
			cx += s.profile.motion * .65 * math.Sin(phase+g.phase)
			baseline += s.profile.motion * math.Sin(phase+g.phase)
			tilt += .018 * math.Sin(phase+g.phase)
		}
		left, right := max(0, int(cx)-31), min(264, int(cx)+32)
		found := false
		for y := 8; y < 89; y++ {
			for x := left; x < right; x++ {
				p := y*264 + x
				dx, dy := 0., 0.
				if negative {
					dx, dy = surfaceOffset(g, float64(y), f.background[p] >= 8)
				}
				yy := (float64(y)-dy-baseline)/g.sy + g.mask.baseline
				xx := (float64(x)-dx-cx)/g.sx + float64(g.bounds.Min.X+g.bounds.Max.X)/2 + (float64(y)-dy-baseline)*tilt
				xx += s.profile.warp * math.Sin((yy-g.mask.baseline)/13+warpPhase)
				alpha := sampleFogAlpha(g.mask.sharp, xx, yy)
				if alpha < .04 {
					continue
				}
				layer.ink[p] = uint8(math.Round(alpha * 255))
				nx := (xx - float64(g.bounds.Min.X)) / float64(g.bounds.Dx())
				ny := (yy - float64(g.bounds.Min.Y)) / float64(g.bounds.Dy())
				layer.critical[p] = alpha > .60 && protectedFogFeature(g.char, nx, ny)
				if alpha > .25 {
					if !found {
						layer.bounds = image.Rect(x, y, x+1, y+1)
						found = true
					} else {
						layer.bounds = layer.bounds.Union(image.Rect(x, y, x+1, y+1))
					}
				}
				ink := uint8(11)
				if negative {
					bg := f.background[p]
					if bg >= 8 {
						ink = 15
						if bg >= 10 {
							ink = uint8((x/12 + y/7 + i) % 3)
						}
					} else if bg >= 3 {
						ink = 12
					} else {
						ink = 9 + uint8((x/11+y/8+i)%4)
					}
					alpha = min(1., alpha*1.12)
				}
				if s.mode == "adaptive" && math.Abs(float64(y)-(47+17*math.Sin(float64(x)/80+s.phase)+2*math.Sin(phase+float64(x)/65))) < 1.0 {
					ink = 9
				}
				bg := adaptivePalette[f.background[p]].(color.RGBA)
				fg := adaptivePalette[ink].(color.RGBA)
				f.image.Pix[p] = uint8(adaptivePalette.Index(candidateBlend(bg, fg, alpha)))
			}
		}
		f.layers[i] = layer
	}
	return f
}

func adaptiveContrast(a, b color.Color) float64 {
	luminance := func(c color.Color) float64 {
		r, g, b, _ := c.RGBA()
		linear := func(v uint32) float64 {
			x := float64(v) / 65535
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		return .2126*linear(r) + .7152*linear(g) + .0722*linear(b)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

var adaptiveContrastTable = func() [16][16]float64 {
	var out [16][16]float64
	for i := range out {
		for j := range out[i] {
			out[i][j] = adaptiveContrast(adaptivePalette[i], adaptivePalette[j])
		}
	}
	return out
}()

func validateAdaptive(f adaptiveFrame) string {
	if f.image == nil || f.image.Bounds() != image.Rect(0, 0, 264, 96) || len(f.background) != candidatePixels {
		return "geometry"
	}
	previous := 0
	for _, l := range f.layers {
		if len(l.ink) != candidatePixels || len(l.critical) != candidatePixels {
			return "missing-glyph"
		}
		if l.bounds.Min.X < 5 || l.bounds.Max.X > 259 || l.bounds.Min.Y < 6 || l.bounds.Max.Y > 90 {
			return "clipping"
		}
		if l.bounds.Min.X < previous+2 {
			return "reading-order"
		}
		previous = l.bounds.Max.X
		n, visible, critical, kept := 0, 0, 0, 0
		// Use the actual quantized pixel, including any later composition.
		for p, a := range l.ink {
			if l.critical[p] {
				critical++
				if a > 140 {
					kept++
				}
			}
			if a < 180 {
				continue
			}
			n++
			if adaptiveContrastTable[f.image.Pix[p]][f.background[p]] >= 4.5 {
				visible++
			}
		}
		if n < 90 {
			return "support"
		}
		if critical < 3 || kept*100 < critical*98 {
			return "critical-structure"
		}
		if visible*100 < n*88 {
			return "contrast"
		}
		// Independent display sampling at 220 CSS pixels wide, including thin stems.
		support := 0
		for y := 0; y < 80; y++ {
			for x := 0; x < 220; x++ {
				p := min(95, y*96/80)*264 + min(263, x*264/220)
				if l.ink[p] >= 128 {
					support++
				}
			}
		}
		if support < 55 || l.bounds.Dy() < 19 || l.bounds.Dx() < 5 || l.bounds.Dx() > 43 {
			return "display-support"
		}
	}
	return ""
}

func adaptiveAtlas(ctx context.Context, answer, mode, level string, seed uint64) (*image.Paletted, renderReport, error) {
	report := renderReport{Reasons: map[string]int{}}
	frames := 12
	if mode == "adaptive-negative" {
		frames = 1
	}
	for attempt := 0; attempt < 4; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		report.Attempts++
		s, err := planAdaptive(answer, mode, level, seed+uint64(attempt)*0x9e3779b97f4a7c15)
		if err != nil {
			return nil, report, err
		}
		w, h := 264, 96
		if frames == 12 {
			w, h = 1056, 288
		}
		atlas := image.NewPaletted(image.Rect(0, 0, w, h), adaptivePalette)
		reason := ""
		for frame := 0; frame < frames; frame++ {
			if err := ctx.Err(); err != nil {
				return nil, report, err
			}
			phase := float64(frame) * 2 * math.Pi / 12
			f := renderAdaptiveFrame(s, phase)
			reason = validateAdaptive(f)
			if reason == "" && mode == "adaptive-negative" {
				reason = validateSurface(f)
			}
			if reason != "" {
				break
			}
			if s.scan {
				if reason = coldScanSlice(f, frame, phase, s.phase); reason != "" {
					break
				}
			}
			ox, oy := frame%4*264, frame/4*96
			for y := 0; y < 96; y++ {
				copy(atlas.Pix[(oy+y)*atlas.Stride+ox:], f.image.Pix[y*264:(y+1)*264])
			}
		}
		if reason == "" {
			return atlas, report, nil
		}
		report.Reasons[reason]++
	}
	return nil, report, errors.New("visual quality rejected")
}
