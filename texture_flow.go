package main

import (
	"context"
	"image"
	"math/rand/v2"
)

type textureProfile struct {
	Amplitude, Frequency, Refresh float64
	TTL                           int64
}

var textureProfiles = map[string]textureProfile{
	"classic": {8, 1, .033, 30}, "easy": {8, 1, .033, 30}, "standard": {8, 1, .033, 28}, "enhanced": {8, 1, .033, 26}, "hell": {8, 1, .033, 25},
}

type textureScene struct {
	base          candidateFrame
	phase         int
	profile       textureProfile
	answer, level string
}

func newTextureScene(answer, level string, rng *rand.Rand) (textureScene, error) {
	s := textureScene{profile: textureProfiles[level], phase: rng.IntN(20), answer: answer, level: level}
	var err error
	s.base, err = textureLiveMasks(answer, rng)
	return s, err
}

// Closed integer path: one logical cell per three frames, no resampling.
func (s textureScene) drift(frame int) int {
	k := (frame/3 + s.phase) % 20
	if k > 10 {
		k = 20 - k
	}
	return k - 5
}
func (s textureScene) pose(_ int, seconds float64) (float64, float64, float64) {
	frame := int(seconds*textureFPS + .000001)
	return float64(2 * max(-4, min(4, s.drift(frame+15)))), float64(2 * s.drift(frame)), 0
}
func (s textureScene) masks(seconds float64) candidateFrame {
	f := candidateFrame{Mode: "texture"}
	px, py, _ := s.pose(0, seconds)
	dx, dy := int(px), int(py)
	for i, source := range s.base.Glyphs {
		g := make([]uint8, candidatePixels)
		for y := 0; y < frameHeight; y++ {
			sy := y - dy
			if sy >= 0 && sy < frameHeight {
				x0, x1 := max(0, dx), min(frameWidth, frameWidth+dx)
				copy(g[y*frameWidth+x0:y*frameWidth+x1], source[sy*frameWidth+x0-dx:sy*frameWidth+x1-dx])
			}
		}
		f.Glyphs[i] = g
	}
	return f
}

const textureLayers = letterCount + 4

type textureMotion struct {
	offsets [textureLayers][2]int
	frame   int
}

func textureVelocity(frame, layer int) (int, int) {
	v := [4][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}}[(frame%textureFrames)/15]
	x, y := v[0], v[1]
	if layer == 0 {
		return x, y
	}
	switch layer % 3 {
	case 0:
		return -x, -y
	case 1:
		return -y, x
	default:
		return y, -x
	}
}
func (m *textureMotion) step(_ float64) {
	for i := range m.offsets {
		x, y := textureVelocity(m.frame, i)
		m.offsets[i][0] += x
		m.offsets[i][1] += y
	}
	m.frame++
}
func (m textureMotion) material(layer int, x, y float64) (float64, float64) {
	return x - float64(2*m.offsets[layer][0]), y - float64(2*m.offsets[layer][1])
}
func (m textureMotion) world(layer int, x, y float64) (float64, float64) {
	return x + float64(2*m.offsets[layer][0]), y + float64(2*m.offsets[layer][1])
}
func textureHash(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}
func textureCellSeed(seed uint64, layer, x, y int) uint64 {
	x = (x%textureNoiseWidth + textureNoiseWidth) % textureNoiseWidth
	y = (y%textureNoiseHeight + textureNoiseHeight) % textureNoiseHeight
	return textureHash(seed ^ uint64(x)*0x9e3779b97f4a7c15 ^ uint64(y)*0xd1b54a32d192ed03 ^ uint64(layer)*0x94d049bb133111eb)
}

// 90% of cells toggle twice per cycle, 30 frames apart: actual flip rate 3%.
// Balanced 2x2 logical blocks share the same six equiprobable patterns in every
// material. This limits low-frequency luminance drift without adding colors.
// Closed flips avoid a loop reset; grain remains exactly 2x2 physical pixels.
func textureBit(seed uint64, layer, x, y, frame int) uint8 {
	x = (x%textureNoiseWidth + textureNoiseWidth) % textureNoiseWidth
	y = (y%textureNoiseHeight + textureNoiseHeight) % textureNoiseHeight
	k := textureCellSeed(seed, layer, x/2, y/2)
	patterns := [6]uint8{3, 5, 6, 9, 10, 12}
	pattern := patterns[textureHash(k^0x582fbd39)%6]
	v := (pattern >> uint((y%2)*2+x%2)) & 1
	if textureHash(k^0x42bb061e)%10 != 0 && (frame+int(textureHash(k^0x99ec2785)%60))%60 < 30 {
		v ^= 1
	}
	return v
}

type textureFlow struct {
	scene     textureScene
	seed      uint64
	motion    textureMotion
	frame     int
	owners    []uint8
	transport []uint8
	attempts  int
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
func (f *textureFlow) currentMask() (candidateFrame, error) {
	mask := f.scene.masks(float64(f.frame) / textureFPS)
	if validateTexture(mask) != "" {
		return mask, errTextureBounds
	}
	f.owners = make([]uint8, textureNoiseWidth*textureNoiseHeight)
	for y := 0; y < textureNoiseHeight; y++ {
		for x := 0; x < textureNoiseWidth; x++ {
			f.owners[y*textureNoiseWidth+x] = uint8(textureOwner(mask, x*2, y*2))
		}
	}
	// Three narrow rods use independent materials, preserving letter ownership.
	for i := 0; i < 3; i++ {
		d := (f.frame/3 + i*7) % 20
		if d > 10 {
			d = 20 - d
		}
		x0, y0, w, h := 18+42*i, 2+d/3, 14, 3
		if i == 1 {
			x0, y0, w, h = 40, 17+d, 3, 12
		}
		if i == 2 {
			y0 = textureNoiseHeight - 6 - d/3
		}
		for y := y0; y < min(y0+h, textureNoiseHeight); y++ {
			for x := x0; x < min(x0+w, textureNoiseWidth); x++ {
				p := y*textureNoiseWidth + x
				if f.owners[p] == 0 {
					f.owners[p] = uint8(letterCount + 1 + i)
				}
			}
		}
	}
	return mask, nil
}
func (f *textureFlow) bit(layer, x, y int) uint8 { return textureBit(f.seed, layer, x, y, f.frame) }
func (f *textureFlow) next(ctx context.Context) (*image.Paletted, candidateFrame, error) {
	if err := ctx.Err(); err != nil {
		return nil, candidateFrame{}, err
	}
	if f.transport == nil {
		if err := f.prepareTransport(ctx); err != nil {
			return nil, candidateFrame{}, err
		}
	}
	if f.frame > 0 {
		f.motion.step(1. / textureFPS)
	}
	mask, err := f.currentMask()
	if err != nil {
		return nil, mask, err
	}
	tile := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), textureLivePalette)
	for y := 0; y < textureNoiseHeight; y++ {
		for x := 0; x < textureNoiseWidth; x++ {
			v := f.transport[(f.frame%textureFrames)*textureNoiseWidth*textureNoiseHeight+y*textureNoiseWidth+x]
			p := 2*y*tile.Stride + 2*x
			tile.Pix[p] = v
			tile.Pix[p+1] = v
			tile.Pix[p+tile.Stride] = v
			tile.Pix[p+tile.Stride+1] = v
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
