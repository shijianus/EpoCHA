// Frozen copy of texture_visual.go at 6c8d8eb; keep independent from ongoing Texture work.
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

const frozenTextureMode = "texture-r041"
const frozenTextureAlphabet = "34679ACDEFGHJKMNPQRTUVWXY"

func validFrozenTextureAnswer(answer string) bool {
	return len(answer) == letterCount && !strings.ContainsFunc(answer, func(r rune) bool {
		return !strings.ContainsRune(frozenTextureAlphabet, r)
	})
}

func sampleFrozenTextureAnswer() (string, error) {
	var answer [letterCount]byte
	for i := range answer {
		answer[i] = frozenTextureAlphabet[pick(len(frozenTextureAlphabet))]
	}
	return string(answer[:]), nil
}

const (
	frozenTextureVersion     = "r041.1"
	frozenTextureDark        = 136
	frozenTextureLight       = 200
	frozenTextureGrain       = 2
	frozenTextureSpeed       = 2
	frozenTextureFPS         = 30
	frozenTextureFrames      = 30
	frozenTextureColumns     = 4
	frozenTextureRows        = (frozenTextureFrames + frozenTextureColumns - 1) / frozenTextureColumns
	frozenTextureNoiseWidth  = frameWidth / frozenTextureGrain
	frozenTextureNoiseHeight = frameHeight / frozenTextureGrain
	frozenTextureLineWidth   = 2.2
)

// The static outline uses the very same ink/paper pair as the motion field.
// No masks, seeds, flow labels or uncomposited layers leave the server.
var frozenTexturePalette = color.Palette{
	color.RGBA{frozenTextureDark, frozenTextureDark, frozenTextureDark, 255},
	color.RGBA{frozenTextureLight, frozenTextureLight, frozenTextureLight, 255},
}

var errFrozenTextureBounds = errors.New("frozenTexture layout out of bounds")

func frozenTextureInkBounds(m *image.Alpha) image.Rectangle {
	var box image.Rectangle
	for y := m.Rect.Min.Y; y < m.Rect.Max.Y; y++ {
		for x := m.Rect.Min.X; x < m.Rect.Max.X; x++ {
			if m.AlphaAt(x, y).A >= 128 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

func frozenTextureLayout(answer string, rng *rand.Rand, static bool) (candidateFrame, error) {
	f := candidateFrame{Mode: "frozenTexture"}
	if !validFrozenTextureAnswer(answer) {
		return f, errRejected
	}
	pool, err := fogMaskPool()
	if err != nil {
		return f, err
	}
	rotation, offset := 5., 2.
	if static {
		rotation, offset = 14, .12*62
	}
	for i, c := range answer {
		// The first two approved faces are Go Mono Bold and Go Bold, both sans.
		src := pool[strings.IndexRune(fogAlphabet, c)][rng.IntN(2)].sharp
		box := frozenTextureInkBounds(src)
		if box.Empty() {
			return f, errFrozenTextureBounds
		}
		cx, cy := 29.+41*float64(i), 48.+offset*(2*rng.Float64()-1)
		angle := rotation * (2*rng.Float64() - 1) * math.Pi / 180
		sin, cos := math.Sincos(angle)
		phase := rng.Float64() * 2 * math.Pi
		sx, sy := float64(box.Dx())/34, float64(box.Dy())/62
		g := make([]uint8, candidatePixels)
		for y := range frameHeight {
			for x := range frameWidth {
				dx, dy := float64(x)+.5-cx, float64(y)+.5-cy
				dx -= .7 * math.Sin(dy/16+phase)
				u, v := cos*dx+sin*dy, -sin*dx+cos*dy
				a := sampleFogAlpha(src, float64(box.Min.X+box.Max.X)/2+u*sx, float64(box.Min.Y+box.Max.Y)/2+v*sy)
				g[y*frameWidth+x] = uint8(255*a + .5)
			}
		}
		f.Glyphs[i] = g
	}
	return f, nil
}

func frozenTextureMasks(answer string, rng *rand.Rand) (candidateFrame, error) {
	return frozenTextureLayout(answer, rng, false)
}

// Geometry guards deliberately do not require single-frame glyph contrast.
func validateFrozenTexture(f candidateFrame) string {
	last := 0
	for _, g := range f.Glyphs {
		if len(g) != candidatePixels {
			return "frozenTexture-mask"
		}
		m := &image.Alpha{Pix: g, Stride: frameWidth, Rect: image.Rect(0, 0, frameWidth, frameHeight)}
		box := frozenTextureInkBounds(m)
		if box.Empty() || !box.In(image.Rect(2, 2, frameWidth-2, frameHeight-2)) {
			return "frozenTexture-bounds"
		}
		center := (box.Min.X + box.Max.X) / 2
		if center <= last || box.Dx() > 54 {
			return "frozenTexture-order"
		}
		last = center
	}
	return ""
}

func newFrozenTextureNoise(rng *rand.Rand) []uint8 {
	f := make([]uint8, frozenTextureNoiseWidth*frozenTextureNoiseHeight)
	for i := range f {
		f[i] = uint8(rng.IntN(2))
	}
	return f
}

func refreshFrozenTextureNoise(f []uint8, rng *rand.Rand) int {
	n := 0
	for i := range f {
		if rng.IntN(5) == 0 {
			f[i] = uint8(rng.IntN(2))
			n++
		}
	}
	return n
}

func frozenTextureTile(atlas *image.Paletted, index int) *image.Paletted {
	out := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), atlas.Palette)
	ox, oy := index%frozenTextureColumns*frameWidth, index/frozenTextureColumns*frameHeight
	for y := range frameHeight {
		copy(out.Pix[y*out.Stride:(y+1)*out.Stride], atlas.Pix[(oy+y)*atlas.Stride+ox:(oy+y)*atlas.Stride+ox+frameWidth])
	}
	return out
}

func frozenTexturePutTile(atlas, tile *image.Paletted, index int) {
	ox, oy := index%frozenTextureColumns*frameWidth, index/frozenTextureColumns*frameHeight
	for y := range frameHeight {
		copy(atlas.Pix[(oy+y)*atlas.Stride+ox:(oy+y)*atlas.Stride+ox+frameWidth], tile.Pix[y*tile.Stride:(y+1)*tile.Stride])
	}
}

func renderFrozenTextureContext(ctx context.Context, answer string, seed uint64) (*image.Paletted, candidateFrame, error) {
	if err := ctx.Err(); err != nil {
		return nil, candidateFrame{}, err
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x4101face))
	f, err := frozenTextureMasks(answer, rng)
	if err != nil {
		return nil, f, err
	}
	if validateFrozenTexture(f) != "" {
		return nil, f, errFrozenTextureBounds
	}
	// Sample the smooth mask at native resolution, then assign a whole 2px
	// noise particle. Cutting a particle at the mask edge creates a spatial
	// contrast seam even when all pixel marginals remain fair binary samples.
	owner := make([]uint8, candidatePixels)
	for i, g := range f.Glyphs {
		for y := 0; y < frameHeight; y += frozenTextureGrain {
			for x := 0; x < frameWidth; x += frozenTextureGrain {
				coverage := 0
				for dy := range frozenTextureGrain {
					for dx := range frozenTextureGrain {
						coverage += int(g[(y+dy)*frameWidth+x+dx])
					}
				}
				if coverage == 0 || rng.IntN(255*frozenTextureGrain*frozenTextureGrain) >= coverage {
					continue
				}
				for dy := range frozenTextureGrain {
					for dx := range frozenTextureGrain {
						owner[(y+dy)*frameWidth+x+dx] = uint8(i + 1)
					}
				}
			}
		}
	}
	var fields [letterCount + 1][]uint8
	for i := range fields {
		fields[i] = newFrozenTextureNoise(rng)
	}
	// Every vector has length one grain. No stationary background or region.
	flows := [letterCount + 1]image.Point{{-1, 0}, {1, 0}, {0, 1}, {0, -1}, {1, 0}, {0, 1}, {0, -1}}
	atlas := image.NewPaletted(image.Rect(0, 0, frozenTextureColumns*frameWidth, frozenTextureRows*frameHeight), frozenTexturePalette)
	for frame := range frozenTextureFrames {
		if err := ctx.Err(); err != nil {
			return nil, f, err
		}
		if frame > 0 {
			for _, field := range fields {
				refreshFrozenTextureNoise(field, rng)
			}
		}
		tile := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), frozenTexturePalette)
		for p, layer := range owner {
			v := flows[layer]
			x := (p%frameWidth/frozenTextureGrain - frame*v.X + frozenTextureFrames*frozenTextureNoiseWidth) % frozenTextureNoiseWidth
			y := (p/frameWidth/frozenTextureGrain - frame*v.Y + frozenTextureFrames*frozenTextureNoiseHeight) % frozenTextureNoiseHeight
			tile.Pix[p] = fields[layer][y*frozenTextureNoiseWidth+x]
		}
		frozenTexturePutTile(atlas, tile, frame)
	}
	// Padding tiles are independent noise, never an easier rendition of the
	// same answer. The static engine is used only for offline comparison.
	for index := frozenTextureFrames; index < frozenTextureColumns*frozenTextureRows; index++ {
		tile := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), frozenTexturePalette)
		for p := range tile.Pix {
			tile.Pix[p] = uint8(rng.IntN(2))
		}
		frozenTexturePutTile(atlas, tile, index)
	}
	return atlas, f, nil
}

func renderFrozenTexture(answer string, seed uint64) (*image.Paletted, candidateFrame, error) {
	return renderFrozenTextureContext(context.Background(), answer, seed)
}

func frozenTextureAtlas(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, renderReport, error) {
	report := renderReport{Reasons: map[string]int{}}
	if level != "enhanced" || !validFrozenTextureAnswer(answer) {
		return nil, report, errRejected
	}
	for attempt := range 4 {
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		report.Attempts++
		atlas, _, err := renderFrozenTextureContext(ctx, answer, seed+uint64(attempt)*0x9e3779b97f4a7c15)
		if errors.Is(err, errFrozenTextureBounds) {
			report.Reasons["frozenTexture-bounds"]++
			continue
		}
		return atlas, report, err
	}
	return nil, report, errors.New("frozenTexture quality rejected")
}
