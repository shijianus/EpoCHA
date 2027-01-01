package main

func textureCoverage(f candidateFrame) []bool {
	inside := make([]bool, candidatePixels)
	for _, glyph := range f.Glyphs {
		for p, a := range glyph {
			inside[p] = inside[p] || a >= 128
		}
	}
	return inside
}
