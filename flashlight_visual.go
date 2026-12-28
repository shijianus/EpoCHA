package main

import (
	"context"
	"crypto/rand"
	"image"
	"image/color"
	"math"
	prng "math/rand/v2"
	"strings"
)

const (
	flashlightVersion = "r040.1"
	flashlightTile    = 56
	flashlightSide    = flashlightTile * letterCount
)

func flashlightAtlas(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, renderReport, error) {
	var report renderReport
	if level != "hell" || !validTextAnswer(answer) {
		return nil, report, errRejected
	}
	if err := ctx.Err(); err != nil {
		return nil, report, err
	}
	pool, err := fogMaskPool()
	if err != nil {
		return nil, report, err
	}
	rng := prng.New(prng.NewPCG(seed, seed^0x40fa51))
	rows := flashlightRows(rng)
	if rows == nil {
		return nil, report, errRejected
	}
	report.Attempts = 1
	// Two bits per sample keep even incompressible, independent grain within
	// the existing 64 KiB PNG limit. Neither plate is a clear backing image.
	const side = flashlightSide
	palette := color.Palette{color.Gray{Y: 0}, color.Gray{Y: 85}, color.Gray{Y: 170}, color.Gray{Y: 255}}
	atlas := image.NewPaletted(image.Rect(0, 0, 2*side, side), palette)
	noise := make([]byte, side*side/4)
	if _, err := rand.Read(noise); err != nil {
		return nil, report, err
	}
	for y := range side {
		line := atlas.Pix[y*atlas.Stride : (y+1)*atlas.Stride]
		for x := range side {
			line[x] = (noise[(y*side+x)/4] >> (2 * (x % 4))) & 3
		}
		copy(line[side:], line[:side])
	}
	for col, char := range answer {
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		style := rng.IntN(3)
		if ambiguousFogChar(byte(char)) {
			style = 0
		}
		mask := pool[strings.IndexRune(fogAlphabet, char)][style]
		tile := image.Pt(side+col*flashlightTile, rows[col]*flashlightTile)
		if !flashlightGlyph(atlas, tile, mask, rng) {
			return nil, report, errRejected
		}
	}
	return atlas, report, nil
}

func flashlightRows(rng *prng.Rand) []int {
	// A permutation separates both projections. Avoid diagonal neighbors too,
	// so centering the beam on one letter doesn't light up a second letter.
	for range 128 {
		rows := rng.Perm(letterCount)
		spaced := true
		for i := 1; i < len(rows); i++ {
			if d := rows[i] - rows[i-1]; d == 1 || d == -1 {
				spaced = false
				break
			}
		}
		if spaced {
			return rows
		}
	}
	return nil
}

func flashlightGlyph(atlas *image.Paletted, tile image.Point, mask fogMask, rng *prng.Rand) bool {
	// Use a fixed em instead of stretching lowercase letters to cap height.
	// Two faint reference strokes remain visible when no neighbor is lit.
	const size, baseline, capLine = 64, 47, 17
	var ink [size][size]uint8
	sin, cos := math.Sincos((rng.Float64() - .5) * .17)
	phase := rng.Float64() * 2 * math.Pi
	center := float64(mask.sharp.Rect.Dx()-1) / 2
	var box image.Rectangle
	strong := 0
	for y := range size {
		dy := float64(y - size/2)
		warp := .55 * math.Sin(.21*dy+phase)
		for x := range size {
			dx := float64(x - size/2)
			u := center + (cos*dx+sin*dy+warp)/.74
			v := mask.baseline + (cos*dy-sin*dx-15)/.74
			value := uint8(3*sampleFogAlpha(mask.sharp, u, v) + .5)
			if value == 0 {
				continue
			}
			ink[y][x] = value
			box = box.Union(image.Rect(x, y, x+1, y+1))
			if value >= 2 {
				strong++
			}
		}
	}
	if strong < 40 || !box.In(image.Rect(6, 1, size-1, size-1)) {
		return false
	}
	box.Min.X -= 6
	box.Min.Y = min(box.Min.Y, capLine)
	box.Max.Y = max(box.Max.Y, baseline+1)
	for x := box.Min.X; x < box.Min.X+4; x++ {
		ink[capLine][x], ink[baseline][x] = 1, 1
	}
	// Leave at least three empty pixels even after quantization and warping.
	const margin = 3
	if box.Dx() > flashlightTile-2*margin || box.Dy() > flashlightTile-2*margin {
		return false
	}
	offset := func(width int) int {
		return margin + int(rng.Float64()*float64(flashlightTile-2*margin-width+1))
	}
	origin := tile.Add(image.Pt(offset(box.Dx()), offset(box.Dy()))).Sub(box.Min)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			atlas.Pix[atlas.PixOffset(origin.X+x, origin.Y+y)] ^= ink[y][x]
		}
	}
	return true
}
