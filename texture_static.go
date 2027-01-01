package main

import (
	"context"
	"image"
	"math"
	"math/rand/v2"
)

// Marching squares on the smooth mask gives subpixel contour segments,
// rather than a coarse grid or an erosion ring with uneven line width.
type textureSegment struct{ a, b [2]float64 }

func textureContours(g []uint8) []textureSegment {
	var segments []textureSegment
	for y := 0; y < frameHeight-1; y++ {
		for x := 0; x < frameWidth-1; x++ {
			points := [4][2]float64{{float64(x) + .5, float64(y) + .5}, {float64(x) + 1.5, float64(y) + .5}, {float64(x) + 1.5, float64(y) + 1.5}, {float64(x) + .5, float64(y) + 1.5}}
			values := [4]uint8{g[y*frameWidth+x], g[y*frameWidth+x+1], g[(y+1)*frameWidth+x+1], g[(y+1)*frameWidth+x]}
			var crossings [][2]float64
			for i, a := range values {
				j := (i + 1) % 4
				b := values[j]
				if (a >= 128) == (b >= 128) {
					continue
				}
				t := (127.5 - float64(a)) / (float64(b) - float64(a))
				crossings = append(crossings, [2]float64{points[i][0] + t*(points[j][0]-points[i][0]), points[i][1] + t*(points[j][1]-points[i][1])})
			}
			for i := 0; i+1 < len(crossings); i += 2 {
				segments = append(segments, textureSegment{crossings[i], crossings[i+1]})
			}
		}
	}
	return segments
}

func textureSegmentLength(s textureSegment) float64 { return math.Hypot(s.b[0]-s.a[0], s.b[1]-s.a[1]) }

// Join contour fragments in either orientation, including counter contours.
func texturePaths(segments []textureSegment) [][]textureSegment {
	var paths [][]textureSegment
	used := make([]bool, len(segments))
	for start, first := range segments {
		if used[start] {
			continue
		}
		used[start] = true
		path := []textureSegment{first}
		for {
			end := path[len(path)-1].b
			found := false
			for i, s := range segments {
				if used[i] {
					continue
				}
				if math.Hypot(s.a[0]-end[0], s.a[1]-end[1]) < .001 {
					path = append(path, s)
				} else if math.Hypot(s.b[0]-end[0], s.b[1]-end[1]) < .001 {
					path = append(path, textureSegment{s.b, s.a})
				} else {
					continue
				}
				used[i], found = true, true
				break
			}
			if !found {
				break
			}
		}
		paths = append(paths, path)
	}
	return paths
}

func textureStroke(mask *image.Alpha, s textureSegment) {
	// Butt caps keep the missing arc intervals open. Round caps on subpixel
	// fragments would fill the gaps back in and misstate the removal ratio.
	dx, dy := s.b[0]-s.a[0], s.b[1]-s.a[1]
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return
	}
	r := textureLineWidth / 2
	left, right := max(0, int(math.Floor(min(s.a[0], s.b[0])-r-1))), min(frameWidth, int(math.Ceil(max(s.a[0], s.b[0])+r+1)))
	top, bottom := max(0, int(math.Floor(min(s.a[1], s.b[1])-r-1))), min(frameHeight, int(math.Ceil(max(s.a[1], s.b[1])+r+1)))
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			px, py := float64(x)+.5-s.a[0], float64(y)+.5-s.a[1]
			t := (px*dx + py*dy) / l2
			if t < 0 || t > 1 {
				continue
			}
			d := math.Abs(px*dy-py*dx) / math.Sqrt(l2)
			a := uint8(255*min(1, max(0, r+.5-d)) + .5)
			p := y*mask.Stride + x
			mask.Pix[p] = max(mask.Pix[p], a)
		}
	}
}

func textureStatic(ctx context.Context, answer string, seed uint64) (*image.Paletted, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x4103face))
	f, err := textureLayout(answer, rng, true)
	if err != nil {
		return nil, err
	}
	if validateTexture(f) != "" {
		return nil, errTextureBounds
	}
	lines := image.NewAlpha(image.Rect(0, 0, frameWidth, frameHeight))
	// Same brush, radius, curvature scale and color for decoys and real outlines.
	for range 95 {
		x, y := rng.Float64()*frameWidth, rng.Float64()*frameHeight
		angle, curve := rng.Float64()*2*math.Pi, (rng.Float64()-.5)*.18
		length := 4. + 10*rng.Float64()
		previous := [2]float64{x, y}
		for step := 1.; step <= length; step++ {
			a := angle + curve*step
			next := [2]float64{previous[0] + math.Cos(a), previous[1] + math.Sin(a)}
			textureStroke(lines, textureSegment{previous, next})
			previous = next
		}
	}
	for _, g := range f.Glyphs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for _, path := range texturePaths(textureContours(g)) {
			var length float64
			for _, s := range path {
				length += textureSegmentLength(s)
			}
			if length == 0 {
				continue
			}
			// Every random 7–11px arc interval loses a contiguous 15–20%.
			period, phase := 7.+4*rng.Float64(), rng.Float64()
			gap := .15 + .05*rng.Float64()
			var at float64
			for _, s := range path {
				n := max(1, int(math.Ceil(textureSegmentLength(s)*4)))
				for i := range n {
					lo, hi := float64(i)/float64(n), float64(i+1)/float64(n)
					mid := at + (lo+hi)*.5*textureSegmentLength(s)
					if math.Mod(mid/period+phase, 1) < gap {
						continue
					}
					part := textureSegment{[2]float64{s.a[0] + lo*(s.b[0]-s.a[0]), s.a[1] + lo*(s.b[1]-s.a[1])}, [2]float64{s.a[0] + hi*(s.b[0]-s.a[0]), s.a[1] + hi*(s.b[1]-s.a[1])}}
					textureStroke(lines, part)
				}
				at += textureSegmentLength(s)
			}
		}
	}
	out := image.NewPaletted(lines.Bounds(), texturePalette)
	for p, a := range lines.Pix {
		if a < 128 {
			out.Pix[p] = 1
		}
	}
	return out, nil
}
