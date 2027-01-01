package main

import (
	"context"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"
)

// Preserve the historical static palette/layout.
var textureLivePalette = color.Palette{color.RGBA{131, 131, 131, 255}, color.RGBA{205, 205, 205, 255}}

const textureChunkFrames = 16
const textureChunkRows = 4

func (g generated) imagePayloadBytes() int {
	total := pngPayloadBytes(g.image)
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
		for y := 16; y < 80; y++ {
			for x := 12 + 41*i; x < 46+41*i; x++ {
				sx := box.Min.X + int(math.Floor(float64(x-(12+41*i))*float64(box.Dx())/34))
				sy := box.Min.Y + int(math.Floor(float64(y-16)*float64(box.Dy())/64))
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
		for y := 16; y < 80; y++ {
			for x := 10 + 41*i; x < 48+41*i; x++ {
				for yy := max(16, y-2); yy <= min(79, y+2); yy++ {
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

// Each chunk retains the 64KiB bound. Only final composited pixels are public.
func generateTextureSequence(ctx context.Context, answer, level string, seed uint64) (generated, error) {
	g := generated{answer: answer, mime: "image/png", instruction: textureInstruction}
	f, err := newTextureFlow(answer, level, seed)
	if err != nil {
		return g, err
	}
	g.textureFrames = int(textureProfiles[level].TTL) * textureFPS
	total := 0
	for start := 0; start < g.textureFrames; start += textureChunkFrames {
		atlas := image.NewPaletted(image.Rect(0, 0, textureColumns*frameWidth, textureChunkRows*frameHeight), textureLivePalette)
		for i := 0; i < textureChunkFrames && start+i < g.textureFrames; i++ {
			tile, _, err := f.next(ctx)
			if err != nil {
				return generated{}, err
			}
			texturePutTile(atlas, tile, i)
		}
		chunk, err := encodeLetters(atlas, answer)
		if err != nil {
			return generated{}, err
		}
		total += pngPayloadBytes(chunk.image)
		if total > 4*1024*1024 {
			return generated{}, errRejected
		}
		if start == 0 {
			g.image = chunk.image
		} else {
			g.textureImages = append(g.textureImages, chunk.image)
		}
	}
	g.renderReport = renderReport{Attempts: 1}
	return g, nil
}
