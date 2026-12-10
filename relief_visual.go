package main

import (
	"context"
	"errors"
	"image"
	"image/color"
	"math"
)

const reliefVersion = "r032.1"

func renderReliefFrame(scene adaptiveScene) adaptiveFrame {
	// Reuse the measured glyphs and protected-feature masks, without changing the
	// historical compositor or turning its evidence into measurements of this one.
	frame := renderAdaptiveFrame(scene, 0)
	for y := 0; y < 96; y++ {
		for x := 0; x < 264; x++ {
			xf, yf := float64(x), float64(y)
			center := 48 + 7*math.Sin(xf/83+scene.phase) + 2*math.Sin(xf/137-scene.phase)
			bottom := 80 + 3*math.Sin(xf/97-scene.phase*.7)
			// A continuous fold crosses the body of the letters. Crossing their
			// terminals made the first development sheet look accidentally clipped.
			end := math.Max(0, math.Abs(xf-132)-105) / 22
			taper := math.Sqrt(math.Max(0, 1-end*end))
			mid := (center + bottom) / 2
			top, base := mid-(mid-center)*taper, mid+(bottom-mid)*taper
			bg := uint8(0)
			back := 24 + 10*math.Sin(xf/109+scene.phase+1.3)
			if yf > back && yf < back+13 {
				bg = 1
			}
			if yf > 72+7*math.Sin(xf/97+scene.phase) {
				bg = 1
			}
			if taper > 0 && yf >= top && yf < base {
				bg = 10
				if yf < top+5 {
					bg = 9
				}
				if yf > base-4 {
					bg = 11
				}
				if yf < top+1 {
					bg = 8
				}
			} else if taper > 0 && yf >= base && yf < base+1.5 {
				bg = 3
			}
			p := y*264 + x
			frame.background[p] = bg
			frame.image.Pix[p] = bg
		}
	}
	for _, layer := range frame.layers {
		for p, alpha := range layer.ink {
			if alpha == 0 {
				continue
			}
			bg := frame.background[p]
			ink := uint8(11)
			if bg >= 8 {
				ink = 0
			}
			frame.image.Pix[p] = uint8(adaptivePalette.Index(candidateBlend(adaptivePalette[bg].(color.RGBA), adaptivePalette[ink].(color.RGBA), float64(alpha)/255)))
		}
	}
	return frame
}

func validateRelief(frame adaptiveFrame) string {
	if reason := validateAdaptive(frame); reason != "" {
		return reason
	}
	positive, negative := 0, 0
	for _, layer := range frame.layers {
		for p, alpha := range layer.ink {
			if alpha < 180 {
				continue
			}
			if frame.background[p] >= 8 {
				negative++
			} else {
				positive++
			}
		}
	}
	// Both polarities must materially contribute to the actual glyphs, rather
	// than accepting a carrier that misses them and silently becomes plain text.
	if positive < 45 || negative < 90 {
		return "polarity-support"
	}
	return ""
}

func reliefAtlas(ctx context.Context, answer, level string, seed uint64) (*image.Paletted, renderReport, error) {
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
		frame := renderReliefFrame(scene)
		if reason := validateRelief(frame); reason != "" {
			report.Reasons[reason]++
			continue
		}
		return frame.image, report, nil
	}
	return nil, report, errors.New("visual quality rejected")
}
