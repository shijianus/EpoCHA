package main

import (
	"errors"
	"image"
	"math"
	"strings"
)

const segPixels = frameWidth * frameHeight

type segGroup struct {
	name                                    string
	contact, bridge, fragment, cut, complex bool
}

// A stays on the unchanged R026 renderer. These switches are offline ablations,
// never request parameters or site-policy overrides.
var segmentationGroups = [...]segGroup{
	{name: "A"},
	{name: "B", complex: true},
	{name: "C", contact: true, complex: true},
	{name: "D", bridge: true, complex: true},
	{name: "E", fragment: true, complex: true},
	{name: "F", contact: true, bridge: true, cut: true},
	{name: "G", contact: true, bridge: true, fragment: true, cut: true, complex: true},
}

type segGlyph struct {
	fogGlyph
	char                        byte
	fragments, fragmentMode     int
	cutY, cutSlope, cutStrength float64
}

type segScene struct {
	base              fogScene
	glyphs            [letterCount]segGlyph
	contacts, bridges [letterCount - 1]bool
	phase             float64
	reserve           bool
}

type segLayer struct {
	outline        bool
	ink            []float32
	core, critical []bool
	bounds         image.Rectangle
}

type segFrame struct {
	layers              [letterCount]segLayer
	paper, interference []float32
	fragments           [letterCount]int
	contacts, bridges   int
	group               segGroup
}

func ambiguousFogChar(c byte) bool {
	return strings.ContainsRune("Il1Oo0QqZz7Ss5B8PRUVuvMNnCGcg", rune(c))
}

func planSegmentation(answer string, pool [len(fogAlphabet)][]fogMask, sample func(int) int, reserve bool) segScene {
	signed := func() float64 { return float64(sample(201)-100) / 100 }
	phase := func() float64 { return float64(sample(1024)) * math.Pi / 512 }
	s := segScene{base: planStructuralFog(answer, pool, sample, reserve), phase: phase(), reserve: reserve}
	// Nonadjacent pairs prevent a three-character fused cluster.
	first := sample(4)
	s.contacts[first] = true
	second := (first + 2 + sample(2)) % 5
	if sample(2) == 1 && int(math.Abs(float64(second-first))) > 1 {
		s.contacts[second] = true
	}
	bridge := (first + 1) % 5
	for s.contacts[bridge] {
		bridge = (bridge + 1) % 5
	}
	s.bridges[bridge] = true
	bridge = (bridge + 2) % 5
	for s.contacts[bridge] || s.bridges[bridge] {
		bridge = (bridge + 1) % 5
	}
	s.bridges[bridge] = true
	complexCount := 0
	for i, c := range []byte(answer) {
		styles := pool[strings.IndexByte(fogAlphabet, c)][:3]
		style := sample(len(styles))
		if ambiguousFogChar(c) {
			style = 0
		} // Mono terminals, slashed zero and case-height cues.
		g := segGlyph{char: c, cutY: .25 + .48*float64(sample(101))/100, cutSlope: .18 * signed(), cutStrength: .90}
		g.mask = styles[style]
		size := .85 + .33*float64(sample(101))/100
		g.sx, g.sy = .90*size, size
		g.tilt, g.warp = .35*signed(), 1.7+.6*float64(sample(101))/100
		g.baseline, g.phase, g.shear, g.ink = 65+7*signed(), phase(), .045*signed(), 116+9*signed()
		roll := sample(100)
		switch {
		case roll < 30:
			g.mode = fogSolid
		case roll < 50:
			g.mode = fogOutline
		case roll < 75:
			g.mode = fogPartial
		case roll < 95:
			g.mode = fogBroken
		default:
			g.mode = fogDouble
		}
		if complexCount >= 3 || ambiguousFogChar(c) {
			g.mode = fogSolid
		}
		if g.mode != fogSolid {
			complexCount++
		}
		g.fragments, g.fragmentMode = sample(3), sample(4)
		contact := (i > 0 && s.contacts[i-1]) || (i < 5 && s.contacts[i])
		bridge := (i > 0 && s.bridges[i-1]) || (i < 5 && s.bridges[i])
		// All costs share one budget; connected or fragile glyphs lose extra noise.
		if contact {
			g.cutStrength *= .55
			g.fragments = min(1, g.fragments)
			g.tilt *= .75
		}
		if bridge {
			g.fragments = 0
			g.cutStrength *= .75
		}
		if g.mode == fogOutline || g.mode == fogDouble {
			g.cutStrength *= .5
			g.warp *= .7
			g.fragments = 0
		}
		if math.Abs(g.tilt) > .24 {
			g.cutStrength *= .65
			g.warp *= .65
		}
		if ambiguousFogChar(c) {
			g.cutStrength = 0
			g.fragments = 0
			g.tilt *= .55
			g.warp *= .55
		}
		if reserve {
			g.sx *= .88
			g.sy *= .92
			g.tilt *= .35
			g.warp *= .5
			g.baseline = 64 + 3*signed()
			g.cutStrength *= .6
			g.fragments = 0
			g.mode = fogSolid
		}
		s.glyphs[i] = g
	}
	return s
}

func segmentationAtlas(answer string, group segGroup, sample func(int) int) *image.Paletted {
	if !validTextAnswer(answer) {
		return nil
	}
	pool, err := fogMaskPool()
	if err != nil {
		return nil
	}
	for attempt := 0; attempt < 4; attempt++ {
		if group.name == "A" {
			if atlas := structuralFogAtlas(planStructuralFog(answer, pool, sample, attempt == 3)); atlas != nil {
				return atlas
			}
			continue
		}
		s := planSegmentation(answer, pool, sample, attempt == 3)
		if atlas := segmentationSceneAtlas(s, group); atlas != nil {
			return atlas
		}
	}
	return nil
}

func segmentationSceneAtlas(s segScene, group segGroup) *image.Paletted {
	if group.name == "A" {
		return structuralFogAtlas(s.base)
	}
	atlas := image.NewPaletted(image.Rect(0, 0, frameWidth*4, frameHeight*3), structuralPalette)
	for f := range 12 {
		frame := renderSegmentationFrame(s, group, float64(f)*math.Pi/6)
		if (GlyphQualityValidator{}).Validate(frame) != nil {
			return nil
		}
		writeSegmentationTile(atlas, frame, f)
	}
	return atlas
}

func protectedFogFeature(c byte, x, y float64) bool {
	// Source coordinates follow the complete glyph, including lowercase ascenders
	// and descenders. Keep terminals and joins in every frame, not just frame zero.
	if y < .18 || y > .83 || math.Abs(y-.50) < .085 {
		return true
	}
	switch c {
	case 'Q', 'q':
		return x > .48 && y > .58
	case 'R', 'P', 'B', '8':
		return y < .56 || (c == 'R' && x > .45 && y > .58)
	case 'M', 'N', 'm', 'n':
		return x > .20 && x < .80
	case 'K', 'k':
		return x < .60 || math.Abs(y-.5) < .18
	case 'C', 'G', 'c', 'g':
		return x > .62
	case 'I', 'l', '1', '0', 'O', 'o':
		return true
	case 'U', 'V', 'u', 'v':
		return y > .62
	}
	return false
}

func newSegLayer() segLayer {
	return segLayer{ink: make([]float32, segPixels), core: make([]bool, segPixels), critical: make([]bool, segPixels)}
}

func renderSegGlyph(g segGlyph, group segGroup, phase float64) segLayer {
	l := newSegLayer()
	l.outline = group.complex && g.mode == fogOutline
	b := g.mask.sharp.Bounds()
	mx, my := float64(b.Dx()-1)/2, float64(b.Dy()-1)/2
	wave := phase + g.phase
	cx, cy := 60.0, g.baseline+(my-g.mask.baseline)*g.sy+1.0*math.Sin(wave)
	sin, cos := math.Sincos(g.tilt + .018*math.Sin(wave))
	for y := 0; y < frameHeight; y++ {
		for x := 8; x < 112; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			u := (cos*dx+sin*dy-g.shear*dy-g.warp*math.Sin(dy/13+wave))/g.sx + mx
			v := (cos*dy-sin*dx+.65*math.Sin(dx/12+wave))/g.sy + my
			sharp := sampleFogAlpha(g.mask.sharp, u, v)
			if sharp < .015 {
				continue
			}
			nx, ny := (u-5)/float64(max(1, b.Dx()-10)), (v-5)/float64(max(1, b.Dy()-10))
			critical := protectedFogFeature(g.char, nx, ny)
			alpha := sharp
			if group.complex && !critical {
				// Morphological extrema alter width smoothly without an image-wide blur.
				delta := .62 * math.Sin(u/8+v/13+g.phase)
				lo, hi := sharp, sharp
				for _, d := range [][2]float64{{.65, 0}, {-.65, 0}, {0, .65}, {0, -.65}} {
					a := sampleFogAlpha(g.mask.sharp, u+d[0], v+d[1])
					lo = min(lo, a)
					hi = max(hi, a)
				}
				if delta > 0 {
					alpha += delta * (hi - sharp)
				} else {
					alpha += delta * (sharp - lo)
				}
				switch g.mode {
				case fogOutline:
					alpha = max(.55*sharp, 1.75*(sharp-lo))
				case fogDouble:
					alpha = max(.67*sharp, .65*sampleFogAlpha(g.mask.sharp, u-1.35, v+.75))
				case fogBroken:
					alpha *= 1 - .35*fogFalloff(ny-.32-.08*math.Sin(nx*4+g.phase), .055)
				case fogPartial:
					alpha *= .78 + .22*math.Sin(u/10+v/17+g.phase)*math.Sin(u/10+v/17+g.phase)
				}
			}
			i := y*frameWidth + x
			l.ink[i] = float32(alpha * g.ink)
			l.core[i] = sharp >= .62
			l.critical[i] = l.core[i] && critical
		}
	}
	l.bounds = segBounds(l.core)
	return l
}

func segBounds(core []bool) image.Rectangle {
	b := image.Rectangle{Min: image.Pt(frameWidth, frameHeight)}
	for i, on := range core {
		if on {
			x, y := i%frameWidth, i/frameWidth
			b.Min.X = min(b.Min.X, x)
			b.Min.Y = min(b.Min.Y, y)
			b.Max.X = max(b.Max.X, x+1)
			b.Max.Y = max(b.Max.Y, y+1)
		}
	}
	return b
}

func shiftSegLayer(l segLayer, dx int) segLayer {
	n := newSegLayer()
	n.outline = l.outline
	for i, a := range l.ink {
		if a == 0 {
			continue
		}
		x, y := i%frameWidth+dx, i/frameWidth
		if x < 0 || x >= frameWidth {
			n.bounds = image.Rect(-1, 0, frameWidth+1, frameHeight)
			return n
		}
		j := y*frameWidth + x
		n.ink[j] = a
		n.core[j] = l.core[i]
		n.critical[j] = l.critical[i]
	}
	n.bounds = segBounds(n.core)
	return n
}

func contactShift(left, right segLayer) int {
	shift := -frameWidth
	for y := 0; y < frameHeight; y++ {
		a, b := -1, frameWidth
		for x := 0; x < frameWidth; x++ {
			if left.core[y*frameWidth+x] {
				a = x
			}
			if right.core[y*frameWidth+x] {
				b = min(b, x)
			}
		}
		if a >= 0 && b < frameWidth {
			shift = max(shift, a-b+1)
		}
	}
	if shift == -frameWidth {
		return left.bounds.Max.X - right.bounds.Min.X + 3
	}
	return shift - 2
}

func renderSegmentationFrame(s segScene, group segGroup, phase float64) *segFrame {
	f := &segFrame{paper: make([]float32, segPixels), interference: make([]float32, segPixels), group: group}
	for i, g := range s.glyphs {
		f.layers[i] = renderSegGlyph(g, group, phase)
	}
	if group.name != "G" {
		// B-F share A's exact font, transform, mode, fog and ink. The first
		// intervention only removes the final glyph-edge diffusion term.
		var paper, veil [segPixels]float32
		structuralFields(s.base, phase, &paper, &veil)
		copy(f.paper, paper[:])
		for i, g := range s.base.glyphs {
			var ink [segPixels]float32
			l := newSegLayer()
			paintStructuralControl(&ink, &veil, g, phase, true, &l, s.glyphs[i].char)
			l.bounds = segBounds(l.core)
			f.layers[i] = l
		}
	}
	if group.name == "G" {
		f.layers[0] = shiftSegLayer(f.layers[0], 8-f.layers[0].bounds.Min.X)
	}
	carry := 0
	for i := 1; i < letterCount; i++ {
		left, right := f.layers[i-1], f.layers[i]
		dx := left.bounds.Max.X - right.bounds.Min.X + 5 + int(3*math.Sin(s.glyphs[i].phase))
		if group.name != "G" {
			dx = carry
		}
		if group.contact && s.contacts[i-1] {
			dx = contactShift(left, right)
			f.contacts++
		}
		f.layers[i] = shiftSegLayer(right, dx)
		carry = dx
	}
	minX, maxX := f.layers[0].bounds.Min.X, f.layers[5].bounds.Max.X
	dx := (frameWidth-(maxX-minX))/2 - minX
	if group.name != "G" && !group.contact {
		dx = 0
	}
	for i, l := range f.layers {
		f.layers[i] = shiftSegLayer(l, dx)
	}
	for y := 0; y < frameHeight && group.name == "G"; y++ {
		for x := 0; x < frameWidth; x++ {
			u, v := float64(x), float64(y)
			fog := fogFalloff(v-43-15*math.Sin(u/58+s.phase+phase), 18)
			f.paper[y*frameWidth+x] = float32(207 + 7*math.Cos(u/57+v/31+s.phase-phase) - 15*fog)
		}
	}
	if group.cut {
		for i, g := range s.glyphs {
			l := &f.layers[i]
			core := 0
			for _, on := range l.core {
				if on {
					core++
				}
			}
			limit := int(float64(core) * .12)
			cut := 0
			for j, on := range l.core {
				if !on || l.critical[j] || cut >= limit {
					continue
				}
				x, y := float64(j%frameWidth-l.bounds.Min.X), float64(j/frameWidth-l.bounds.Min.Y)
				line := g.cutY*float64(l.bounds.Dy()) + g.cutSlope*(x-float64(l.bounds.Dx())/2) + .4*math.Sin(phase+g.phase)
				weight := fogFalloff(y-line, 3.2)
				if weight < .18 {
					continue
				}
				l.ink[j] *= float32(1 - g.cutStrength*weight)
				cut++
			}
		}
	}
	if group.bridge {
		for i, on := range s.bridges {
			if on {
				paintSegBridge(f, i, s.glyphs[i].phase, phase)
				f.bridges++
			}
		}
	}
	if group.fragment {
		for i, g := range s.glyphs {
			f.fragments[i] = g.fragments
			for n := 0; n < g.fragments; n++ {
				paintSegFragment(f, i, n, g.fragmentMode, g.phase, phase)
			}
		}
	}
	return f
}

func segCurve(f *segFrame, x0, y0, x1, y1, bend, width, depth float64, mode int) {
	for step := 0; step <= 48; step++ {
		t := float64(step) / 48
		x, y := x0+(x1-x0)*t, y0+(y1-y0)*t
		switch mode % 3 {
		case 0:
			y += bend * math.Sin(math.Pi*t)
		case 1:
			y += bend * (1 - math.Abs(2*t-1))
		case 2:
			x += bend * math.Sin(math.Pi*t)
		}
		for iy := int(y - width - 1); iy <= int(y+width+1); iy++ {
			for ix := int(x - width - 1); ix <= int(x+width+1); ix++ {
				if ix < 3 || ix >= frameWidth-3 || iy < 3 || iy >= frameHeight-3 {
					continue
				}
				alpha := max(0, min(1, width+.5-math.Hypot(float64(ix)-x, float64(iy)-y)))
				j := iy*frameWidth + ix
				f.interference[j] = max(f.interference[j], float32(depth*alpha))
			}
		}
	}
}

func paintSegBridge(f *segFrame, pair int, seed, phase float64) {
	a, b := f.layers[pair], f.layers[pair+1]
	// Endpoints come from actual side ink, rather than a full-width decorative line.
	best := math.MaxFloat64
	x0, y0, x1, y1 := 0.0, 0.0, 0.0, 0.0
	for y := max(a.bounds.Min.Y, b.bounds.Min.Y); y < min(a.bounds.Max.Y, b.bounds.Max.Y); y++ {
		ax, bx := -1, frameWidth
		for x := 0; x < frameWidth; x++ {
			if a.core[y*frameWidth+x] {
				ax = x
			}
			if b.core[y*frameWidth+x] {
				bx = min(bx, x)
			}
		}
		if ax < 0 || bx == frameWidth {
			continue
		}
		score := .15*math.Abs(float64(bx-ax)) + math.Abs(float64(y)-48-8*math.Sin(seed))
		if bx-ax > 22 {
			score += float64(bx - ax)
		}
		if score < best {
			best = score
			x0, y0, x1, y1 = float64(ax)-.4, float64(y), float64(bx)+.4, float64(y)+1
		}
	}
	if best == math.MaxFloat64 {
		return
	}
	segCurve(f, x0, y0, x1, y1, 3*math.Sin(seed+phase*.22), 1.15, 84, int(seed*7))
}

func paintSegFragment(f *segFrame, glyph, n, mode int, seed, phase float64) {
	b := f.layers[glyph].bounds
	x := float64(b.Min.X) + float64(b.Dx())*(.25+.48*float64(n))
	y := float64(b.Min.Y) - 3.5
	if n == 1 {
		y = float64(b.Max.Y) + 3.0
	}
	length := 4.0 + 2.5*(1+math.Sin(seed))/2
	switch mode {
	case 0:
		segCurve(f, x, y-1, x+1, y+length, 0, .85, 76, 0)
	case 1:
		segCurve(f, x-length/2, y, x+length/2, y, 2, .85, 76, 0)
	case 2:
		segCurve(f, x-length/2, y, x+length/2, y, 2, .85, 76, 1)
	case 3:
		segCurve(f, x, y, x+length, y+2, 1, .70, 63, 2)
	}
}

// This validates measurable geometry and pixels. It cannot certify that a person
// can read a letter or that a learned OCR model will fail.
type GlyphQualityValidator struct{}

func (GlyphQualityValidator) Validate(f *segFrame) error {
	if f == nil || len(f.paper) != segPixels || f.contacts > 2 || f.bridges > 2 {
		return errors.New("invalid frame")
	}
	for i, l := range f.layers {
		if len(l.ink) != segPixels || len(l.core) != segPixels || len(l.critical) != segPixels || f.fragments[i] > 2 {
			return errors.New("invalid glyph")
		}
	}
	previous := -1
	for i, l := range f.layers {
		if len(l.ink) != segPixels || len(l.core) != segPixels || len(l.critical) != segPixels || f.fragments[i] > 2 {
			return errors.New("invalid glyph")
		}
		b := segBounds(l.core)
		if b.Empty() || !b.In(image.Rect(3, 3, frameWidth-3, frameHeight-3)) || b.Dx() < 3 {
			return errors.New("glyph bounds")
		}
		center := b.Min.X + b.Max.X
		if center <= previous {
			return errors.New("reading order")
		}
		previous = center
		core, visible, protected, kept, overlap, cut, crisp := 0, 0, 0, 0, 0, 0, 0
		for j, on := range l.core {
			if !on {
				continue
			}
			core++
			depth := float64(l.ink[j])
			// Compare the final palette entries, including saturation and rounding.
			contrast := 11 * int(segShade(float64(f.paper[j]))-min(segShade(float64(f.paper[j])), segShade(float64(f.paper[j])-depth)))
			if contrast >= 33 {
				visible++
			} else {
				cut++
			}
			crispThreshold := 70.0
			if l.outline {
				crispThreshold = 55
			}
			if depth >= crispThreshold {
				crisp++
			}
			if l.critical[j] {
				protected++
				if contrast >= 55 {
					kept++
				}
			}
			for k := 0; k < letterCount; k++ {
				if k != i && f.layers[k].core[j] {
					overlap++
					break
				}
			}
		}
		if f.group.name == "G" {
			if core < 45 || visible*100 < core*85 || cut*100 > core*15 || crisp*100 < core*65 {
				return errors.New("glyph contrast or blur")
			}
			if protected == 0 || kept*100 < protected*96 {
				return errors.New("critical feature loss")
			}
		} else if core < 45 || visible*100 < core*70 {
			return errors.New("control glyph visibility")
		}
		if overlap*100 > core*18 {
			return errors.New("glyph fusion")
		}
		if i > 0 {
			left := f.layers[i-1]
			// Actual ink overlap is authoritative; bounding boxes alone cannot
			// distinguish slanted terminals from a genuinely fused character.
			if b.Min.X < left.bounds.Min.X+3 || b.Max.X < left.bounds.Max.X+3 {
				return errors.New("interleaved order")
			}
		}
	}
	return nil
}

func segShade(tone float64) uint8 { return uint8(min(15, max(0, int(math.Round((tone-61)/11))))) }

func writeSegmentationTile(atlas *image.Paletted, f *segFrame, frame int) {
	ox, oy := frame%4*frameWidth, frame/4*frameHeight
	for y := 0; y < frameHeight; y++ {
		for x := 0; x < frameWidth; x++ {
			i := y*frameWidth + x
			ink := f.interference[i]
			for _, l := range f.layers {
				ink = max(ink, l.ink[i])
			}
			atlas.Pix[atlas.PixOffset(ox+x, oy+y)] = segShade(float64(f.paper[i] - ink))
		}
	}
}
