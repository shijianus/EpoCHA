package main

import (
	"errors"
	"image"
	"image/color"
	"math"
	"strings"
)

const (
	fogUpper           = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	fogLower           = "abcdefghijklmnopqrstuvwxyz"
	fogDigits          = "0123456789"
	fogAlphabet        = fogUpper + fogLower + fogDigits
	fogInstruction     = "从左到右输入六位字符，区分大小写。"
	textureAlphabet    = "34679ACDEFGHJKMNPQRTUVWXY"
	textureInstruction = "从左到右输入六位大写字母或数字（不区分大小写）。"
)

func validFogAnswer(answer string) bool {
	const legacyUpper = "ABDEFHJKLMNPQRTUWY"
	const legacyLower = "abdefghjmnrty"
	const legacyDigits = "23456789"
	return len(answer) == letterCount &&
		!strings.ContainsFunc(answer, func(r rune) bool { return !strings.ContainsRune(legacyUpper+legacyLower+legacyDigits, r) }) &&
		strings.ContainsAny(answer, legacyUpper) && strings.ContainsAny(answer, legacyLower) && strings.ContainsAny(answer, legacyDigits)
}

func validTextAnswer(answer string) bool {
	if validTextureAnswer(answer) {
		return true
	}
	return len(answer) == letterCount &&
		!strings.ContainsFunc(answer, func(r rune) bool { return !strings.ContainsRune(fogAlphabet, r) }) &&
		strings.ContainsAny(answer, fogUpper) && strings.ContainsAny(answer, fogLower) && strings.ContainsAny(answer, fogDigits)
}

// Fold ASCII only. Unicode lookalikes and whitespace remain invalid.
func normalizeCleanText(answer string) (string, bool) {
	if len(answer) != letterCount {
		return "", false
	}
	b := []byte(answer)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	result := string(b)
	return result, validTextureAnswer(result)
}
func validTextureAnswer(answer string) bool {
	return len(answer) == letterCount && !strings.ContainsFunc(answer, func(r rune) bool {
		return !strings.ContainsRune(textureAlphabet, r)
	})
}

// Old version-3 rows may contain 8. Keep their exact, case-folded HMAC
// verification usable while new generation uses only the 25-character pool.
func validTextureResponse(answer string) bool {
	return len(answer) == letterCount && !strings.ContainsFunc(answer, func(r rune) bool {
		return !strings.ContainsRune(textureAlphabet+"8", r)
	})
}

func sampleTextureAnswer() (string, error) {
	var chars [letterCount]byte
	for range 24 {
		for i := range chars {
			chars[i] = textureAlphabet[pick(len(textureAlphabet))]
		}
		if validTextureAnswer(string(chars[:])) {
			return string(chars[:]), nil
		}
	}
	return "", errors.New("could not sample texture characters")
}

var veilPalette = func() color.Palette {
	palette := make(color.Palette, 14)
	for i := range palette {
		shade := uint8(119 + i*8)
		palette[i] = color.RGBA{R: shade - 6, G: shade, B: shade + 8, A: 255}
	}
	return palette
}()

func generateVeiledLetters(level string) (generated, error) {
	return generateTextRecognition(level)
}

func generateTextRecognition(level string) (generated, error) {
	return generateCurrentTextRecognition(level, textRecognitionAtlas)
}

// Current clean-pool sampling may choose several wide capitals together.
// Retain every historical layout guard and resample the whole answer on a
// rejected layout, as the other live visual modes already do. Bounded only;
// historical atlas rendering and archived fixtures remain unchanged.
func generateCurrentTextRecognition(level string, render func(string, string, func(int) int) *image.Paletted) (generated, error) {
	if _, ok := challengeWork[level]; !ok {
		return generated{}, errors.New("invalid text level")
	}
	for range 4 {
		answer, err := sampleTextureAnswer()
		if err != nil {
			return generated{}, err
		}
		if atlas := render(answer, level, pick); atlas != nil {
			return encodeFogLetters(atlas, answer)
		}
	}
	return generated{}, errors.New("text asset outside its bounds")
}

func sampleTextAnswer() (string, error) {
	var chars [letterCount]byte
	for range 24 {
		for i := range chars {
			chars[i] = fogAlphabet[pick(len(fogAlphabet))]
		}
		if validTextAnswer(string(chars[:])) {
			return string(chars[:]), nil
		}
	}
	return "", errors.New("could not sample mixed fog characters")
}

func textRecognitionAtlas(answer, level string, sample func(int) int) *image.Paletted {
	if !validTextAnswer(answer) {
		return nil
	}
	if _, ok := challengeWork[level]; !ok {
		return nil
	}
	if level == "hell" {
		return segmentationAtlas(answer, segmentationGroups[6], sample)
	}
	pool, err := fogMaskPool()
	if err != nil {
		return nil
	}
	for range 4 {
		var atlas *image.Paletted
		switch level {
		case "classic":
			atlas = classicTextAtlas(answer, pool, sample)
		default:
			profile := fogProfiles[level]
			atlas = fogLetterAtlas(planFog(answer, profile, pool, sample), profile)
		}
		if atlas != nil {
			return atlas
		}
	}
	return nil
}

func encodeFogLetters(atlas *image.Paletted, answer string) (generated, error) {
	g, err := encodeLetters(atlas, answer)
	g.instruction = fogInstruction
	return g, err
}

func classicFogAtlas(answer string, pool [len(fogAlphabet)][]fogMask) *image.Paletted {
	return classicTextAtlas(answer, pool, pick)
}

func classicTextAtlas(answer string, pool [len(fogAlphabet)][]fogMask, sample func(int) int) *image.Paletted {
	var glyphs [letterCount]movingGlyph
	phase := func() float64 { return float64(sample(1024)) * math.Pi / 512 }
	for i, char := range answer {
		styles := pool[strings.IndexRune(fogAlphabet, char)]
		mask := styles[sample(3)]
		w, h := float64(mask.sharp.Rect.Dx()), float64(mask.sharp.Rect.Dy())
		glyphs[i] = movingGlyph{
			mask: mask.sharp, width: min(30, .95*w), height: .95 * h,
			offset: int(65 + .95*(h/2-mask.baseline) - 48),
			tilt:   float64(sample(13)-6) / 100, phase: phase(),
		}
	}
	atlas := classicLetterAtlas(&glyphs, phase(), phase(), .48)
	atlas.Palette = textClassicPalette
	return atlas
}

var textClassicPalette = color.Palette{
	color.RGBA{225, 230, 239, 255}, color.RGBA{220, 225, 234, 255},
	color.RGBA{193, 203, 217, 255}, color.RGBA{183, 199, 213, 255},
	color.RGBA{169, 189, 207, 255}, color.RGBA{150, 177, 200, 255},
	color.RGBA{165, 184, 200, 255}, color.RGBA{124, 153, 177, 255},
	color.RGBA{49, 77, 108, 255}, color.RGBA{68, 96, 125, 255},
	color.RGBA{100, 133, 161, 255}, color.RGBA{78, 112, 144, 255},
}

func veiledLetterAtlas(glyphs *[letterCount]movingGlyph, weave, ripple, gain float64) *image.Paletted {
	atlas := image.NewPaletted(image.Rect(0, 0, frameWidth*frameColumns, frameHeight*frameRows), veilPalette)
	for frame := 0; frame < frameColumns*frameRows; frame++ {
		phase := 2 * math.Pi * float64(frame) / (frameColumns * frameRows)
		x, y := frame%frameColumns*frameWidth, frame/frameColumns*frameHeight
		renderVeiledLetterFrame(atlas, x, y, glyphs, phase, weave, ripple, gain)
	}
	return atlas
}

func renderVeiledLetterFrame(dst *image.Paletted, x0, y0 int, glyphs *[letterCount]movingGlyph, phase, weave, ripple, gain float64) {
	var paper [frameWidth * frameHeight]float32
	var wash [frameWidth * frameHeight]float32
	var grain, ribbon, over, under [frameWidth]float64
	var fold [frameHeight]float64
	for x := range grain {
		u := float64(x)
		grain[x] = 10*math.Sin(u/36+weave+phase) + 4*math.Sin(u/15+ripple-phase)
		ribbon[x] = 7*math.Sin(u/30+ripple-phase) + .25*u
		over[x] = 35 + 18*math.Sin(u/37+weave-phase) + 7*math.Sin(u/19+ripple+phase)
		under[x] = 66 + 13*math.Sin(u/30+ripple+phase) + 6*math.Sin(u/21+weave-phase)
	}
	for y := range fold {
		v := float64(y)
		fold[y] = v*.61 + 15*math.Sin(v/16+weave+phase) + 6*math.Sin(v/9+ripple-phase)
	}
	for y := 0; y < frameHeight; y++ {
		row := dst.PixOffset(x0, y0+y)
		v := float64(y)
		for x := 0; x < frameWidth; x++ {
			// The field spans the paper and the ink, so brightness and colour do
			// not give the two layers separate ranges.
			ridge := math.Abs(math.Mod(v+grain[x]+108, 27) - 13.5)
			fibre := math.Abs(math.Mod(v+ribbon[x]+119, 17) - 8.5)
			vertical := math.Abs(math.Mod(float64(x)+fold[y]+135, 45) - 22.5)
			band := min(math.Abs(v-over[x]), math.Abs(v-under[x]), vertical)
			cover := max(0, 1-band/(3.5*gain))
			tone := 214 - max(0, 7-ridge)*2.9 - max(0, 3-fibre)*3.7 - 34*cover
			pos := y*frameWidth + x
			paper[pos], wash[pos] = float32(tone), float32(cover)
			dst.Pix[row+x] = veilShade(tone)
		}
	}

	strength := gain * (.48 + .42*(1-math.Cos(phase))/2)
	for i, glyph := range glyphs {
		mask := glyph.mask
		wobble := phase + glyph.phase
		cx := float64(32+40*i) + 2.0*math.Sin(wobble)
		cy := 48 + float64(glyph.offset) + 4.5*math.Sin(wobble+weave)
		angle := glyph.tilt + .13*strength*math.Sin(wobble)
		sin, cos := math.Sincos(angle)
		sy := float64(mask.Rect.Dy()) / glyph.height
		width := glyph.width * (1 + .09*math.Sin(wobble))
		sx := max(sy, float64(mask.Rect.Dx())/width)
		for y := 10; y < frameHeight-10; y++ {
			dy := float64(y) - cy
			bend := strength * (5.5*math.Sin(dy/10+wobble) + 2.2*math.Sin(dy/5+weave-phase))
			row := dst.PixOffset(x0, y0+y)
			for x := max(4, 7+40*i); x < min(frameWidth-4, 57+40*i); x++ {
				dx := float64(x) - cx
				mx := int(math.Floor((cos*dx+sin*dy-bend)*sx + float64(mask.Rect.Dx())/2))
				lift := 1.8 * strength * math.Sin((dx+dy)/6+wobble)
				my := int(math.Floor((cos*dy-sin*dx+lift)*sy + float64(mask.Rect.Dy())/2))
				alpha := mask.AlphaAt(mx, my).A
				if alpha == 0 {
					continue
				}
				pos := y*frameWidth + x
				localInk := 52 + 9*math.Sin((float64(y)+ribbon[x])/5.6+wobble) - 24*float64(wash[pos])
				tone := float64(paper[pos]) - localInk*float64(alpha)/255
				dst.Pix[row+x] = min(dst.Pix[row+x], veilShade(tone))
			}
		}
	}
}

func veilShade(luma float64) uint8 {
	return uint8(min(len(veilPalette)-1, max(0, int(math.Round((luma-119)/8)))))
}
