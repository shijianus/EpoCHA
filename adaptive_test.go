package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"path/filepath"
	"strings"
	"testing"
)

func TestR030ProfilesAndGlyphCoverage(t *testing.T) {
	for _, mode := range adaptiveModes {
		hashes := map[[32]byte]bool{}
		for _, level := range candidateLevels {
			atlas, report, err := adaptiveAtlas(context.Background(), "Oo0Il1", mode, level, 42)
			if err != nil || report.Attempts < 1 || report.Attempts > 4 {
				t.Fatalf("%s/%s: %v %+v", mode, level, err, report)
			}
			sum := sha256.Sum256(atlas.Pix)
			if hashes[sum] {
				t.Fatal("adjacent profiles are visually identical")
			}
			hashes[sum] = true
			for i, c := range fogAlphabet {
				answer := []byte("Aa0bZ9")
				answer[3] = byte(c)
				if _, _, err := adaptiveAtlas(context.Background(), string(answer), mode, level, uint64(i+91)); err != nil {
					t.Fatalf("char %c %s/%s: %v", c, mode, level, err)
				}
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := adaptiveAtlas(ctx, "Aa0bZ9", "adaptive", "hell", 1); err == nil {
		t.Fatal("cancel ignored")
	}
}

func TestR030BudgetsCancellationAndPolicyRace(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	release, err := e.acquireRender(ctx, "one")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.acquireRender(ctx, "one"); err == nil {
		t.Fatal("same-site concurrent renderer")
	}
	release2, err := e.acquireRender(ctx, "two")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.acquireRender(ctx, "three"); err == nil {
		t.Fatal("global slots")
	}
	release2()
	release()
	c, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = e.acquireRender(c, "one"); err == nil {
		t.Fatal("cancelled permit")
	}
	if len(e.renderSlots) != 0 {
		t.Fatal("permit leaked")
	}
	for range 79 {
		r, err := e.acquireRender(ctx, "one")
		if err != nil {
			t.Fatal(err)
		}
		r()
	}
	if _, err = e.acquireRender(ctx, "one"); err == nil {
		t.Fatal("rate budget")
	}
	if err = e.configureVisualModes(adaptiveModes); err != nil {
		t.Fatal(err)
	}
	site := siteConfig{ID: "test", Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret")), Origins: []string{"https://test.example"}, VisualModes: adaptiveModes}
	if err = e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	e.generateQuestion = func(k, l, m string) (generated, error) {
		g, err := generateVisualQuestion(k, l, m)
		site.VisualModes = nil
		if e.syncSites([]siteConfig{site}) != nil {
			t.Fatal("policy change")
		}
		return g, err
	}
	if _, err = e.issueVisualReplacing(ctx, "test", "https://test.example", "hell", "text-recognition", "visual", "", "adaptive"); err == nil {
		t.Fatal("issuance after policy revocation during render")
	}
}

func TestR030MetadataRestartAndLegacyRows(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	// Dropping only the new side table models an old schema without changing its ledger.
	q, err := e.issue(ctx, "test", "https://test.example", "easy", "entry", "visual")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec("DROP TABLE challenge_renders"); err != nil {
		t.Fatal(err)
	}
	path := e.path
	key := append([]byte(nil), e.master...)
	if filepath.Base(path) == "" {
		t.Fatal("test path")
	}
	second, err := openEngine(path, key)
	if err != nil {
		t.Fatal(err)
	}
	defer second.db.Close()
	c, _ := second.parse(q.Token, "challenge")
	var n int
	if err = second.db.QueryRow("SELECT COUNT(*) FROM challenge_renders WHERE challenge_id=?", c.ID).Scan(&n); err != nil || n != 0 {
		t.Fatal("legacy rows incorrectly assigned version", err)
	}
	r, err := second.redeem(ctx, q.Token, "https://test.example", proof(q.Pow), "continue")
	if err != nil {
		t.Fatal("legacy redeem", err)
	}
	if _, err = second.verify(ctx, "test-secret", r.Token); err != nil {
		t.Fatal(err)
	}
}

func TestR030GuardRejectsDamage(t *testing.T) {
	scene, err := planAdaptive("Oo0Il1", "adaptive", "standard", 71)
	if err != nil {
		t.Fatal(err)
	}
	frame := renderAdaptiveFrame(scene, 0)
	if reason := validateAdaptive(frame); reason != "" {
		t.Fatal(reason)
	}
	for _, damage := range []string{"critical", "contrast", "order", "clip", "display"} {
		f := renderAdaptiveFrame(scene, 0)
		switch damage {
		case "critical":
			for i := range f.layers[0].critical {
				if f.layers[0].critical[i] {
					f.layers[0].ink[i] = 0
				}
			}
		case "contrast":
			for p, a := range f.layers[0].ink {
				if a > 0 {
					f.image.Pix[p] = f.background[p]
				}
			}
		case "order":
			f.layers[0], f.layers[5] = f.layers[5], f.layers[0]
		case "clip":
			f.layers[0].bounds = image.Rect(0, 0, 20, 40)
		case "display":
			f.layers[0].ink = make([]uint8, candidatePixels)
		}
		if validateAdaptive(f) == "" {
			t.Fatal("accepted " + damage)
		}
	}
}

func TestR030MaximumEnvelope(t *testing.T) {
	for _, answer := range []string{"WWWWa0", "MmWw09", "Il1Oo0"} {
		for seed := uint64(0); seed < 64; seed++ {
			scene, err := planAdaptive(answer, "adaptive", "hell", seed)
			if err != nil {
				t.Fatal(err)
			}
			for frame := 0; frame < 12; frame++ {
				if reason := validateAdaptive(renderAdaptiveFrame(scene, float64(frame)*.523598775598)); reason != "" {
					t.Fatalf("bounded envelope seed=%d frame=%d: %s", seed, frame, reason)
				}
			}
		}
	}
}

func TestR030LiveVersionAndLifecycle(t *testing.T) {
	e := testEngine(t)
	all := append(append([]string{}, candidateModes...), adaptiveModes...)
	if err := e.configureVisualModes(all); err != nil {
		t.Fatal(err)
	}
	site := siteConfig{ID: "test", Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret")), Origins: []string{"https://test.example"}, VisualModes: adaptiveModes}
	if err := e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	var answer string
	e.generateQuestion = func(k, l, m string) (generated, error) {
		g, err := generateVisualQuestion(k, l, m)
		answer = g.answer
		return g, err
	}
	for _, mode := range adaptiveModes {
		for _, level := range []string{"hell"} {
			q, err := e.issueVisualReplacing(ctx, "test", "https://test.example", level, "text-recognition", "visual", "", mode)
			if err != nil {
				t.Fatal(mode, level, err)
			}
			wantVersion := map[string]string{"adaptive": "r034.2", "adaptive-negative": "r033.1"}[mode]
			if q.RendererVersion != wantVersion || q.RenderMode != mode {
				t.Fatal("missing renderer identity")
			}
			raw, _ := base64.StdEncoding.DecodeString(q.Image)
			im, err := png.Decode(bytes.NewReader(raw))
			if err != nil || len(raw) > 65536 {
				t.Fatal("asset", err)
			}
			expected := image.Rect(0, 0, 264, 96)
			if mode == "adaptive" {
				expected = image.Rect(0, 0, 1056, 288)
			}
			if im.Bounds() != expected {
				t.Fatal("presentation geometry")
			}
			c, _ := e.parse(q.Token, "challenge")
			var version, actual, profile string
			if err = e.db.QueryRow("SELECT renderer_version,render_mode,profile FROM challenge_renders WHERE challenge_id=?", c.ID).Scan(&version, &actual, &profile); err != nil || version != wantVersion || actual != mode || profile != level {
				t.Fatal("durable identity", err)
			}
			public, _ := json.Marshal(q)
			if bytes.Contains(public, []byte(answer)) || bytes.Contains(public, []byte("seed")) {
				t.Fatal("private exposure")
			}
			r, err := e.redeem(ctx, q.Token, "https://test.example", proof(q.Pow), answer)
			if err != nil {
				t.Fatal(err)
			}
			if v, err := e.verify(ctx, "test-secret", r.Token); err != nil || !v.Success {
				t.Fatal(err)
			}
			if _, err = e.redeem(ctx, q.Token, "https://test.example", proof(q.Pow), answer); err == nil {
				t.Fatal("replay")
			}
		}
	}
	snap := e.renderSnapshot()
	raw, _ := json.Marshal(snap)
	if strings.Contains(string(raw), "test.example") || bytes.Contains(raw, []byte(answer)) {
		t.Fatal("telemetry private material")
	}
	if len(snap.Groups) != len(adaptiveModes) {
		t.Fatal("missing bounded telemetry")
	}
}
