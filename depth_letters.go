package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"time"
)

const (
	depthAlphabet             = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	depthCount                = 4
	depthTravel               = 8
	depthSlices               = 5
	depthPixels               = frameWidth * frameHeight
	depthNoiseBytes           = (depthSlices + 1) * depthPixels / 8
	depthVerifierVersion byte = 3
	depthAnswerPurpose        = "answer/depth-letters-v1"
)

var depthLettersType = catalogItem{
	"depth-letters", "三维扰字", "观察点阵里浮起的四个字符，从左到右输入。",
	"随机点纹理、挤出字面和运动视差", "text", "experimental-visual", "实验题型",
}

func normalizeDepthAnswer(answer string) (string, bool) {
	if len(answer) != depthCount {
		return "", false
	}
	var normalized [depthCount]byte
	for i := range depthCount {
		b := answer[i]
		if 'a' <= b && b <= 'z' {
			b -= 'a' - 'A'
		}
		if strings.IndexByte(depthAlphabet, b) < 0 {
			return "", false
		}
		normalized[i] = b
	}
	return string(normalized[:]), true
}

func depthMask(answer string) (*image.Alpha, error) {
	if normalized, ok := normalizeDepthAnswer(answer); !ok || normalized != answer {
		return nil, errRejected
	}
	pool, err := fogMaskPool()
	if err != nil {
		return nil, err
	}
	mask := image.NewAlpha(image.Rect(0, 0, frameWidth, frameHeight))
	const cell = frameWidth / depthCount
	for i, char := range answer {
		glyph := pool[strings.IndexRune(fogAlphabet, char)][1].sharp
		// Fit the actual ink, not the font's advance or its optical padding.
		var ink image.Rectangle
		for y := range glyph.Rect.Dy() {
			for x := range glyph.Rect.Dx() {
				if glyph.AlphaAt(x, y).A >= 128 {
					ink = ink.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if ink.Empty() {
			return nil, errRejected
		}
		const width, height = 46, 62
		left := i*cell + (cell-width)/2
		top := (frameHeight - height) / 2
		for y := range height {
			v := ink.Min.Y + (2*y+1)*ink.Dy()/(2*height)
			for x := range width {
				u := ink.Min.X + (2*x+1)*ink.Dx()/(2*width)
				if glyph.AlphaAt(u, v).A >= 128 {
					mask.Pix[mask.PixOffset(left+x, top+y)] = 255
				}
			}
		}
	}
	return mask, nil
}

// Parallel rays through the extrusion, front to back. Each layer is an
// integer translation into a disjoint random plane, so no two pixels of
// one view can share a bit. Only the same surface across views keeps it.
func depthSource(mask *image.Alpha, x, y, view int) int {
	for slice := depthSlices; slice > 0; slice-- {
		shift := view * (depthTravel - depthSlices + slice) / depthTravel
		u := x - shift
		if u >= 0 && u < frameWidth && mask.Pix[y*frameWidth+u] != 0 {
			return slice*depthPixels + y*frameWidth + u
		}
	}
	return y*frameWidth + (x+view+frameWidth)%frameWidth
}

func renderDepthFrames(ctx context.Context, mask *image.Alpha, noise []byte) ([]string, error) {
	if len(noise) != depthNoiseBytes || mask == nil || mask.Rect != image.Rect(0, 0, frameWidth, frameHeight) || mask.Stride != frameWidth {
		return nil, errRejected
	}
	frame := image.NewPaletted(mask.Rect, color.Palette{
		color.RGBA{21, 59, 83, 255}, color.RGBA{201, 239, 237, 255},
	})
	// Random bits don't benefit from compression. Keep each PNG a separate,
	// constant-size asset; there is no poster, atlas or clear fallback.
	encoder := png.Encoder{CompressionLevel: png.NoCompression}
	frames := make([]string, 0, 2*depthTravel+1)
	var buf bytes.Buffer
	total := 0
	for view := -depthTravel; view <= depthTravel; view++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for y := range frameHeight {
			for x := range frameWidth {
				src := depthSource(mask, x, y, view)
				frame.Pix[y*frameWidth+x] = noise[src/8] >> (src % 8) & 1
			}
		}
		buf.Reset()
		if err := encoder.Encode(&buf, frame); err != nil {
			return nil, err
		}
		total += buf.Len()
		if total > 65536 {
			return nil, errRejected
		}
		frames = append(frames, base64.StdEncoding.EncodeToString(buf.Bytes()))
	}
	return frames, nil
}

func generateDepthLetters(ctx context.Context) (generated, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var answer [depthCount]byte
	for i := range answer {
		answer[i] = depthAlphabet[pick(len(depthAlphabet))]
	}
	mask, err := depthMask(string(answer[:]))
	if err != nil {
		return generated{}, err
	}
	noise := make([]byte, depthNoiseBytes)
	if _, err = rand.Read(noise); err != nil {
		return generated{}, err
	}
	frames, err := renderDepthFrames(ctx, mask, noise)
	if err != nil {
		return generated{}, err
	}
	return generated{instruction: "观察浮起的四位字符，不区分大小写。", answer: string(answer[:]), frames: frames, mime: "image/png"}, nil
}
