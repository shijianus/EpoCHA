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
	textureVersion   = "r037.6"
	textureMid       = 168
	textureDark      = 136
	textureLight     = 200
	textureCellSize  = 4
	textureCellRows  = frameHeight / textureCellSize
	textureCellCols  = frameWidth / textureCellSize
)

var texturePalette = color.Palette{
	color.RGBA{textureDark, textureDark, textureDark, 255},
	color.RGBA{textureLight, textureLight, textureLight, 255},
}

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
	if !validTextureAnswer(answer) {
		return f, errRejected
	}
	pool, err := fogMaskPool()
	if err != nil {
		return f, err
	}
	// One cap height per line keeps the coarse phase boundary readable after rotation.
	var scales [2]float64
	capHeight := 63 + rng.IntN(3)
	for style := range scales {
		h := textureInkBounds(pool[strings.IndexByte(fogAlphabet, 'H')][style].sharp).Dy()
		if h == 0 {
			return f, errTextureBounds
		}
		scales[style] = float64(capHeight) / float64(h)
	}
	var glyphs [letterCount]struct {
		mask                         *image.Alpha
		src, dst                     image.Rectangle
		scaleX, scaleY, angle, wave float64
		phase                        float64
	}
	width := 0
	for i, c := range answer {
		style := rng.IntN(2)
		mask := pool[strings.IndexRune(fogAlphabet, c)][style]
		g := &glyphs[i]
		g.mask = mask.sharp
		g.src = textureInkBounds(g.mask)
		if g.src.Empty() {
			return f, errTextureBounds
		}
		if i > 0 {
			width += 8
		}
		// Odd advances keep neighbouring letters from sharing a stable cell boundary.
		w := min(35, max(25, (4*g.src.Dx()/3)|1))
		top := max(-68, int(math.Round((float64(g.src.Min.Y)-mask.baseline)*scales[style])))
		bottom := min(18, int(math.Round((float64(g.src.Max.Y)-mask.baseline)*scales[style])))
		contentHeight := min(65, max(1, bottom-top))
		g.scaleX = float64(g.src.Dx()) / float64(w)
		g.scaleY = float64(g.src.Dy()) / float64(contentHeight)
		g.angle = (rng.Float64() - .5) * .60
		g.wave = 1.2 + 1.4*rng.Float64()
		g.phase = rng.Float64() * 2 * math.Pi
		// Reserve the rotated and displaced envelope before fitting it into
		// its horizontal slot. The mask never touches an adjacent slot.
		span := 29 + rng.IntN(7)
		height := int(math.Ceil(math.Abs(math.Sin(g.angle))*float64(w) + math.Cos(g.angle)*float64(contentHeight) + 2*g.wave + 4))
		g.dst = image.Rect(width, (frameHeight-height)/2, width+span, (frameHeight-height)/2+height)
		width += span
	}
	origin := image.Pt((frameWidth-width)/2+rng.IntN(3)-1, 0)
	for i, g := range glyphs {
		dst := g.dst.Add(origin)
		if dst.Empty() || !dst.In(image.Rect(4, 4, frameWidth-4, frameHeight-4)) {
			return f, errTextureBounds
		}
		body := make([]uint8, candidatePixels)
		cx := float64(dst.Min.X+dst.Max.X) / 2
		cy := float64(dst.Min.Y+dst.Max.Y) / 2
		cos, sin := math.Cos(g.angle), math.Sin(g.angle)
		contentWidth := float64(g.src.Dx()) / g.scaleX
		contentHeight := float64(g.src.Dy()) / g.scaleY
		envelopeWidth := cos*contentWidth + math.Abs(sin)*contentHeight + 2*g.wave + 4
		for y := dst.Min.Y; y < dst.Max.Y; y++ {
			for x := dst.Min.X; x < dst.Max.X; x++ {
				dx, dy := float64(x)+.5-cx, float64(y)+.5-cy
				dx *= envelopeWidth / float64(dst.Dx())
				wx := dx - g.wave*math.Sin(dy/13+g.phase)
				wy := dy + .65*g.wave*math.Sin(dx/17-g.phase)
				u := cos*wx + sin*wy
				v := -sin*wx + cos*wy
				su := float64(g.src.Min.X+g.src.Max.X)/2 + u*g.scaleX
				sv := float64(g.src.Min.Y+g.src.Max.Y)/2 + v*g.scaleY
				// Thicken stems without closing small counters.
				if max(sampleFogAlpha(g.mask, su-.65*g.scaleX, sv), sampleFogAlpha(g.mask, su+.65*g.scaleX, sv)) >= .5 {
					body[y*frameWidth+x] = 255
				}
			}
		}
		hasInk := false
		for _, a := range body {
			if a != 0 {
				hasInk = true
				break
			}
		}
		if !hasInk {
			return f, errTextureBounds
		}
		f.Glyphs[i] = body
	}
	return f, nil
}

type textureCells [textureCellRows][textureCellCols]uint8

func textureCarrier(seed uint64) textureCells {
	rng := rand.New(rand.NewPCG(seed, seed^0x3703face))
	var rowPhase [textureCellRows]uint8
	for y := 0; y < textureCellRows; {
		phase := uint8(rng.IntN(2))
		for end := min(textureCellRows, y+2+rng.IntN(4)); y < end; y++ {
			rowPhase[y] = phase
		}
	}
	reverse := rng.IntN(2) == 0
	var cells textureCells
	for y, row := range cells {
		for x := range row {
			bit := uint8((x + y) & 1)
			if reverse {
				bit = uint8((x + textureCellRows - 1 - y) & 1)
			}
			cells[y][x] = bit ^ rowPhase[y]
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
		phase[y/textureCellSize][x/textureCellSize]++
		total++
		if candidateMorph(mask[:], x, y, 1, false) == 0 {
			boundary++
		}
	}
	var seams [textureCellSize*textureCellSize + 1][]image.Point
	for y, row := range phase {
		for x, n := range row {
			if n > 0 && n < textureCellSize*textureCellSize {
				seams[n] = append(seams[n], image.Pt(x, y))
			}
		}
	}
	// Stay inside the allowed interval before rounding whole 4x4 cells.
	// Selecting either endpoint made a valid raster fail by one pixel.
	target := (boundary*(16+rng.IntN(3)) + 99) / 100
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
	f.RemovedRatio = float64(removed) / float64(max(1, total))
	f.FeatureRatio = 1 - f.RemovedRatio
	return phase, nil
}

func textureDecoys(phase textureCells, rng *rand.Rand) ([]uint8, error) {
	decoys := make([]uint8, textureCellRows*textureCellCols)
	shapes := [][]image.Point{
		{{0, 0}, {1, 0}},
		{{0, 0}, {0, 1}},
		{{0, 0}, {1, 0}, {0, 1}},
		{{0, 0}, {1, 0}, {1, 1}},
		{{0, 0}, {0, 1}, {1, 1}},
	}
	for block := 0; block < 4; block++ {
		placed := false
		for attempt := 0; attempt < 128 && !placed; attempt++ {
			shape := shapes[rng.IntN(len(shapes))]
			x := 1 + rng.IntN(textureCellCols-3)
			y := 1 + rng.IntN(textureCellRows-3)
			ok := true
			for _, p := range shape {
				cx, cy := x+p.X, y+p.Y
				if cx >= textureCellCols-1 || cy >= textureCellRows-1 {
					ok = false
					break
				}
				for dy := -1; dy <= 1 && ok; dy++ {
					for dx := -1; dx <= 1; dx++ {
						nx, ny := cx+dx, cy+dy
						if nx >= 0 && nx < textureCellCols && ny >= 0 && ny < textureCellRows && phase[ny][nx] != 0 {
							ok = false
							break
						}
					}
				}
				if !ok {
					break
				}
			}
			if !ok {
				continue
			}
			for _, p := range shape {
				decoys[(y+p.Y)*textureCellCols+x+p.X] = 1
				phase[y+p.Y][x+p.X] = 1
			}
			placed = true
		}
		if !placed {
			return nil, errTextureBounds
		}
	}
	return decoys, nil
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
	occupied := phase
	for _, glyph := range f.Glyphs {
		for p, a := range glyph {
			if a != 0 {
				occupied[p/frameWidth/textureCellSize][p%frameWidth/textureCellSize] = 1
			}
		}
	}
	f.TextureDecoys, err = textureDecoys(occupied, rng)
	if err != nil {
		return nil, f, err
	}
	carrier := textureCarrier(seed)
	rect := image.Rect(0, 0, frameWidth, frameHeight)
	atlas := image.NewPaletted(rect, texturePalette)
	f.Image, f.Background = image.NewRGBA(rect), image.NewRGBA(rect)
	for y, row := range carrier {
		for x, paper := range row {
			cell := y*textureCellCols + x
			ink := paper
			if phase[y][x] != 0 || f.TextureDecoys[cell] != 0 {
				ink ^= 1
			}
			bg := texturePalette[paper].(color.RGBA)
			fg := texturePalette[ink].(color.RGBA)
			for dy := 0; dy < textureCellSize; dy++ {
				for dx := 0; dx < textureCellSize; dx++ {
					u, v := textureCellSize*x+dx, textureCellSize*y+dy
					atlas.Pix[v*frameWidth+u] = ink
					f.Background.SetRGBA(u, v, bg)
					f.Image.SetRGBA(u, v, fg)
				}
			}
		}
	}
	return atlas, f, nil
}

func textureCellRaster(f candidateFrame) bool {
	if len(f.TextureDecoys) != textureCellRows*textureCellCols || f.Image == nil || f.Background == nil {
		return false
	}
	allowed := func(c color.RGBA) bool {
		return c == texturePalette[0].(color.RGBA) || c == texturePalette[1].(color.RGBA)
	}
	for y := 0; y < frameHeight; y++ {
		for x := 0; x < frameWidth; x++ {
			if !allowed(f.Image.RGBAAt(x, y)) || !allowed(f.Background.RGBAAt(x, y)) {
				return false
			}
		}
	}
	for cy := 0; cy < textureCellRows; cy++ {
		for cx := 0; cx < textureCellCols; cx++ {
			bg := f.Background.RGBAAt(cx*textureCellSize, cy*textureCellSize)
			fg := f.Image.RGBAAt(cx*textureCellSize, cy*textureCellSize)
			for dy := 0; dy < textureCellSize; dy++ {
				for dx := 0; dx < textureCellSize; dx++ {
					x, y := cx*textureCellSize+dx, cy*textureCellSize+dy
					if f.Background.RGBAAt(x, y) != bg || f.Image.RGBAAt(x, y) != fg {
						return false
					}
				}
			}
		}
	}
	return true
}

func textureSmallPhaseSupport(f candidateFrame, glyph []uint8, box image.Rectangle) bool {
	box = box.Inset(-3)
	support, total := 0, 0
	for y := range 80 {
		v := 12*y + 1
		cy := min(frameHeight-1, (v+5)/10)
		for x := range 220 {
			u := 12*x + 1
			cx := min(frameWidth-1, (u+5)/10)
			if !image.Pt(cx, cy).In(box) || glyph[cy*frameWidth+cx] == 0 {
				continue
			}
			total++
			visible := false
			for dy := 0; dy < 2 && !visible; dy++ {
				for dx := 0; dx < 2; dx++ {
					x0, y0 := min(frameWidth-1, u/10+dx), min(frameHeight-1, v/10+dy)
					visible = visible || f.Image.RGBAAt(x0, y0) != f.Background.RGBAAt(x0, y0)
				}
			}
			if visible {
				support++
			}
		}
	}
	return total >= 40 && support*100 >= 70*total
}

func validateTexture(f candidateFrame) string {
	if candidateValidate(f) != nil {
		return "texture-geometry"
	}
	if !textureCellRaster(f) {
		return "texture-pair"
	}
	glyphCells := make([]bool, textureCellRows*textureCellCols)
	last := 0
	for _, glyph := range f.Glyphs {
		total, visible := 0, 0
		var box image.Rectangle
		for p, a := range glyph {
			if a == 0 {
				continue
			}
			x, y := p%frameWidth, p/frameWidth
			box = box.Union(image.Rect(x, y, x+1, y+1))
			cell := (y/textureCellSize)*textureCellCols + x/textureCellSize
			glyphCells[cell] = true
			total++
			if f.Image.RGBAAt(x, y) != f.Background.RGBAAt(x, y) {
				visible++
			}
		}
		left := box.Min.X &^ (textureCellSize - 1)
		right := (box.Max.X - 1) | (textureCellSize - 1)
		if left-last < textureCellSize || visible*100 < 80*total {
			return "texture-fusion"
		}
		last = right + 1
		if !textureSmallPhaseSupport(f, glyph, box) {
			return "texture-small-support"
		}
	}
	decoyPixels := 0
	for cell, decoy := range f.TextureDecoys {
		if decoy == 0 {
			continue
		}
		if glyphCells[cell] {
			return "texture-decoys"
		}
		decoyPixels++
	}
	if decoyPixels < 8 || decoyPixels > 15 {
		return "texture-decoys"
	}
	return ""
}

func textureAtlas(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, renderReport, error) {
	report := renderReport{Reasons: map[string]int{}}
	if level != "hell" || !validTextureAnswer(answer) {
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
