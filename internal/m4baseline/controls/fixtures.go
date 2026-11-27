// Package controls constructs public-only calibration drawings by hand. It imports
// neither production generators nor solvers; expected solutions are kept by the harness.
package controls

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
)

type Fixture struct {
	Generator string
	Public    []byte
	Answer    string
}

func finish(id string, p []byte, answer string) Fixture {
	var m map[string]any
	if err := json.Unmarshal(p, &m); err != nil {
		panic(err)
	}
	m["generator"] = id
	m["generator_version"] = "v1"
	b, e := json.Marshal(m)
	if e != nil {
		panic(e)
	}
	return Fixture{id, b, answer}
}
func All() []Fixture {
	return []Fixture{fixtureTileRotationSolverKnownBoard(), symbol(), crowd(), fixtureVisualRankSolverSynthetic(), progressive(), shell(), fixtureSilhouetteSolverSynthetic()}
}
func newTestGray(w, h int, v uint8) *image.Gray {
	g := image.NewGray(image.Rect(0, 0, w, h))
	for i := range g.Pix {
		g.Pix[i] = v
	}
	return g
}

func testFillRect(g *image.Gray, x, y, w, h int, v uint8) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			if image.Pt(xx, yy).In(g.Bounds()) {
				g.SetGray(xx, yy, color.Gray{Y: v})
			}
		}
	}
}

func testThickLine(g *image.Gray, x0, y0, x1, y1, thickness int, v uint8) {
	if thickness < 1 {
		thickness = 1
	}
	lo := -(thickness / 2)
	hi := lo + thickness - 1
	dx, dy := x1-x0, y1-y0
	steps := absInt(dx)
	if absInt(dy) > steps {
		steps = absInt(dy)
	}
	if steps == 0 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		x := x0 + dx*i/steps
		y := y0 + dy*i/steps
		for oy := lo; oy <= hi; oy++ {
			for ox := lo; ox <= hi; ox++ {
				if image.Pt(x+ox, y+oy).In(g.Bounds()) {
					g.SetGray(x+ox, y+oy, color.Gray{Y: v})
				}
			}
		}
	}
}

func testDisc(g *image.Gray, cx, cy, r int, v uint8) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r && image.Pt(cx+x, cy+y).In(g.Bounds()) {
				g.SetGray(cx+x, cy+y, color.Gray{Y: v})
			}
		}
	}
}

func testPNG(g *image.Gray) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, g); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func testPublicJSON(w, h int, asset []byte, extra map[string]any) []byte {
	doc := map[string]any{
		"media":             "image",
		"image_mime":        "image/png",
		"image_width":       w,
		"image_height":      h,
		"image_base64":      base64.StdEncoding.EncodeToString(asset),
		"generator_version": "v1",
	}
	for k, v := range extra {
		doc[k] = v
	}
	out, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return out
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func fixtureTileRotationSolverKnownBoard() Fixture {
	// 一条覆盖 9 格的蛇形路径：0-1-2-5-4-3-6-7-8。
	// 掩码顺序（N=1,E=2,S=4,W=8）：2,a,c,6,a,9,3,a,8。
	asset := testPNG(newTestGray(320, 320, 236))
	payload := testPublicJSON(320, 320, asset, map[string]any{
		"initial_masks": "2ac6a93a8",
	})
	return finish("tile-rotation-v1", payload, "v1:2ac6a93a8")
}

func fixtureVisualRankSolverSynthetic() Fixture {
	const W, H = 500, 280
	g := newTestGray(W, H, 242)
	slots := []image.Rectangle{
		image.Rect(12, 12, 162, 132),
		image.Rect(172, 12, 322, 132),
		image.Rect(332, 12, 482, 132),
		image.Rect(95, 142, 245, 262),
		image.Rect(255, 142, 405, 262),
	}
	ids := []string{"A", "B", "C", "D", "E"}
	counts := []int{3, 9, 1, 7, 5}
	// 5×4 栅格上的固定蛇形路径，足以覆盖 1..9 段。
	serp := [][2]int{
		{0, 0}, {1, 0}, {2, 0}, {3, 0}, {4, 0}, {4, 1}, {3, 1}, {2, 1}, {1, 1}, {0, 1},
		{0, 2}, {1, 2}, {2, 2}, {3, 2}, {4, 2},
	}
	cards := make([]map[string]any, 5)
	for i, r := range slots {
		testFillRect(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 252)
		offX := r.Min.X + (r.Dx()-4*30)/2
		offY := r.Min.Y + (r.Dy()-3*30)/2
		for k := 0; k < counts[i]; k++ {
			a, b := serp[k], serp[k+1]
			testThickLine(g, offX+a[0]*30, offY+a[1]*30, offX+b[0]*30, offY+b[1]*30, 5, 34)
		}
		for k := 0; k <= counts[i]; k++ {
			testDisc(g, offX+serp[k][0]*30, offY+serp[k][1]*30, 4, 34)
		}
		cards[i] = map[string]any{
			"id": ids[i], "x": r.Min.X, "y": r.Min.Y, "w": r.Dx(), "h": r.Dy(),
		}
	}
	payload := testPublicJSON(W, H, testPNG(g), map[string]any{"cards": cards})
	return finish("visual-rank-v1", payload, "v1:C.A.E.D.B")
}

func fixtureSilhouetteSolverSynthetic() Fixture {
	// 目录里的 5 个形状（与生成器同为 3×3 bitmask）。
	shapes := []uint16{
		1<<0 | 1<<1 | 1<<2 | 1<<4,        // T
		1<<0 | 1<<3 | 1<<6 | 1<<7,        // L
		1<<1 | 1<<2 | 1<<3 | 1<<4,        // S
		1<<0 | 1<<2 | 1<<3 | 1<<4 | 1<<5, // U
		1<<0 | 1<<1 | 1<<3 | 1<<4 | 1<<6, // P
	}
	const W, H = 400, 260
	g := newTestGray(W, H, 238)
	pieces := make([]map[string]any, 5)
	for i, shape := range shapes {
		x, y := 45+i*64, 18
		testFillRect(g, x, y, 54, 54, 252)
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				if shape&(1<<uint(r*3+c)) != 0 {
					testFillRect(g, x+c*18, y+r*18, 18, 18, 96)
				}
			}
		}
		pieces[i] = map[string]any{"id": string(rune('0' + i)), "x": x, "y": y, "w": 54, "h": 54}
	}
	rots := []int{0, 1, 2, 3, 0}
	slots := make([]map[string]any, 5)
	for i, shape := range shapes {
		x, y := 20+i*74, 160
		testFillRect(g, x, y, 64, 64, 246)
		mask := rotTest(shape, rots[i])
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				if mask&(1<<uint(r*3+c)) != 0 {
					testFillRect(g, x+2+c*20+2, y+2+r*20+2, 16, 16, 226)
				}
			}
		}
		slots[i] = map[string]any{"x": x, "y": y, "w": 64, "h": 64}
	}
	payload := testPublicJSON(W, H, testPNG(g), map[string]any{
		"pieces": pieces, "slots": slots,
	})
	return finish("silhouette-assembly-v1", payload, "v1:0:0,1:1,2:2,3:3,4:0")
}
func rotTest(mask uint16, turns int) uint16 {
	turns &= 3
	var out uint16
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if mask&(1<<uint(r*3+c)) == 0 {
				continue
			}
			nr, nc := r, c
			for t := 0; t < turns; t++ {
				nr, nc = nc, 2-nr
			}
			out |= 1 << uint(nr*3+nc)
		}
	}
	return out
}

// These deliberately simple shapes calibrate plumbing, not attack strength.
func glyph(g *image.Gray, x, y, kind int) {
	masks := []uint16{0x1ff, 0x1ef, 0x16f, 0x1ed, 0x14f, 0x1e5, 0x145, 0x1c7}
	for yy := 0; yy < 3; yy++ {
		for xx := 0; xx < 3; xx++ {
			if masks[kind]&(1<<uint(yy*3+xx)) != 0 {
				testFillRect(g, x+xx*8, y+yy*8, 8, 8, 28)
			}
		}
	}
}
func symbol() Fixture {
	g := newTestGray(320, 420, 236)
	for i := 0; i < 6; i++ {
		testFillRect(g, 30+i*44, 10, 40, 44, 250)
		glyph(g, 38+i*44, 20, i)
	}
	for i := 0; i < 36; i++ {
		x, y := 8+(i%6)*51, 100+(i/6)*51
		testFillRect(g, x, y, 46, 46, 250)
		k := 6 + i%2
		if i < 6 {
			k = i
		}
		glyph(g, x+10, y+10, k)
	}
	p := testPublicJSON(320, 420, testPNG(g), map[string]any{"grid_cols": 6, "grid_rows": 6, "grid_x": 8, "grid_y": 100, "grid_cell": 46, "grid_gap": 5, "target_len": 6, "target_y": 10, "target_h": 44})
	return finish("symbol-path-v1", p, "v1:00.01.02.03.04.05")
}
func progressive() Fixture {
	g := newTestGray(180, 630, 250)
	for r := 0; r < 3; r++ {
		base := r * 210
		glyph(g, 16, base+8, 0)
		for i := 0; i < 9; i++ {
			k := 1
			if i == r*4 {
				k = 0
			}
			glyph(g, 12+(i%3)*52, base+50+(i/3)*52, k)
		}
	}
	p := testPublicJSON(180, 630, testPNG(g), map[string]any{"grid_cols": 3, "grid_rows": 3, "round_count": 3, "round_y": 0, "round_h": 210, "sample_x": 4, "sample_y": 2, "sample_w": 46, "sample_h": 40, "grid_x": 2, "grid_y": 42, "grid_cell": 42, "grid_gap": 10})
	return finish("progressive-target-v1", p, "v1:0.4.8")
}
func crowd() Fixture {
	g := newTestGray(340, 420, 252)
	draw := func(x, y int, eyes int) {
		cx, cy := x+24, y+24
		hy := cy - 7
		testFillRect(g, cx-10, hy-10, 21, 21, 214)
		if eyes == 1 {
			testDisc(g, cx, hy, 2, 26)
		} else {
			testDisc(g, cx-5, hy, 2, 26)
			testDisc(g, cx+5, hy, 2, 26)
		}
		testThickLine(g, cx-5, hy+5, cx+5, hy+5, 2, 26)
		testFillRect(g, cx-12, cy+5, 25, 14, 214)
	}
	draw(12, 12, 1)
	for i := 0; i < 36; i++ {
		e := 2
		if i == 17 {
			e = 1
		}
		draw(12+i%6*51, 104+i/6*51, e)
	}
	p := testPublicJSON(340, 420, testPNG(g), map[string]any{"grid_cols": 6, "grid_rows": 6, "grid_x": 12, "grid_y": 104, "grid_cell": 48, "grid_gap": 3, "sample_x": 12, "sample_y": 12, "sample_w": 48, "sample_h": 48})
	return finish("crowd-find-v1", p, "v1:17")
}
func shell() Fixture {
	const fw, fh = 240, 64
	g := newTestGray(fw*11, fh*3, 250)
	boxes := []map[string]any{}
	for i := 0; i < 4; i++ {
		boxes = append(boxes, map[string]any{"x": 12 + i*56, "y": 24, "w": 32, "h": 32})
	}
	for r := 0; r < 3; r++ {
		for f := 0; f < 11; f++ {
			ox, oy := f*fw, r*fh
			for i := 0; i < 4; i++ {
				if f >= 3 && f%2 == 1 && i < 2 {
					continue
				}
				testFillRect(g, ox+14+i*56, oy+26, 28, 28, 60)
			}
			if f == 0 {
				testFillRect(g, ox+25+r*56, oy+8, 6, 7, 28)
			}
		}
	}
	p := testPublicJSON(fw, fh, testPNG(g), map[string]any{"render_mode": "sprite_sheet", "frame_cols": 11, "frame_rows": 3, "frame_count": 33, "frames_per_round": 11, "rounds": 3, "boxes": boxes})
	return finish("shell-track-v1", p, "v1:0.1.2")
}
