package main

import (
	"context"
	"crypto/rand"
	"errors"
	"image"
	"image/color"
)

const slideVersion = "r039.1"

func slideAtlas(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, renderReport, error) {
	report := renderReport{Reasons: map[string]int{}}
	if level != "hell" {
		return nil, report, errRejected
	}
	for attempt := 0; attempt < 4; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		report.Attempts++
		scene, err := planAdaptive(answer, "adaptive-negative", level, seed+uint64(attempt)*0x9e3779b97f4a7c15)
		if err != nil {
			return nil, report, err
		}
		// Keep the measured layout, without refraction or automatic motion.
		scene.mode = "slide"
		frame := renderAdaptiveFrame(scene, 0)
		if reason := validateAdaptive(frame); reason != "" {
			report.Reasons[reason]++
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, report, err
		}
		return slidePlates(frame.image), report, nil
	}
	return nil, report, errors.New("slide quality rejected")
}

func slidePlates(frame *image.Paletted) *image.Paletted {
	// Repeating each nibble lets Canvas combine the decoded channels losslessly.
	// Both plates are public; the moving aperture is a display effect only.
	palette := make(color.Palette, 16)
	for i := range palette {
		palette[i] = color.Gray{Y: uint8(i * 17)}
	}
	atlas := image.NewPaletted(image.Rect(0, 0, 2*frameWidth, frameHeight), palette)
	for y := range frameHeight {
		row := atlas.Pix[y*atlas.Stride : (y+1)*atlas.Stride]
		rand.Read(row[:frameWidth])
		for x := range frameWidth {
			row[x] &= 15
			row[x+frameWidth] = row[x] ^ frame.ColorIndexAt(x, y)
		}
	}
	return atlas
}
