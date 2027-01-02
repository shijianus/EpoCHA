package main

import (
	"context"
	"math"
)

// Solve a closed, integer-only transport graph of the final visible pixels.
// Its private topology, masks and polarity choices never leave the server.
func textureTransportPixels(ctx context.Context, answer, level string, seed uint64) ([]uint8, textureScene, float64, error) {
	f, err := newTextureFlow(answer, level, seed)
	if err != nil {
		return nil, textureScene{}, 0, err
	}
	const cells = textureNoiseWidth * textureNoiseHeight
	const nodes = textureFrames * cells
	parent := make([]int, nodes)
	owners := make([][]uint8, textureFrames)
	masks := make([]candidateFrame, textureFrames)
	for frame := 0; frame < textureFrames; frame++ {
		if err := ctx.Err(); err != nil {
			return nil, textureScene{}, 0, err
		}
		f.frame = frame
		masks[frame], err = f.currentMask()
		if err != nil {
			return nil, textureScene{}, 0, err
		}
		owners[frame] = append([]uint8(nil), f.owners...)
		previous := (frame + textureFrames - 1) % textureFrames
		for p, owner := range f.owners {
			dx, dy := textureVelocity(previous, int(owner))
			x := (p%textureNoiseWidth - dx + textureNoiseWidth) % textureNoiseWidth
			y := (p/textureNoiseWidth - dy + textureNoiseHeight) % textureNoiseHeight
			parent[frame*cells+p] = previous*cells + y*textureNoiseWidth + x
		}
	}
	state, values := make([]uint8, nodes), make([]uint8, nodes)
	component := make([]int, nodes)
	components := 0
	flip := func(p int) uint8 {
		if textureHash(seed^uint64(p)*0xd1b54a32d192ed03^0x7215ba97)%10000 < 330 {
			return 1
		}
		return 0
	}
	path := make([]int, 0, textureFrames*2)
	for start := 0; start < nodes; start++ {
		if start%4096 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, textureScene{}, 0, err
			}
		}
		if state[start] != 0 {
			continue
		}
		path = path[:0]
		p := start
		for state[p] == 0 {
			state[p] = 1
			path = append(path, p)
			p = parent[p]
		}
		if state[p] == 1 {
			first := len(path) - 1
			for path[first] != p {
				first--
			}
			cycle := path[first:]
			anchor := int(textureHash(seed^uint64(p)^0x4635fbd2) % uint64(len(cycle)))
			root := cycle[anchor]
			values[root] = uint8(textureHash(seed^uint64(root)^0xa15736d1) & 1)
			component[root] = components
			components++
			state[root] = 2
			for k := 1; k < len(cycle); k++ {
				u := cycle[(anchor-k+len(cycle))%len(cycle)]
				values[u] = values[parent[u]] ^ flip(u)
				component[u] = component[parent[u]]
				state[u] = 2
			}
		}
		for i := len(path) - 1; i >= 0; i-- {
			u := path[i]
			if state[u] != 2 {
				values[u] = values[parent[u]] ^ flip(u)
				component[u] = component[parent[u]]
				state[u] = 2
			}
		}
	}
	// Choose the initial polarity of whole transport components. A component
	// flip preserves every temporal equality, including disocclusions and seam.
	coefficients := make([]float64, components*textureFrames)
	weights := make(map[[2]int][]float64)
	var residual [textureFrames]float64
	for frame := 0; frame < textureFrames; frame++ {
		x, y, _ := f.scene.pose(0, float64(frame)/textureFPS)
		key := [2]int{int(x), int(y)}
		w, ok := weights[key]
		if !ok {
			coverage := textureTransportCoverage(masks[frame])
			n := 0
			for _, inside := range coverage {
				if inside {
					n++
				}
			}
			w = make([]float64, candidatePixels)
			for p, inside := range coverage {
				w[p] = -1 / float64(candidatePixels-n)
				if inside {
					w[p] = 1 / float64(n)
				}
			}
			w = textureTransportLowpass(w)
			weights[key] = w
		}
		for p, v := range values[frame*cells : (frame+1)*cells] {
			x, y := p%textureNoiseWidth*2, p/textureNoiseWidth*2
			weight := w[y*frameWidth+x] + w[y*frameWidth+x+1] + w[(y+1)*frameWidth+x] + w[(y+1)*frameWidth+x+1]
			coefficient := (float64(v) - .5) * 138 * weight
			coefficients[component[frame*cells+p]*textureFrames+frame] += coefficient
			residual[frame] += coefficient
		}
	}
	polarity := make([]uint8, components)
	for pass := 0; pass < 32; pass++ {
		if err := ctx.Err(); err != nil {
			return nil, textureScene{}, 0, err
		}
		changed := false
		for c := 0; c < components; c++ {
			vector := coefficients[c*textureFrames : (c+1)*textureFrames]
			gain := 0.
			for frame, coefficient := range vector {
				before := residual[frame] * residual[frame]
				after := (residual[frame] - 2*coefficient) * (residual[frame] - 2*coefficient)
				gain += before*before + .1*before - after*after - .1*after
			}
			if gain > 1e-12 {
				polarity[c] ^= 1
				changed = true
				for frame, coefficient := range vector {
					residual[frame] -= 2 * coefficient
					vector[frame] = -coefficient
				}
			}
		}
		// Coupled flips can escape a one-component local minimum without
		// changing any transport edge. Work is bounded independently of data.
		worst := 0.
		for _, v := range residual {
			worst = max(worst, math.Abs(v))
		}
		if worst > 1.1 {
			for pair := 0; pair < 4096; pair++ {
				key := textureHash(seed ^ uint64(pass)*0xd1b54a32d192ed03 ^ uint64(pair))
				a := int(key % uint64(components))
				b := int(textureHash(key) % uint64(components))
				if a == b {
					continue
				}
				va, vb := coefficients[a*textureFrames:(a+1)*textureFrames], coefficients[b*textureFrames:(b+1)*textureFrames]
				gain := 0.
				for frame := range residual {
					before := residual[frame] * residual[frame]
					after := residual[frame] - 2*(va[frame]+vb[frame])
					after *= after
					gain += before*before + .1*before - after*after - .1*after
				}
				if gain > 1e-12 {
					polarity[a] ^= 1
					polarity[b] ^= 1
					changed = true
					for frame := range residual {
						residual[frame] -= 2 * (va[frame] + vb[frame])
						va[frame], vb[frame] = -va[frame], -vb[frame]
					}
				}
			}
		}
		if !changed {
			break
		}
	}
	for p := range values {
		values[p] ^= polarity[component[p]]
	}
	worst := 0.
	for _, v := range residual {
		worst = max(worst, math.Abs(v))
	}
	// Check the final composited pixels, retaining disocclusions and the seam.
	for frame := 0; frame < textureFrames; frame++ {
		var count, match [2]int
		previous := (frame + textureFrames - 1) % textureFrames
		for p, owner := range owners[frame] {
			dx, dy := textureVelocity(previous, int(owner))
			x, y := p%textureNoiseWidth-dx, p/textureNoiseWidth-dy
			if x < 0 || x >= textureNoiseWidth || y < 0 || y >= textureNoiseHeight {
				continue
			}
			k := 0
			if owner > 0 && owner <= letterCount {
				k = 1
			}
			count[k]++
			if values[frame*cells+p] == values[previous*cells+y*textureNoiseWidth+x] {
				match[k]++
			}
		}
		for k, n := range count {
			if n == 0 || float64(match[k])/float64(n) < .94 || float64(match[k])/float64(n) > .98 {
				return nil, textureScene{}, 0, errTextureBounds
			}
		}
	}
	return values, f.scene, worst, ctx.Err()
}

func (f *textureFlow) prepareTransport(ctx context.Context) error {
	for attempt := 0; attempt < 4; attempt++ {
		seed := f.seed
		if attempt > 0 {
			seed = textureHash(f.seed ^ uint64(attempt)*0x91e10da5c79e7b1d)
		}
		pixels, scene, worst, err := textureTransportPixels(ctx, f.scene.answer, f.scene.level, seed)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			continue
		}
		if worst < 1.4 {
			f.transport, f.scene, f.seed = pixels, scene, seed
			f.attempts = attempt + 1
			return nil
		}
	}
	return errTextureBounds
}

func textureTransportCoverage(f candidateFrame) []bool {
	inside := make([]bool, candidatePixels)
	for _, glyph := range f.Glyphs {
		for p, a := range glyph {
			inside[p] = inside[p] || a >= 128
		}
	}
	return inside
}

// Sigma=4px; used only to choose the initial polarity of complete transport
// components. The acceptance tests independently filter the final RGB pixels.
func textureTransportLowpass(a []float64) []float64 {
	var kernel [33]float64
	total := 0.
	for i := range kernel {
		x := float64(i - 16)
		kernel[i] = math.Exp(-x * x / 32)
		total += kernel[i]
	}
	for i := range kernel {
		kernel[i] /= total
	}
	reflectAt := func(x, n int) int {
		if x < 0 {
			return -x - 1
		}
		if x >= n {
			return 2*n - x - 1
		}
		return x
	}
	tmp, out := make([]float64, candidatePixels), make([]float64, candidatePixels)
	for y := range frameHeight {
		for x := range frameWidth {
			for i, w := range kernel {
				tmp[y*frameWidth+x] += w * a[y*frameWidth+reflectAt(x+i-16, frameWidth)]
			}
		}
	}
	for y := range frameHeight {
		for x := range frameWidth {
			for i, w := range kernel {
				out[y*frameWidth+x] += w * tmp[reflectAt(y+i-16, frameHeight)*frameWidth+x]
			}
		}
	}
	return out
}
