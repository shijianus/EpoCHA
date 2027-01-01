package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"slices"
	"strings"
	"testing"
)

func TestR040FlashlightPolicyAndRedemption(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	const origin = "https://test.example"
	issue := func() (challengeDTO, error) {
		return e.issueVisualReplacing(ctx, "test", origin, "hell", "text-recognition", "visual", "", "flashlight")
	}
	for _, level := range candidateLevels[:4] {
		if _, err := generateVisualQuestion("text-recognition", level, "flashlight"); !errors.Is(err, errRejected) {
			t.Fatalf("cross-level request allowed at %s", level)
		}
	}
	for _, kind := range []string{"hold", "entry"} {
		if validRenderSelection(kind, "hell", "flashlight") {
			t.Fatalf("mode allowed for %s", kind)
		}
	}
	both := []string{"flashlight", "slide"}
	if err := e.configureVisualModes(both); err != nil {
		t.Fatal(err)
	}
	r032Site(t, e, []string{"slide"})
	if _, err := issue(); !errors.Is(err, errRejected) {
		t.Fatal("site opt-in missing")
	}
	r032Site(t, e, both)
	if err := e.configureVisualModes([]string{"slide"}); err != nil {
		t.Fatal(err)
	}
	if _, err := issue(); !errors.Is(err, errRejected) {
		t.Fatal("global opt-in missing")
	}
	if err := e.configureVisualModes(both); err != nil {
		t.Fatal(err)
	}
	modes := e.textRenderModes(ctx, "test")
	if len(modes) != 2 || modes[0].ID != "slide" || modes[1].ID != "flashlight" || modes[1].Group != "candidate" ||
		!slices.Equal(modes[1].Levels, []string{"hell"}) || !strings.Contains(modes[1].Name, "手电寻字") {
		t.Fatalf("incorrect order or scope: %+v", modes)
	}
	var answer string
	e.generateQuestion = func(kind, level, mode string) (generated, error) {
		g, err := generateVisualQuestion(kind, level, mode)
		answer = g.answer
		return g, err
	}
	q, err := issue()
	if err != nil || !validTextAnswer(answer) || q.RenderMode != "flashlight" || q.RendererVersion != "r040.1" ||
		q.Presentation != "interactive" || q.CaseSensitive || q.Mime != "image/png" || q.Assurance != "experimental-visual" ||
		!strings.Contains(q.Instruction, "从左到右") || !strings.Contains(q.Instruction, "大小写") {
		t.Fatal("bad flashlight contract", err)
	}
	body, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	// The common DTO always contains numeric rows and choices. Neither is
	// allowed to carry layout data for text recognition.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatal(err)
	}
	want := []string{"renderer_version", "render_mode", "presentation", "challenge", "expires", "type", "mode", "level", "instruction", "image", "mime", "rows", "choices", "pow", "assurance"}
	if len(fields) != len(want) || string(fields["rows"]) != "0" || string(fields["choices"]) != "0" {
		t.Fatal("unexpected flashlight payload or nonempty layout fields")
	}
	for _, name := range want {
		if _, ok := fields[name]; !ok {
			t.Fatalf("missing public field %s", name)
		}
	}
	for _, private := range []string{answer, `"answer"`, `"seed"`, `"positions"`, `"glyphs"`, `"mask"`, `"verifier"`} {
		if bytes.Contains(body, []byte(private)) {
			t.Fatal("unexpected private challenge data")
		}
	}
	if _, err := e.redeem(ctx, q.Token, origin, proof(q.Pow), strings.ToLower(answer)); err != nil {
		t.Fatal("rejected case-insensitive answer", err)
	}
	q, err = issue()
	if err != nil {
		t.Fatal(err)
	}
	p := proof(q.Pow)
	r, err := e.redeem(ctx, q.Token, origin, p, answer)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.redeem(ctx, q.Token, origin, p, answer); err == nil {
		t.Fatal("redeemed twice")
	}
	if v, err := e.verify(ctx, "test-secret", r.Token); err != nil || !v.Success {
		t.Fatal("business verification failed", err)
	}
}

// Check the encoded pixels rather than trusting the layout's choice of centers.
func TestR040FlashlightProjections(t *testing.T) {
	const tile, side = 56, 336
	layouts := map[[6]int]bool{}
	offsets := map[image.Point]bool{}
	for i, char := range fogAlphabet {
		answer := string(char) + "Wj0lo"
		atlas, report, err := flashlightAtlas(context.Background(), answer, "hell", uint64(i+1))
		if err != nil || report.Attempts != 1 {
			t.Fatalf("case %d: %v, attempts %d", i, err, report.Attempts)
		}
		g, err := encodeFogLetters(atlas, answer)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.StdEncoding.DecodeString(g.image)
		if err != nil || len(raw) > 65536 {
			t.Fatal("PNG outside budget")
		}
		im, err := png.Decode(bytes.NewReader(raw))
		if err != nil || im.Bounds() != image.Rect(0, 0, side*2, side) {
			t.Fatal("expected paired 336px plates", err)
		}
		var xOwner, yOwner [side]int
		var row, column, ink [6]int
		var counts [2][4]int
		var bounds [6]image.Rectangle
		for y := range side {
			for x := range side {
				var value uint8
				for layer := range 2 {
					r, g, b, a := im.At(x+layer*side, y).RGBA()
					if r != g || g != b || a != 65535 || (r>>8)%85 != 0 {
						t.Fatal("unexpected plate color")
					}
					counts[layer][(r>>8)/85]++
					value ^= uint8(r >> 8)
				}
				if value == 0 {
					continue
				}
				c, r := x/tile, y/tile
				if (xOwner[x] != 0 && xOwner[x] != r+1) || (yOwner[y] != 0 && yOwner[y] != c+1) ||
					(row[c] != 0 && row[c] != r+1) || (column[r] != 0 && column[r] != c+1) {
					t.Fatalf("case %d: horizontal or vertical collision", i)
				}
				xOwner[x], yOwner[y], row[c], column[r] = r+1, c+1, r+1, c+1
				u, v := x%tile, y%tile
				bounds[c] = bounds[c].Union(image.Rect(u, v, u+1, v+1))
				if value >= 170 {
					ink[c]++
				}
			}
		}
		for c, b := range bounds {
			if row[c] == 0 || column[c] == 0 || ink[c] < 40 || !b.In(image.Rect(3, 3, tile-3, tile-3)) {
				t.Fatalf("case %d column %d: clipped or missing ink: %v, %d", i, c, b, ink[c])
			}
			if c > 0 && (row[c]-row[c-1] == 1 || row[c-1]-row[c] == 1) {
				t.Fatal("adjacent letters clustered in neighboring rows")
			}
		}
		for _, plate := range counts {
			for _, n := range plate {
				if n < 25000 || n > 31500 {
					t.Fatal("each plate must look like grain, not letters")
				}
			}
		}
		layouts[row] = true
		offsets[bounds[1].Min] = true
	}
	if len(layouts) < 20 || len(offsets) < 10 {
		t.Fatal("expected variation in both row assignment and position inside a band")
	}
}

func TestR040FlashlightRandomBatch(t *testing.T) {
	const total = 500
	var seen [len(textureAlphabet)]bool
	minBytes, maxBytes := 65536, 0
	for i := range total {
		g, err := generateVisualQuestion("text-recognition", "hell", "flashlight")
		if err != nil || !validTextAnswer(g.answer) || g.renderReport.Attempts != 1 {
			t.Fatalf("sample %d rejected: %v", i, err)
		}
		for _, ch := range g.answer {
			seen[strings.IndexRune(textureAlphabet, ch)] = true
		}
		n := pngPayloadBytes(g.image)
		if n <= 0 || n > 65536 {
			t.Fatalf("sample %d: invalid PNG size %d", i, n)
		}
		minBytes, maxBytes = min(n, minBytes), max(n, maxBytes)
	}
	if slices.Contains(seen[:], false) {
		t.Fatal("missing character coverage")
	}
	t.Logf("generated=%d alphabet=%d PNG bytes=%d..%d", total, len(seen), minBytes, maxBytes)
}

func TestR040FlashlightReadingOrder(t *testing.T) {
	// Changing just one answer position must change exactly its column, even
	// though fresh dot plates are sampled on every call.
	frame := func(answer string) *image.Paletted {
		t.Helper()
		im, _, err := flashlightAtlas(context.Background(), answer, "hell", 77)
		if err != nil {
			t.Fatal(err)
		}
		return im
	}
	const original = "Ab1Cd2"
	base := frame(original)
	for i := range original {
		other := frame(original[:i] + "X" + original[i+1:])
		changed := 0
		for y := range 336 {
			for x := range 336 {
				a := base.ColorIndexAt(x, y) ^ base.ColorIndexAt(x+336, y)
				b := other.ColorIndexAt(x, y) ^ other.ColorIndexAt(x+336, y)
				if a != b {
					if x/56 != i {
						t.Fatal("ink in wrong column")
					}
					changed++
				}
			}
		}
		if changed < 40 {
			t.Fatal("answer has no meaningful effect on glyph")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if im, _, err := flashlightAtlas(ctx, original, "hell", 1); im != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("canceled generation returned an image")
	}
	for _, test := range []struct{ answer, level string }{{original, "easy"}, {"ABCDEF", "hell"}, {"Aa1", "hell"}} {
		if im, _, err := flashlightAtlas(context.Background(), test.answer, test.level, 1); im != nil || !errors.Is(err, errRejected) {
			t.Fatal("unexpected answer or level accepted")
		}
	}
}
