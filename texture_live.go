package main

import (
	"context"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"
)

// Preserve the historical static palette/layout.
var textureLivePalette = color.Palette{color.RGBA{80, 88, 96, 255}, color.RGBA{226, 224, 216, 255}}

const textureChunkFrames = 16
const textureChunkRows = 4

func (g generated) imagePayloadBytes() int {
	total := pngPayloadBytes(g.image) + len(g.textureBits)
	for _, chunk := range g.textureImages {
		total += pngPayloadBytes(chunk)
	}
	return total
}

func textureLiveMasks(answer string, rng *rand.Rand) (candidateFrame, error) {
	f := candidateFrame{Mode: "texture"}
	if !validTextureAnswer(answer) {
		return f, errRejected
	}
	pool, err := fogMaskPool()
	if err != nil {
		return f, err
	}
	for i, c := range answer {
		src := pool[strings.IndexRune(fogAlphabet, c)][1].sharp // approved Go Bold sans
		box := textureInkBounds(src)
		if box.Empty() {
			return f, errTextureBounds
		}
		g := make([]uint8, candidatePixels)
		for y := 14; y < 82; y++ {
			for x := 12 + 41*i; x < 46+41*i; x++ {
				sx := box.Min.X + int(math.Floor(float64(x-(12+41*i))*float64(box.Dx())/34))
				sy := box.Min.Y + int(math.Floor(float64(y-14)*float64(box.Dy())/68))
				ink := uint8(0)
				for yy := -1; yy <= 1; yy++ {
					for xx := -1; xx <= 1; xx++ {
						ink = max(ink, src.AlphaAt(sx+xx, sy+yy).A)
					}
				}
				if ink >= 128 {
					g[y*frameWidth+x] = 255
				}
			}
		}
		bold := make([]uint8, candidatePixels)
		for y := 14; y < 82; y++ {
			for x := 10 + 41*i; x < 48+41*i; x++ {
				for yy := max(14, y-2); yy <= min(81, y+2); yy++ {
					for xx := max(0, x-2); xx <= min(frameWidth-1, x+2); xx++ {
						bold[y*frameWidth+x] = max(bold[y*frameWidth+x], g[yy*frameWidth+xx])
					}
				}
			}
		}
		f.Glyphs[i] = bold
	}
	return f, nil
}

// Final 1-bit logical cells only; no image codecs, base64, masks or seeds.
func generateTextureSequence(ctx context.Context, answer, level string, seed uint64) (generated, error) {
	g := generated{answer: answer, mime: textureBitsetMIME, instruction: textureInstruction, textureFrames: textureFrames}
	f, err := newTextureFlow(answer, level, seed)
	if err != nil {
		return generated{}, err
	}
	g.textureBits = make([]byte, textureFrames*textureFrameBytes)
	for frame := 0; frame < textureFrames; frame++ {
		tile, _, err := f.next(ctx)
		if err != nil {
			return generated{}, err
		}
		for y := 0; y < textureNoiseHeight; y++ {
			for x := 0; x < textureNoiseWidth; x++ {
				bit := y*textureNoiseWidth + x
				g.textureBits[frame*textureFrameBytes+bit/8] |= tile.ColorIndexAt(x*2, y*2) << uint(7-bit%8)
			}
		}
	}
	g.renderReport = renderReport{Attempts: 1}
	return g, nil
}
