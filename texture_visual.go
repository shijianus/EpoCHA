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

const (
	textureVersion = "r037.5"
	textureMid     = 174
)

// Each light/dark pair has the same midpoint. Vary contrast, not average
// brightness, so a stroke is visible without comparing it to a blank image.
var texturePalette = func() color.Palette {
	p := make(color.Palette, 32)
	for i := range 16 {
		a := uint8(6 + 4*i)
		r, b := a+a/16, a-a/8-a/32
		p[2*i] = color.RGBA{textureMid + r, textureMid + a, textureMid + b, 255}
		p[2*i+1] = color.RGBA{textureMid - r, textureMid - a, textureMid - b, 255}
	}
	return p
}()

var errTextureBounds = errors.New("texture layout out of bounds")

func textureInkBounds(m *image.Alpha) image.Rectangle {
	var box image.Rectangle
	for p, a := range m.Pix {
		if a >= 128 {
			x, y := p%m.Stride, p/m.Stride
			box = box.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	return box
}

func textureMasks(answer string, rng *rand.Rand) (candidateFrame, error) {
	f := candidateFrame{Mode: "texture"}
	if !validTextAnswer(answer) {
		return f, errRejected
	}
	pool, err := fogMaskPool()
	if err != nil {
		return f, err
	}
	// One cap height per line, not per glyph: normalizing every ink box to
	// the same height would erase the distinction between e.g. O and o.
	var scales [2]float64
	capHeight := 63 + 2*rng.IntN(2)
	for style := range scales {
		h := textureInkBounds(pool[strings.IndexByte(fogAlphabet, 'H')][style].sharp).Dy()
		if h == 0 {
			return f, errTextureBounds
		}
		scales[style] = float64(capHeight) / float64(h)
	}
	var glyphs [letterCount]struct {
		mask     *image.Alpha
		src, dst image.Rectangle
	}
	width, ascent, descent := 0, 0, 0
	for i, c := range answer {
		style := rng.IntN(2)
		if ambiguousFogChar(byte(c)) || c == 'i' || c == 'j' {
			style = 0
		}
		mask := pool[strings.IndexRune(fogAlphabet, c)][style]
		g := &glyphs[i]
		g.mask = mask.sharp
		g.src = textureInkBounds(g.mask)
		if g.src.Empty() {
			return f, errTextureBounds
		}
		if i > 0 {
			width += 8 + rng.IntN(3)
		}
		// Odd widths keep at least one edge off the 2 px cell grid. Six
		// wide letters and five maximum gaps still leave 8 px at each end.
		w := min(33, max(23, (4*g.src.Dx()/3)|1))
		top := max(-68, int(math.Round((float64(g.src.Min.Y)-mask.baseline)*scales[style])))
		bottom := min(18, int(math.Round((float64(g.src.Max.Y)-mask.baseline)*scales[style])))
		g.dst = image.Rect(width, top, width+w, bottom)
		width += w
		ascent, descent = max(ascent, -top), max(descent, bottom)
	}
	origin := image.Pt((frameWidth-width)/2+rng.IntN(5)-2, (frameHeight+ascent-descent)/2)
	for i, g := range glyphs {
		dst := g.dst.Add(origin)
		if dst.Empty() || !dst.In(image.Rect(4, 4, frameWidth-4, frameHeight-4)) {
			return f, errTextureBounds
		}
		body := make([]uint8, candidatePixels)
		sx := float64(g.src.Dx()) / float64(dst.Dx())
		sy := float64(g.src.Dy()) / float64(dst.Dy())
		for y := dst.Min.Y; y < dst.Max.Y; y++ {
			v := float64(g.src.Min.Y) - .5 + (float64(y-dst.Min.Y)+.5)*sy
			for x := dst.Min.X; x < dst.Max.X; x++ {
				u := float64(g.src.Min.X) - .5 + (float64(x-dst.Min.X)+.5)*sx
				// Thicken stems horizontally without closing the gaps above i/j.
				if max(sampleFogAlpha(g.mask, u-.65*sx, v), sampleFogAlpha(g.mask, u+.65*sx, v)) >= .5 {
					body[y*frameWidth+x] = 255
				}
			}
		}
		f.Glyphs[i] = body
	}
	return f, nil
}

type textureCells [frameHeight / 2][frameWidth / 2]uint8

func textureCarrier(seed uint64) textureCells {
	// A phase is constant along an entire diagonal. Stagger only the distance
	// between parallel phase resets, never the direction behind a letter.
	rng := rand.New(rand.NewPCG(seed, seed^0x3703face))
	var phase [(frameWidth + frameHeight) / 2]uint8
	flip, next := uint8(rng.IntN(2)), rng.IntN(10)
	for d := range phase {
		if d == next {
			flip ^= 1
			next += 7 + rng.IntN(4)
		}
		phase[d] = uint8(d&1) ^ flip
	}
	reverse := rng.IntN(2) == 0
	start := rng.Float64() * 2 * math.Pi
	var cells textureCells
	for x := range cells[0] {
		strength := uint8(math.Round(1 + math.Sin(start+2*math.Pi*float64(x)/(1.75*frameWidth/2))))
		for y := range cells {
			d := x + y
			if reverse {
				d = x + len(cells) - 1 - y
			}
			cells[y][x] = 2*strength | phase[d]
		}
	}
	return cells
}

func texturePhases(f *candidateFrame, rng *rand.Rand) (textureCells, error) {
	var mask [candidatePixels]uint8
	for _, glyph := range f.Glyphs {
		for p, a := range glyph {
			mask[p] = max(mask[p], a)
		}
	}
	var phase textureCells
	total, boundary := 0, 0
	for p, a := range mask {
		if a == 0 {
			continue
		}
		x, y := p%frameWidth, p/frameWidth
		phase[y/2][x/2]++
		total++
		if candidateMorph(mask[:], x, y, 1, false) == 0 {
			boundary++
		}
	}
	// Only mixed cells can change the outline. Prefer to drop a one-pixel
	// sliver over a nearly full cell, breaking ties independently of the weave.
	var seams [4][]image.Point
	for y, row := range phase {
		for x, n := range row {
			if n > 0 && n < 4 {
				seams[n] = append(seams[n], image.Pt(x, y))
			}
		}
	}
	target := (boundary*(16+rng.IntN(4)) + 50) / 100
	removed := 0
	for n := 1; n < len(seams) && removed < target; n++ {
		band := seams[n]
		rng.Shuffle(len(band), func(i, j int) { band[i], band[j] = band[j], band[i] })
		for _, cell := range band {
			phase[cell.Y][cell.X] = 0
			removed += n
			if removed >= target {
				break
			}
		}
	}
	if boundary == 0 || removed*100 < 15*boundary || removed*100 > 20*boundary {
		return phase, errTextureBounds
	}
	f.RemovedRatio = float64(removed) / float64(total)
	f.FeatureRatio = 1 - f.RemovedRatio
	return phase, nil
}

func renderTexture(answer string, seed uint64) (*image.Paletted, candidateFrame, error) {
	rng := rand.New(rand.NewPCG(seed, seed^0x3701face))
	f, err := textureMasks(answer, rng)
	if err != nil {
		return nil, f, err
	}
	phase, err := texturePhases(&f, rng)
	if err != nil {
		return nil, f, err
	}
	carrier := textureCarrier(seed)
	rect := image.Rect(0, 0, frameWidth, frameHeight)
	atlas := image.NewPaletted(rect, texturePalette)
	f.Image, f.Background = image.NewRGBA(rect), image.NewRGBA(rect)
	// Only the low bit selects a diagonal. Choose one contrast for all
	// four pixels, including partially covered cells along the outline.
	for y, row := range phase {
		for x, coverage := range row {
			paper := carrier[y][x]
			ink := paper
			if coverage != 0 {
				// A one-pixel tip changes phase at paper contrast. Ramp to full
				// contrast only as the same cell fills, not along a second outline.
				base := paper / 2
				strength := base + ((coverage-1)*(15-base)+1)/3
				ink = 2*strength | (paper&1 ^ 1)
			}
			for dy := range 2 {
				for dx := range 2 {
					u, v := 2*x+dx, 2*y+dy
					flip := uint8(dx ^ dy)
					atlas.Pix[v*frameWidth+u] = ink ^ flip
					f.Background.SetRGBA(u, v, texturePalette[paper^flip].(color.RGBA))
					f.Image.SetRGBA(u, v, texturePalette[ink^flip].(color.RGBA))
				}
			}
		}
	}
	return atlas, f, nil
}

// Bilinear downsampling can cancel alternating pixels. Check contrast after
// interpolation at the 220×80 pixel centers, not just the source amplitudes.
func textureSmallContrast(im *image.RGBA, glyph []uint8, box image.Rectangle) bool {
	box = box.Inset(-3)
	ink, paper, n, m := 0, 0, 0, 0
	for y := range 80 {
		v := 12*y + 1
		cy := (v + 5) / 10
		if cy < box.Min.Y || cy >= box.Max.Y {
			continue
		}
		for x := range 220 {
			u := 12*x + 1
			cx := (u + 5) / 10
			if cx < box.Min.X || cx >= box.Max.X {
				continue
			}
			sum := 0
			for dy, wy := range [2]int{10 - v%10, v % 10} {
				for dx, wx := range [2]int{10 - u%10, u % 10} {
					sum += wx * wy * (int(im.RGBAAt(u/10+dx, v/10+dy).G) - textureMid)
				}
			}
			if glyph[cy*frameWidth+cx] != 0 {
				ink += max(sum, -sum)
				n++
			} else {
				paper += max(sum, -sum)
				m++
			}
		}
	}
	return n > 0 && m > 0 && int64(ink)*int64(m) >= int64(paper+1600*m)*int64(n)
}

func validateTexture(f candidateFrame) string {
	if candidateValidate(f) != nil {
		return "texture-geometry"
	}
	strength := func(x, y int) int {
		return int(math.Abs(float64(f.Image.RGBAAt(x, y).G) - textureMid))
	}
	last := 0
	for _, glyph := range f.Glyphs {
		total, ink, small := 0, 0, 0
		var box image.Rectangle
		for p, a := range glyph {
			if a == 0 {
				continue
			}
			x, y := p%frameWidth, p/frameWidth
			box = box.Union(image.Rect(x, y, x+1, y+1))
			total++
			ink += strength(x, y)
			if x%6 != 2 && y%6 != 2 && f.Image.RGBAAt(x, y) != f.Background.RGBAAt(x, y) {
				small++
			}
		}
		left, right := box.Min.X&^1, (box.Max.X-1)|1
		if left-last < 4 || small < 55 {
			return "texture-fusion"
		}
		last = right + 1
		// Sample both gutters in the final raster, not the unshifted carrier.
		paper := 0
		for y := range frameHeight {
			paper += strength(left-1, y) + strength(right+1, y)
		}
		if ink*2*frameHeight < (paper+36*2*frameHeight)*total {
			return "texture-contrast"
		}
		if !textureSmallContrast(f.Image, glyph, box) {
			return "texture-small-contrast"
		}
	}
	return ""
}

func textureAtlas(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, renderReport, error) {
	report := renderReport{Reasons: map[string]int{}}
	if level != "hell" || !validTextAnswer(answer) {
		return nil, report, errRejected
	}
	for attempt := range 4 {
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		report.Attempts++
		atlas, frame, err := renderTexture(answer, seed+uint64(attempt)*0x9e3779b97f4a7c15)
		if err == errTextureBounds {
			report.Reasons["texture-bounds"]++
			continue
		}
		if err != nil {
			return nil, report, err
		}
		if reason := validateTexture(frame); reason != "" {
			report.Reasons[reason]++
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		return atlas, report, nil
	}
	return nil, report, errors.New("texture quality rejected")
}
