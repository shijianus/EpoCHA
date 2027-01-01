package main

import (
	"context"
	"image"
	"math"
	"math/rand/v2"
)

// Configuration, not a measured human difficulty calibration. Speed is px/s,
// amplitude px, period seconds, refresh probability per 1/30 s, TTL seconds.
type textureProfile struct {
	Speed, Amplitude, Frequency, Refresh float64
	TTL                                  int64
}

var textureProfiles = map[string]textureProfile{
	"classic":  {48, 5.5, 1.0, .20, 30},
	"easy":     {48, 6, .95, .22, 30},
	"standard": {48, 6.5, .85, .24, 28},
	"enhanced": {48, 7, .75, .27, 26},
	"hell":     {48, 8, .65, .30, 25},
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
	s.base, err = textureMasks(answer, rng)
	for i := range s.phases {
		s.phases[i] = rng.Float64() * 2 * math.Pi
	}
	return s, err
}

func (s textureScene) pose(i int, seconds float64) (float64, float64, float64) {
	p := s.phases[i]
	// Adjacent horizontal phases are intentionally shared; independent vertical
	// phases/frequencies provide swimming without destroying reading order.
	x := math.Sin(seconds*math.Pi+s.phase) + 2*math.Sin(seconds*math.Pi+p) + .15*math.Sin(seconds*2*math.Pi+p*float64(i+1))
	y := .8*math.Sin(seconds*math.Pi+s.phase) + s.profile.Amplitude*math.Sin(seconds*math.Pi+p)
	angle := (8 * math.Pi / 180) * math.Sin(seconds*math.Pi+p)
	return x, y, angle
}

// No scene, masks, per-character coordinates or seed enter a public DTO.
// A future authorized frame stream can reuse this server-only scene.
func (s textureScene) masks(seconds float64) candidateFrame {
	f := candidateFrame{Mode: "texture"}
	for i, source := range s.base.Glyphs {
		dx, dy, angle := s.pose(i, seconds)
		cx := 29. + 41*float64(i)
		sn, cs := math.Sincos(angle)
		im := &image.Alpha{Pix: source, Stride: frameWidth, Rect: image.Rect(0, 0, frameWidth, frameHeight)}
		g := make([]uint8, candidatePixels)
		for y := 1; y < frameHeight-1; y++ {
			wave := .7 * math.Sin(float64(y)/15+seconds*math.Pi+s.phases[i])
			for x := max(1, int(cx)-25); x < min(frameWidth-1, int(cx)+26); x++ {
				u, v := float64(x)+.5-cx-dx, float64(y)+.5-48-dy
				// Inverse smooth rotation, breathing and wave; reduced envelope
				// reserves room for every extremum rather than clipping at edges.
				bx := cx + (cs*u+sn*v-wave)/.78
				by := 48 + (-sn*u+cs*v)/(.77+.015*math.Sin(seconds*math.Pi+s.phases[i]))
				g[y*frameWidth+x] = uint8(255*sampleFogAlpha(im, bx, by) + .5)
			}
		}
		f.Glyphs[i] = g
	}
	return f
}

// Each row roll followed by each column roll is a bijection, even when the
// shifts vary across space/time. Unlike arbitrary nearest-neighbor warping,
// it cannot duplicate source bits and introduce density/variance contours.
func textureAdvect(field []uint8, layer int, seconds float64, profile textureProfile, phase float64, residualX, residualY []float64) {
	w, h := textureNoiseWidth, textureNoiseHeight
	tmp := make([]uint8, len(field))
	// Smooth phase modulation, no shared translation component.
 turn := .65 * math.Sin(2*math.Pi*seconds/profile.Frequency+phase)
 sign, orthogonal := 1., 0.
 if layer > 0 { sign = -1; orthogonal = float64(layer%3)*math.Pi/2 }
	for y := range h {
		residualX[y] += sign * 4 * (2/math.Pi) * math.Asin(math.Sin(float64(y)*.55+turn+phase+orthogonal))
		shift := int(math.Round(residualX[y]))
		residualX[y] -= float64(shift)
		for x := range w {
			tmp[y*w+x] = field[y*w+(x-shift+4*w)%w]
		}
	}
	for x := range w {
		residualY[x] += sign * 4 * (2/math.Pi) * math.Asin(math.Cos(float64(x)*.35-turn+phase-orthogonal))
		shift := int(math.Round(residualY[x]))
		residualY[x] -= float64(shift)
		for y := range h {
			field[y*w+x] = tmp[((y-shift+4*h)%h)*w+x]
		}
	}
}

func renderTextureFlow(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, candidateFrame, error) {
	profile, ok := textureProfiles[level]
	if !ok || !validTextureAnswer(answer) {
		return nil, candidateFrame{}, errRejected
	}
	if err := ctx.Err(); err != nil {
		return nil, candidateFrame{}, err
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x4201face))
	scene, err := newTextureScene(answer, level, rng)
	if err != nil {
		return nil, candidateFrame{}, err
	}
	atlas := image.NewPaletted(image.Rect(0, 0, textureColumns*frameWidth, textureRows*frameHeight), texturePalette)
	var fields [letterCount + 1][]uint8
	var rx, ry [letterCount + 1][]float64
	for i := range fields {
		fields[i] = newTextureNoise(rng)
		rx[i] = make([]float64, textureNoiseHeight)
		ry[i] = make([]float64, textureNoiseWidth)
	}
	var first candidateFrame
	for frame := range textureFrames {
		if err := ctx.Err(); err != nil {
			return nil, first, err
		}
		seconds := float64(frame) / textureFPS
		f := scene.masks(seconds)
		if validateTexture(f) != "" {
			return nil, f, errTextureBounds
		}
		if frame == 0 {
			first = f
		}
		if frame > 0 {
			for i, field := range fields {
				textureAdvect(field, i, seconds, profile, scene.phase, rx[i], ry[i])
				for p := range field {
					if rng.Float64() < profile.Refresh {
						field[p] = uint8(rng.IntN(2))
					}
				}
			}
		}
		tile := image.NewPaletted(image.Rect(0, 0, frameWidth, frameHeight), texturePalette)
		for y := 0; y < frameHeight; y += textureGrain {
			for x := 0; x < frameWidth; x += textureGrain {
				owner := 0
				for i, g := range f.Glyphs {
					coverage := 0
					for yy := range textureGrain {
						for xx := range textureGrain {
							coverage += int(g[(y+yy)*frameWidth+x+xx])
						}
					}
					if coverage > 0 && rng.IntN(255*textureGrain*textureGrain) < coverage {
						owner = i + 1
					}
				}
				value := fields[owner][y/textureGrain*textureNoiseWidth+x/textureGrain]
				for yy := range textureGrain {
					for xx := range textureGrain {
						tile.Pix[(y+yy)*frameWidth+x+xx] = value
					}
				}
			}
		}
		texturePutTile(atlas, tile, frame)
	}
	return atlas, first, nil
}
