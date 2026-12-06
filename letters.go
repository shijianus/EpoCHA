package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	letterCount  = 6
	frameWidth   = 264
	frameHeight  = 96
	frameColumns = 4
	frameRows    = 3
)

// A face is not safe for concurrent drawing. Rasterize the alphabet once;
// per-challenge variation then samples immutable ink masks.
var letterMasks = sync.OnceValues(func() ([26]*image.Alpha, error) {
	var masks [26]*image.Alpha
	f, err := opentype.Parse(gomonobold.TTF)
	if err != nil {
		return masks, err
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 61, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return masks, err
	}
	defer face.Close()
	for i := range masks {
		r := rune('A' + i)
		b, _, ok := face.GlyphBounds(r)
		if !ok {
			return masks, errors.New("missing letter glyph")
		}
		im := image.NewAlpha(image.Rect(0, 0, b.Max.X.Ceil()-b.Min.X.Floor()+2, b.Max.Y.Ceil()-b.Min.Y.Floor()+2))
		d := font.Drawer{Dst: im, Src: image.White, Face: face, Dot: fixed.P(1-b.Min.X.Floor(), 1-b.Min.Y.Floor())}
		d.DrawString(string(r))
		masks[i] = im
	}
	return masks, nil
})

const (
	letterPaper = iota
	letterPaperShade
	letterFiber
	letterEngraving
	letterThreadEdge
	letterThread
	letterOffsetInk
	letterInkEdge
	letterInk
	letterInkLight
	letterOverprintEdge
	letterOverprint
)

var letterPalette = color.Palette{
	letterPaper:         color.RGBA{250, 247, 237, 255},
	letterPaperShade:    color.RGBA{244, 240, 227, 255},
	letterFiber:         color.RGBA{228, 223, 208, 255},
	letterEngraving:     color.RGBA{203, 218, 210, 255},
	letterThreadEdge:    color.RGBA{230, 166, 159, 255},
	letterThread:        color.RGBA{202, 105, 104, 255},
	letterOffsetInk:     color.RGBA{175, 198, 193, 255},
	letterInkEdge:       color.RGBA{134, 166, 171, 255},
	letterInk:           color.RGBA{45, 80, 95, 255},
	letterInkLight:      color.RGBA{65, 103, 116, 255},
	letterOverprintEdge: color.RGBA{130, 94, 103, 255},
	letterOverprint:     color.RGBA{135, 75, 89, 255},
}

type movingGlyph struct {
	mask                *image.Alpha
	tilt, phase, height float64
	width               float64
	offset              int
}

func randomPhase() float64 { return float64(pick(1024)) * (2 * math.Pi / 1024) }

func generateLetters(level string) (generated, error) {
	masks, err := letterMasks()
	if err != nil {
		return generated{}, err
	}
	var answer [letterCount]byte
	var glyphs [letterCount]movingGlyph
	for i := range glyphs {
		n := pick(26)
		answer[i] = 'A' + byte(n)
		glyphs[i] = movingGlyph{
			mask: masks[n], tilt: float64(pick(21)-10) / 100, phase: randomPhase(),
			height: float64(43 + pick(7)), width: float64(26 + pick(5)), offset: pick(9) - 4,
		}
	}
	gain := map[string]float64{"easy": 0.8, "standard": 1, "enhanced": 1.2}[level]
	weave, ripple := randomPhase(), randomPhase()
	return encodeLetters(classicLetterAtlas(&glyphs, weave, ripple, gain), string(answer[:]))
}

func classicLetterAtlas(glyphs *[letterCount]movingGlyph, weave, ripple, gain float64) *image.Paletted {
	atlas := image.NewPaletted(image.Rect(0, 0, frameWidth*frameColumns, frameHeight*frameRows), letterPalette)
	for frame := 0; frame < frameColumns*frameRows; frame++ {
		phase := 2 * math.Pi * float64(frame) / (frameColumns * frameRows)
		x0, y0 := frame%frameColumns*frameWidth, frame/frameColumns*frameHeight
		renderLetterFrame(atlas, x0, y0, glyphs, phase, weave, ripple, gain)
	}
	return atlas
}

func encodeLetters(atlas *image.Paletted, answer string) (generated, error) {
	var g generated
	var buf bytes.Buffer
	if err := png.Encode(&buf, atlas); err != nil {
		return g, err
	}
	if buf.Len() > 65536 {
		return g, errors.New("asset budget exceeded")
	}
	g.mime = "image/png"
	g.image = base64.StdEncoding.EncodeToString(buf.Bytes())
	g.answer = answer
	g.instruction = "从左到右输入图中的六个字母，大小写均可。"
	return g, nil
}

func renderLetterFrame(dst *image.Paletted, x0, y0 int, glyphs *[letterCount]movingGlyph, phase, weave, ripple, gain float64) {
	var grain, hatch, upper, middle, lower [frameWidth]float64
	var arc [frameHeight]float64
	for x := range grain {
		u := float64(x)
		grain[x] = 8*math.Sin(u/29+weave+phase) + 3*math.Sin(u/13+ripple-phase)
		hatch[x] = 5*math.Sin(u/22+ripple-phase) + u*.24
		upper[x] = 25 + 13*math.Sin(u/42+weave+phase) + 7*math.Sin(u/23+ripple-phase)
		middle[x] = 48 + 23*math.Sin(u/53+ripple-phase) + 5*math.Sin(u/16+weave+phase)
		lower[x] = 69 + 13*math.Sin(u/35+weave-phase) + 6*math.Sin(u/24+ripple+phase)
	}
	for y := range arc {
		v := float64(y)
		arc[y] = v*.58 + 17*math.Sin(v/19+weave+phase) + 6*math.Sin(v/11+ripple-phase)
	}
	for y := 0; y < frameHeight; y++ {
		row := dst.PixOffset(x0, y0+y)
		v := float64(y)
		for x := 0; x < frameWidth; x++ {
			grainBand := int(v+grain[x]+120) % 16
			hatchBand := int(v+hatch[x]+120) % 19
			filament := math.Abs(math.Mod(float64(x)+arc[y]+68, 68) - 34)
			thread := min(filament, math.Abs(v-upper[x]), math.Abs(v-middle[x]), math.Abs(v-lower[x]))
			ink := uint8(letterPaper)
			switch {
			case thread < .75*gain:
				ink = letterThread
			case thread < 1.55*gain:
				ink = letterThreadEdge
			case grainBand == 0 && hatchBand < 11:
				ink = letterFiber
			case hatchBand == 0 && grainBand > 7:
				ink = letterEngraving
			case grainBand < 4 || hatchBand == 1:
				ink = letterPaperShade
			}
			dst.Pix[row+x] = ink
		}
	}
	// Frame zero also serves as the reduced-motion still.
	distortion := gain * (.28 + .72*(1-math.Cos(phase))/2)
	for i, g := range glyphs {
		m := g.mask
		wobble := phase + g.phase
		drift := 1.5 * math.Sin(wobble)
		cx := float64(32+40*i) + drift
		cy := 48 + float64(g.offset) + 4*math.Sin(wobble)
		sy := float64(m.Rect.Dy()) / g.height
		width := g.width * (1 + .07*math.Sin(wobble))
		sx := max(sy, float64(m.Rect.Dx())/width)
		halfWidth := float64(m.Rect.Dx()) / (2 * sx)
		// Keep the full stroke inside its cell even when two broad letters bend toward each other.
		bendLimit := 18 - halfWidth - math.Abs(drift)
		lean := g.tilt + .10*distortion*math.Sin(wobble)
		for y := 10; y < frameHeight-10; y++ {
			dy := float64(y) - cy
			warp := dy*lean + distortion*(7*math.Sin(dy/12+phase+weave)+3*math.Sin(dy/8-wobble))
			warp = bendLimit * math.Tanh(warp/bendLimit)
			row := dst.PixOffset(x0, y0+y)
			for x := 12 + 40*i; x < 52+40*i; x++ {
				dx := float64(x) - cx
				mx := int(math.Floor((dx-warp)*sx + float64(m.Rect.Dx())/2))
				my := int(math.Floor((dy-dx*lean)*sy + float64(m.Rect.Dy())/2))
				a := m.AlphaAt(mx, my).A
				paper := dst.Pix[row+x]
				// Use the very same curve on both sides of the glyph boundary.
				switch {
				case a >= 96 && paper == letterThread:
					dst.Pix[row+x] = letterOverprint
				case a >= 96 && paper == letterThreadEdge:
					dst.Pix[row+x] = letterOverprintEdge
				case a >= 96 && int(float64(y)+hatch[x]+120)%19 < 6:
					dst.Pix[row+x] = letterInkLight
				case a >= 96:
					dst.Pix[row+x] = letterInk
				case paper == letterThread || paper == letterThreadEdge:
				case a >= 36:
					dst.Pix[row+x] = letterInkEdge
				case m.AlphaAt(mx-2, my-2).A >= 128:
					dst.Pix[row+x] = letterOffsetInk
				}
			}
		}
	}
}

// Reject Unicode case folding (e.g. long s and Kelvin sign) and separators.
func foldedLetters(s string) string {
	if len(s) != letterCount {
		return ""
	}
	var out [letterCount]byte
	for i := range out {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c < 'A' || c > 'Z' {
			return ""
		}
		out[i] = c
	}
	return string(out[:])
}
