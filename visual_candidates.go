package main

// R028 rendering and pixel guards, extracted without changing their algorithms.
import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"
)

var candidateModes = []string{"negative", "deconstructed", "contour", "fragmented", "gestalt", "texture"}
var candidateLevels = []string{"classic", "easy", "standard", "enhanced", "hell"}

const candidatePixels = 264 * 96

var candidatePaper = color.RGBA{246, 245, 239, 255}
var candidateInk = color.RGBA{25, 49, 65, 255}
var candidateAccent = color.RGBA{151, 66, 44, 255}

type candidateFrame struct {
	Image         *image.RGBA
	Glyphs        [6][]uint8 // effective post-composition per-glyph signal, never exported
	Mode          string
	FeatureRatio  float64
	RemovedRatio  float64
	Background    *image.RGBA
	TextureDecoys []uint8
}

func candidateBlend(a, b color.RGBA, t float64) color.RGBA {
	t = max(0., min(1., t))
	f := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t + .5) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

func candidateMorph(mask []uint8, x, y, r int, dilate bool) uint8 {
	v := uint8(255)
	if dilate {
		v = 0
	}
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy > r*r+1 {
				continue
			}
			a := uint8(0)
			if x+dx >= 0 && x+dx < 264 && y+dy >= 0 && y+dy < 96 {
				a = mask[(y+dy)*264+x+dx]
			}
			if dilate {
				v = max(v, a)
			} else {
				v = min(v, a)
			}
		}
	}
	return v
}

func candidateRender(answer, mode string, level int, seed uint64) (candidateFrame, error) {
	f := candidateFrame{Mode: mode}
	if !validTextAnswer(answer) || level < 0 || level >= 5 {
		return f, errors.New("invalid candidate input")
	}
	valid := false
	for _, m := range candidateModes {
		valid = valid || m == mode
	}
	if !valid {
		return f, errors.New("invalid candidate mode")
	}
	pool, e := fogMaskPool()
	if e != nil {
		return f, e
	}
	rng := rand.New(rand.NewPCG(seed, seed^0xadc9125))
	var base [6][]uint8
	phase := rng.Float64() * math.Pi * 2
	for i, c := range answer {
		// Shared base geometry across the six systems. Natural case height and
		// descenders come directly from the same approved Go Mono / Bold fonts.
		style := rng.IntN(2)
		if ambiguousFogChar(byte(c)) {
			style = 0
		}
		mask := pool[strings.IndexRune(fogAlphabet, c)][style]
		base[i] = make([]uint8, candidatePixels)
		f.Glyphs[i] = make([]uint8, candidatePixels)
		scale := .86 + .06*rng.Float64()
		center := 32. + 40*float64(i) + (rng.Float64()-.5)*2
		baseline := 65. + (rng.Float64()-.5)*3
		tilt := (rng.Float64() - .5) * (.025 + .012*float64(level))
		for y := 8; y < 88; y++ {
			for x := 8; x < 256; x++ {
				yy := (float64(y)-baseline)/scale + mask.baseline
				xx := (float64(x)-center)/scale + float64(mask.sharp.Rect.Dx())/2 + (float64(y)-baseline)*tilt
				sx, sy := int(math.Round(xx)), int(math.Round(yy))
				base[i][y*264+x] = mask.sharp.AlphaAt(sx, sy).A
			}
		}
	}
	f.Image = image.NewRGBA(image.Rect(0, 0, 264, 96))
	field := func(x, y int) bool { return int((float64(x)+.64*float64(y)+phase*13)/float64(57-level*3))%2 == 0 }
	hatch := func(x, y, spacing int, reverse bool) bool {
		v := x + y
		if reverse {
			v = x - y + 192
		}
		return v%spacing == 0
	}
	bandCenter := 44 + int(phase*2)
	bandHeight := 7 + level*2
	for y := 0; y < 96; y++ {
		for x := 0; x < 264; x++ {
			bg := candidatePaper
			if mode == "negative" && y >= 13 && y <= 81 && x >= 9 && x <= 254 && field(x, y) {
				bg = candidateInk
			}
			if mode == "texture" && x >= 9 && x <= 254 && y >= 13 && y <= 81 {
				if hatch(x, y, 5, false) {
					bg = color.RGBA{169, 181, 179, 255}
				}
			}
			f.Image.SetRGBA(x, y, bg)
		}
	}
	f.Background = image.NewRGBA(f.Image.Bounds())
	copy(f.Background.Pix, f.Image.Pix)
	total, feature, removed := 0, 0, 0
	for i, m := range base {
		for y := 6; y < 90; y++ {
			for x := 6; x < 258; x++ {
				p := y*264 + x
				a := m[p]
				out := a
				ink := candidateInk
				if a > 127 {
					total++
				}
				switch mode {
				case "negative":
					if field(x, y) {
						ink = candidatePaper
						if a > 127 {
							feature++
						}
					}
				case "deconstructed":
					// Two diagonal seams divide the glyph into translated material pieces.
					cut1 := 38. + .15*float64(x-(32+40*i))
					cut2 := 55. - .12*float64(x-(32+40*i))
					dx, dy := -(2 + level/2), -1
					if float64(y) > cut1 {
						dx, dy = 2+level/2, 0
						ink = candidateAccent
					}
					if float64(y) > cut2 {
						dx, dy = -1, 1
						ink = candidateInk
					}
					sx, sy := x-dx, y-dy
					out = 0
					if sx >= 0 && sx < 264 && sy >= 0 && sy < 96 {
						out = m[sy*264+sx]
					}
					if math.Abs(float64(y)-cut1) < .75 || math.Abs(float64(y)-cut2) < .75 {
						out = 0
					}
					if a > 127 && out != a {
						feature++
					}
				case "contour":
					// Hollow body, a separated inner edge and thin displaced contour echo.
					outer := candidateMorph(m, x, y, 1, true)
					inner := candidateMorph(m, x, y, 1+level/3, false)
					out = outer - inner
					if a > 127 && inner > 127 {
						feature++
					}
					if out < 30 && x >= 3 && y >= 2 {
						echo := candidateMorph(m, x-3, y-2, 1, true) - candidateMorph(m, x-3, y-2, 1, false)
						out = echo / 2
						ink = color.RGBA{104, 131, 139, 255}
					}
				case "fragmented":
					// Spatial positions stay intact. Multiple narrow gaps split strokes.
					gap := .75 + .22*float64(level)
					b1 := 34. + 1.3*math.Sin(float64(x)*.06+phase)
					b2 := 49. + 1.7*math.Sin(float64(x)*.04+phase)
					b3 := 62. + .045*float64(x-132)
					if math.Abs(float64(y)-b1) < gap || math.Abs(float64(y)-b2) < gap || math.Abs(float64(y)-b3) < gap {
						out = 0
						if a > 127 {
							feature++
							removed++
						}
					}
				case "gestalt":
					// One explicit continuous occluder, with continuation on either side.
					center := float64(bandCenter) + .018*float64(x-132)
					if math.Abs(float64(y)-center) < float64(bandHeight)/2 {
						out = 0
						if a > 127 {
							feature++
							removed++
						}
					}
				case "texture":
					// The letters are a directional material field, not a solid silhouette.
					if !hatch(x, y, 3+level/2, true) {
						out = uint8(float64(a) * .10)
						if a > 127 {
							feature++
						}
					}
				}
				if out == 0 {
					continue
				}
				bg := f.Image.RGBAAt(x, y)
				f.Image.SetRGBA(x, y, candidateBlend(bg, ink, float64(out)/255))
				f.Glyphs[i][p] = out
			}
		}
	}
	if mode == "gestalt" {
		for y := 15; y < 81; y++ {
			for x := 9; x <= 254; x++ {
				d := math.Abs(float64(y) - (float64(bandCenter) + .018*float64(x-132)))
				if d < float64(bandHeight)/2 {
					c := color.RGBA{220, 228, 226, 255}
					if d > float64(bandHeight)/2-1 {
						c = color.RGBA{172, 191, 193, 255}
					}
					f.Image.SetRGBA(x, y, c)
				}
			}
		}
	}
	if total == 0 {
		return f, errors.New("empty glyphs")
	}
	f.FeatureRatio = float64(feature) / float64(total)
	f.RemovedRatio = float64(removed) / float64(total)
	return f, nil
}

func candidateValidate(f candidateFrame) error {
	if f.Image == nil || f.Image.Bounds() != image.Rect(0, 0, 264, 96) {
		return errors.New("geometry")
	}
	minimum := map[string]float64{"negative": .20, "deconstructed": .15, "contour": .18, "fragmented": .06, "gestalt": .06, "texture": .25}
	limit, ok := minimum[f.Mode]
	if !ok || f.FeatureRatio < limit {
		return errors.New("mode signature absent")
	}
	previous := 0
	for i, g := range f.Glyphs {
		if len(g) != candidatePixels {
			return errors.New("missing glyph")
		}
		n, visible, minx, maxx, miny, maxy := 0, 0, 264, 0, 96, 0
		if f.Background == nil {
			return errors.New("missing background")
		}
		for p, a := range g {
			if a < 45 {
				continue
			}
			x, y := p%264, p/264
			n++
			minx = min(minx, x)
			maxx = max(maxx, x)
			miny = min(miny, y)
			maxy = max(maxy, y)
			a, b := f.Image.RGBAAt(x, y), f.Background.RGBAAt(x, y)
			delta := math.Abs(float64(a.R)-float64(b.R)) + math.Abs(float64(a.G)-float64(b.G)) + math.Abs(float64(a.B)-float64(b.B))
			if delta >= 90 {
				visible++
			}
		}
		if n < 45 {
			return fmt.Errorf("glyph %d low visible support", i)
		}
		if minx < 4 || maxx > 259 || miny < 4 || maxy > 91 {
			return errors.New("clipped glyph")
		}
		if float64(visible) < .80*float64(n) {
			return errors.New("insufficient rendered contrast")
		}
		center := (minx + maxx) / 2
		if center <= previous || maxx-minx > 45 {
			return errors.New("order or fusion")
		}
		previous = center
	}
	// This bounds material loss only. It cannot certify case recognition.
	if f.RemovedRatio > .50 {
		return errors.New("excessive removal")
	}
	return nil
}
