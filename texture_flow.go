package main

import (
	"context"
	"image"
	"math"
	"math/rand/v2"
)

type textureProfile struct {
	Amplitude, Frequency, Refresh float64
	TTL                           int64
}

var textureProfiles = map[string]textureProfile{
	"classic": {7, 1.35, .13, 30}, "easy": {7, 1.35, .13, 30},
	"standard": {7, 1.35, .13, 28}, "enhanced": {7, 1.35, .13, 26}, "hell": {7, 1.35, .13, 25},
}

type textureScene struct {
	base    candidateFrame
	phases  [letterCount]float64
	phase   float64
	profile textureProfile
}

func newTextureScene(answer, level string, rng *rand.Rand) (textureScene, error) {
	s := textureScene{profile: textureProfiles[level], phase: rng.Float64() * 2 * math.Pi}
	var err error
	s.base, err = textureLiveMasks(answer, rng)
	for i := range s.phases {
		s.phases[i] = rng.Float64() * 2 * math.Pi
	}
	return s, err
}

func (s textureScene) pose(i int, seconds float64) (float64, float64, float64) {
	p := s.phases[i]
	return 1.1 * math.Sin(seconds*.73+p), s.profile.Amplitude * math.Sin(seconds*s.profile.Frequency+p), 0
}

func (s textureScene) masks(seconds float64) candidateFrame {
	f := candidateFrame{Mode: "texture"}
	for i, source := range s.base.Glyphs {
		dx, dy, _ := s.pose(i, seconds)
		g := make([]uint8, candidatePixels)
		for y := 1; y < frameHeight-1; y++ {
			sy := int(math.Floor(float64(y) - dy + .5))
			if sy < 0 || sy >= frameHeight {
				continue
			}
			for x := max(1, 8+41*i); x < min(frameWidth-1, 51+41*i); x++ {
				sx := int(math.Floor(float64(x) - dx + .5))
				g[y*frameWidth+x] = source[sy*frameWidth+sx]
			}
		}
		f.Glyphs[i] = g
	}
	return f
}

const textureOmega = .383
const textureCenterY = 254.4

// Rigid material coordinates, never repeated warping of resampled pixels.
// Layers share spatial statistics; only their motion differs.
type textureMotion struct{ angle [letterCount + 1]float64 }

func (m *textureMotion) step(dt float64) {
	for i := range m.angle {
		m.angle[i] += textureOmega * dt
	}
}
func textureCenter(layer int) (float64, float64) {
	if layer == 0 {
		return 132, textureCenterY
	}
	return 29 + 41*float64(layer-1), -173.5
}
func (m textureMotion) material(layer int, x, y float64) (float64, float64) {
	cx, cy := textureCenter(layer)
	sn, cs := math.Sincos(m.angle[layer])
	x -= cx
	y -= cy
	return cx + cs*x + sn*y, cy - sn*x + cs*y
}
func (m textureMotion) world(layer int, x, y float64) (float64, float64) {
	cx, cy := textureCenter(layer)
	sn, cs := math.Sincos(m.angle[layer])
	x -= cx
	y -= cy
	return cx + cs*x - sn*y, cy + sn*x + cs*y
}

func textureHash(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

type textureParticle struct {
	next, generation int
	value            uint8
}

func textureCellSeed(seed uint64, layer, x, y int) uint64 {
	return textureHash(seed ^ uint64(int64(x))*0x9e3779b97f4a7c15 ^ uint64(int64(y))*0xd1b54a32d192ed03 ^ uint64(layer)*0x94d049bb133111eb)
}
func textureLifetime(key uint64, generation int) int {
	u := float64(textureHash(key^uint64(generation)*0x632be59bd9b4e019)>>11) * (1. / (1 << 53))
	return 1 + int(math.Log1p(-u)/math.Log(.87))
}
func textureAdvanceParticle(p textureParticle, key uint64, frame int) textureParticle {
	if p.next == 0 {
		p.next = textureLifetime(key, 1)
		p.generation = 1
		p.value = uint8(textureHash(key) & 1)
	}
	for p.next <= frame {
		p.value ^= 1
		p.generation++
		p.next += textureLifetime(key, p.generation)
	}
	return p
}
func textureBit(seed uint64, layer, x, y, frame int) uint8 {
	return textureAdvanceParticle(textureParticle{}, textureCellSeed(seed, layer, x, y), frame).value
}

type textureFlow struct {
	scene     textureScene
	seed      uint64
	motion    textureMotion
	frame     int
	particles [letterCount + 1]map[uint64]textureParticle
	mask      candidateFrame
	offsets   [letterCount][2]int
	bounds    [letterCount]image.Rectangle
	owners    []uint8
}

// Quantized translations often leave a glyph unchanged between frames. Cache
// only the current translated masks, and resolve ownership once per mask change.
func (f *textureFlow) currentMask() (candidateFrame, error) {
	changed := f.owners == nil
	for i, source := range f.scene.base.Glyphs {
		dx, dy, _ := f.scene.pose(i, float64(f.frame)/textureFPS)
		offset := [2]int{int(math.Floor(.5 - dx)), int(math.Floor(.5 - dy))}
		if f.mask.Glyphs[i] != nil && f.offsets[i] == offset {
			continue
		}
		changed = true
		f.offsets[i] = offset
		g := make([]uint8, candidatePixels)
		var box image.Rectangle
		for y := 1; y < frameHeight-1; y++ {
			sy := y + offset[1]
			if sy < 0 || sy >= frameHeight {
				continue
			}
			for x := max(1, 8+41*i); x < min(frameWidth-1, 51+41*i); x++ {
				v := source[sy*frameWidth+x+offset[0]]
				g[y*frameWidth+x] = v
				if v >= 128 {
					box = box.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		f.mask.Glyphs[i], f.bounds[i] = g, box
	}
	last := 0
	for _, box := range f.bounds {
		center := (box.Min.X + box.Max.X) / 2
		if box.Empty() || !box.In(image.Rect(2, 2, frameWidth-2, frameHeight-2)) || center <= last || box.Dx() > 54 {
			return f.mask, errTextureBounds
		}
		last = center
	}
	if changed {
		if f.owners == nil {
			f.owners = make([]uint8, candidatePixels)
		} else {
			clear(f.owners)
		}
		for i := letterCount - 1; i >= 0; i-- {
			box := f.bounds[i]
			for y := box.Min.Y; y < box.Max.Y; y++ {
				for x := box.Min.X; x < box.Max.X; x++ {
					p := y*frameWidth + x
					if f.mask.Glyphs[i][p] >= 128 {
						f.owners[p] = uint8(i + 1)
					}
				}
			}
		}
	}
	f.mask.Mode = "texture"
	return f.mask, nil
}

func (f *textureFlow) bit(layer, x, y int) uint8 {
	if f.particles[layer] == nil {
		f.particles[layer] = make(map[uint64]textureParticle)
	}
	cell := uint64(uint32(x)) | uint64(uint32(y))<<32
	p := f.particles[layer][cell]
	if p.next == 0 || p.next <= f.frame {
		p = textureAdvanceParticle(p, textureCellSeed(f.seed, layer, x, y), f.frame)
		f.particles[layer][cell] = p
	}
	return p.value
}

func newTextureFlow(answer, level string, seed uint64) (*textureFlow, error) {
	if _, ok := textureProfiles[level]; !ok || !validTextureAnswer(answer) {
		return nil, errRejected
	}
	s, err := newTextureScene(answer, level, rand.New(rand.NewPCG(seed, seed^0x4201face)))
	return &textureFlow{scene: s, seed: seed}, err
}
func textureOwner(f candidateFrame, x, y int) int {
	for i, g := range f.Glyphs {
		if g[y*frameWidth+x] >= 128 {
			return i + 1
		}
	}
	return 0
}
func (f *textureFlow) next(ctx context.Context) (*image.Paletted, candidateFrame, error) {
	if err := ctx.Err(); err != nil {
		return nil, candidateFrame{}, err
	}
	if f.frame > 0 {
		f.motion.step(1. / textureFPS)
	}
	mask, err := f.currentMask()
	if err != nil {
		return nil, mask, err
	}
	tile := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), textureLivePalette)
	var sn, cs [letterCount + 1]float64
	for i, a := range f.motion.angle {
		sn[i], cs[i] = math.Sincos(a)
	}
	for y := 0; y < frameHeight; y++ {
		for x := 0; x < frameWidth; x++ {
			owner := int(f.owners[y*frameWidth+x])
			cx, cy := textureCenter(owner)
			u, v := float64(x)+.5-cx, float64(y)+.5-cy
			sx, sy := cx+cs[owner]*u+sn[owner]*v, cy-sn[owner]*u+cs[owner]*v
			value := f.bit(owner, int(math.Floor(sx/2)), int(math.Floor(sy/2)))
			tile.Pix[y*frameWidth+x] = value
		}
	}
	f.frame++
	return tile, mask, nil
}

func renderTextureFlow(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, candidateFrame, error) {
	f, err := newTextureFlow(answer, level, seed)
	if err != nil {
		return nil, candidateFrame{}, err
	}
	atlas := image.NewPaletted(image.Rect(0, 0, textureColumns*frameWidth, textureRows*frameHeight), textureLivePalette)
	var first candidateFrame
	for i := range textureFrames {
		tile, mask, err := f.next(ctx)
		if err != nil {
			return nil, mask, err
		}
		if i == 0 {
			first = mask
		}
		texturePutTile(atlas, tile, i)
	}
	return atlas, first, nil
}
