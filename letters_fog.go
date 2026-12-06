package main

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type fogProfile struct {
	rotation, offset, jitter, warp float64
	defocus, haze, wash            float64
	modeWeights                    [5]int
}

var fogProfiles = map[string]fogProfile{
	"easy":     {rotation: .13, offset: 3, jitter: 2, warp: 1.7, defocus: .90, haze: 22, wash: .32, modeWeights: [5]int{70, 5, 5, 15, 5}},
	"standard": {rotation: .21, offset: 4, jitter: 4, warp: 2.5, defocus: 1.45, haze: 27, wash: .46, modeWeights: [5]int{35, 20, 15, 15, 15}},
	"enhanced": {rotation: .30, offset: 5, jitter: 5, warp: 3.3, defocus: 1.88, haze: 31, wash: .54, modeWeights: [5]int{26, 24, 16, 17, 17}},
}

const (
	fogSolid = iota
	fogOutline
	fogDouble
	fogPartial
	fogBroken
)

type fogMask struct {
	sharp, soft, diffuse *image.Alpha
	baseline             float64
}

var fogMaskPool = sync.OnceValues(func() ([len(fogAlphabet)][]fogMask, error) {
	var pool [len(fogAlphabet)][]fogMask
	for _, data := range [][]byte{gomonobold.TTF, gobold.TTF, gomedium.TTF} {
		face, err := opentype.Parse(data)
		if err != nil {
			return pool, err
		}
		raster, err := opentype.NewFace(face, &opentype.FaceOptions{Size: 55, DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return pool, err
		}
		for i, char := range fogAlphabet {
			b, _, ok := raster.GlyphBounds(char)
			if !ok {
				raster.Close()
				return pool, errors.New("missing fog character glyph")
			}
			const pad = 5
			x, y := b.Min.X.Floor(), b.Min.Y.Floor()
			mask := image.NewAlpha(image.Rect(0, 0, b.Max.X.Ceil()-x+2*pad, b.Max.Y.Ceil()-y+2*pad))
			d := font.Drawer{Dst: mask, Src: image.White, Face: raster, Dot: fixed.P(pad-x, pad-y)}
			d.DrawString(string(char))
			pool[i] = append(pool[i], newFogMask(mask, float64(pad-y)))
		}
		raster.Close()
	}
	brush := veilBrushGlyphs()
	for i, char := range fogUpper {
		for _, source := range brush[char-'A'] {
			const pad = 4
			mask := image.NewAlpha(image.Rect(0, 0, source.Rect.Dx()+2*pad, source.Rect.Dy()+2*pad))
			draw.Draw(mask, source.Rect.Add(image.Pt(pad, pad)), source, image.Point{}, draw.Src)
			pool[i] = append(pool[i], newFogMask(mask, float64(source.Rect.Dy()+pad-3)))
		}
	}
	return pool, nil
})

func newFogMask(sharp *image.Alpha, baseline float64) fogMask {
	soft := softenFogMask(sharp)
	return fogMask{sharp: sharp, soft: soft, diffuse: softenFogMask(soft), baseline: baseline}
}

func softenFogMask(mask *image.Alpha) *image.Alpha {
	soft := image.NewAlpha(mask.Rect)
	weights := [...]int{1, 4, 6, 4, 1}
	for y := 0; y < mask.Rect.Dy(); y++ {
		for x := 0; x < mask.Rect.Dx(); x++ {
			var sum int
			for j, wy := range weights {
				for i, wx := range weights {
					sum += wy * wx * int(mask.AlphaAt(x+i-2, y+j-2).A)
				}
			}
			soft.Pix[soft.PixOffset(x, y)] = uint8((sum + 128) / 256)
		}
	}
	return soft
}

type fogGlyph struct {
	mask                          fogMask
	x, baseline, sx, sy           float64
	tilt, shear, phase, warp, ink float64
	mode                          int
}

type fogScene struct {
	glyphs       [letterCount]fogGlyph
	phase, drift float64
}

func planFog(answer string, profile fogProfile, pool [len(fogAlphabet)][]fogMask, sample func(int) int) fogScene {
	signed := func() float64 { return (float64(sample(201)) - 100) / 100 }
	phase := func() float64 { return float64(sample(1024)) * math.Pi / 512 }
	scene := fogScene{phase: phase(), drift: phase()}
	for i, char := range answer {
		styles := pool[strings.IndexRune(fogAlphabet, char)]
		mask := styles[sample(len(styles))]
		size := 1 + .08*signed()
		glyph := fogGlyph{
			mask:     mask,
			x:        float64(32+40*i) + profile.jitter*signed(),
			baseline: 65 + profile.offset*signed(),
			sx:       size * (.92 + .09*signed()), sy: size * (1.03 + .09*signed()),
			tilt: profile.rotation * signed(), shear: .11 * signed(), phase: phase(),
			warp: profile.warp * (.8 + .2*signed()), ink: 59 + 7*signed(),
		}
		roll := sample(100)
		for mode, weight := range profile.modeWeights {
			roll -= weight
			if roll < 0 {
				glyph.mode = mode
				break
			}
		}
		scene.glyphs[i] = glyph
	}
	return scene
}

var fogPalette = func() color.Palette {
	palette := make(color.Palette, 16)
	for i := range palette {
		shade := uint8(121 + i*7)
		palette[i] = color.RGBA{R: shade - 5, G: shade, B: shade + 8, A: 255}
	}
	return palette
}()

func fogLetterAtlas(scene fogScene, profile fogProfile) *image.Paletted {
	atlas := image.NewPaletted(image.Rect(0, 0, frameWidth*frameColumns, frameHeight*frameRows), fogPalette)
	for frame := range frameColumns * frameRows {
		phase := 2 * math.Pi * float64(frame) / (frameColumns * frameRows)
		tile := image.Rect(frame%frameColumns*frameWidth, frame/frameColumns*frameHeight, (frame%frameColumns+1)*frameWidth, (frame/frameColumns+1)*frameHeight)
		if !renderFogFrame(atlas.SubImage(tile).(*image.Paletted), scene, profile, phase) {
			return nil
		}
	}
	return atlas
}

func renderFogFrame(tile *image.Paletted, scene fogScene, profile fogProfile, phase float64) bool {
	var paper, front, ink [frameHeight * frameWidth]float32
	var cloud, ribbon, mist, cross [frameWidth]float64
	for x := range cloud {
		u := float64(x)
		cloud[x] = 9*math.Sin(u/54+scene.phase+phase) + 5*math.Sin(u/28+scene.drift-phase)
		ribbon[x] = 43 + 23*math.Sin(u/53+scene.phase-phase) + 11*math.Sin(u/24+scene.drift+phase)
		mist[x] = 44 + 18*math.Sin(u/38+scene.drift+phase) + 8*math.Cos(u/17+scene.phase-phase)
		cross[x] = 58 - 16*math.Sin(u/51+scene.drift-2*phase) + 7*math.Cos(u/25+scene.phase+phase)
	}
	for y := range frameHeight {
		v := float64(y)
		light := 208 + 7*math.Sin(v/18+scene.drift-phase)
		for x := range frameWidth {
			back := fogFalloff(v-ribbon[x], 29) + .58*fogFalloff(v-cross[x]-13, 22)
			veil := .74*fogFalloff(v-mist[x], 15) + .58*fogFalloff(v-cross[x], 11)
			i := y*frameWidth + x
			paper[i] = float32(light + cloud[x] - profile.haze*back)
			front[i] = float32(min(1, veil))
		}
	}
	for _, glyph := range scene.glyphs {
		if !paintFogInk(&ink, &front, glyph, profile, phase) {
			return false
		}
	}
	for y := range frameHeight {
		row := tile.PixOffset(tile.Rect.Min.X, tile.Rect.Min.Y+y)
		for x := range frameWidth {
			i := y*frameWidth + x
			tone := float64(paper[i]) + 17*float64(front[i]) - float64(ink[i])*(1-profile.wash*float64(front[i]))
			tile.Pix[row+x] = uint8(min(15, max(0, int(math.Round((tone-121)/7)))))
		}
	}
	return true
}

func fogFalloff(distance, radius float64) float64 {
	weight := max(0, 1-math.Abs(distance)/radius)
	return weight * weight * (3 - 2*weight)
}

func paintFogInk(ink, front *[frameHeight * frameWidth]float32, g fogGlyph, profile fogProfile, phase float64) bool {
	wave := phase + g.phase
	source := g.mask.sharp.Rect
	mx, my := float64(source.Dx()-1)/2, float64(source.Dy()-1)/2
	cx := g.x + 1.5*math.Sin(wave)
	cy := g.baseline + (my-g.mask.baseline)*g.sy + 2*math.Cos(wave)
	sin, cos := math.Sincos(g.tilt + .065*math.Sin(wave))
	softMix := profile.defocus + .09*math.Cos(wave)
	halfWidth := math.Abs(cos)*mx*g.sx + (math.Abs(sin)+math.Abs(g.shear))*my*g.sy + g.warp + 5
	halfHeight := math.Abs(cos)*my*g.sy + math.Abs(sin)*mx*g.sx + 7
	support, visible := 0, 0
	for y := int(math.Floor(cy - halfHeight)); y <= int(math.Ceil(cy+halfHeight)); y++ {
		dy := float64(y) - cy
		bend := g.warp * math.Sin(dy/(9+2*math.Cos(g.phase))+wave)
		for x := int(math.Floor(cx - halfWidth)); x <= int(math.Ceil(cx+halfWidth)); x++ {
			dx := float64(x) - cx
			u := (cos*dx+sin*dy-g.shear*dy-bend)/g.sx + mx
			v := (cos*dy-sin*dx+1.6*math.Sin(dx/8+wave))/g.sy + my
			soft := sampleFogAlpha(g.mask.soft, u, v)
			diffuse := sampleFogAlpha(g.mask.diffuse, u, v)
			alpha := soft + max(0, softMix-1)*(diffuse-soft)
			if softMix < 1 {
				alpha += (1 - softMix) * (sampleFogAlpha(g.mask.sharp, u, v) - soft)
			}
			switch g.mode {
			case fogOutline:
				core := sampleFogAlpha(g.mask.sharp, u, v)
				alpha = .68*alpha + .54*max(0, diffuse-.70*core)
			case fogDouble:
				alpha = min(1, .82*alpha+.26*sampleFogAlpha(g.mask.diffuse, u-2.1, v+1.2))
			case fogPartial:
				alpha *= .73 + .27*fogFalloff(v-my, float64(source.Dy())*.42)
			case fogBroken:
				alpha *= 1 - .38*fogFalloff(v+.31*(u-mx)-my, 4.6)
			}
			depth := alpha * g.ink
			if x < 2 || x >= frameWidth-2 || y < 2 || y >= frameHeight-2 {
				if depth > 7 {
					return false
				}
				continue
			}
			i := y*frameWidth + x
			if depth >= 17 {
				support++
			}
			if depth*(1-profile.wash*float64(front[i])) >= 17 {
				visible++
			}
			ink[i] = max(ink[i], float32(depth))
		}
	}
	return visible >= 48 && visible*2 >= support
}

func sampleFogAlpha(mask *image.Alpha, x, y float64) float64 {
	if x < 0 || y < 0 || x >= float64(mask.Rect.Dx()-1) || y >= float64(mask.Rect.Dy()-1) {
		return 0
	}
	x0, y0 := int(x), int(y)
	dx, dy := x-float64(x0), y-float64(y0)
	i := mask.PixOffset(x0, y0)
	top := float64(mask.Pix[i])*(1-dx) + float64(mask.Pix[i+1])*dx
	i += mask.Stride
	bottom := float64(mask.Pix[i])*(1-dx) + float64(mask.Pix[i+1])*dx
	return (top*(1-dy) + bottom*dy) / 255
}
