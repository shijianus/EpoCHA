package main

import (
	"image"
	"math"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

func TestR042CurrentTextContract(t *testing.T) {
	for _, level := range candidateLevels {
		t.Run(level, func(t *testing.T) {
			e := testEngine(t)
			enableVisualTestSite(t, e, candidateModes)
			var answer string
			e.generateQuestion = func(kind, level, mode string) (generated, error) {
				g, err := generateVisualQuestion(kind, level, mode)
				answer = g.answer
				return g, err
			}
			q, err := e.issueVisualReplacing(t.Context(), "test", "https://test.example", level, "text-recognition", "visual", "", "texture")
			if err != nil {
				t.Fatal("Texture must be explicitly selectable in every level", err)
			}
			c, err := e.parse(q.Token, "challenge")
			if err != nil {
				t.Fatal(err)
			}
			var issued, expires int64
			if err = e.db.QueryRow("SELECT issued,expires FROM challenges WHERE id=?", c.ID).Scan(&issued, &expires); err != nil {
				t.Fatal(err)
			}
			if !validTextureAnswer(answer) || q.CaseSensitive || expires-issued != textureProfiles[level].TTL || q.Expires != expires || c.Expires != expires {
				t.Fatal("new text alphabet/case/TTL contract", expires-issued)
			}
			if _, err := e.issueVisualReplacing(t.Context(), "test", "https://test.example", level, "text-recognition", "visual", q.Token, "texture"); err == nil {
				t.Fatal("rapid refresh was accepted")
			}
			if _, err := e.redeem(t.Context(), q.Token, "https://test.example", proof(q.Pow), strings.ToLower(answer)); err != nil {
				t.Fatal("throttled refresh consumed original or lowercase failed", err)
			}
		})
	}
}

func TestR042AllLiveModesUseCleanPool(t *testing.T) {
	for _, mode := range append([]string{"r027"}, allVisualModes()...) {
		level := "hell"
		if mode == "r027" {
			level = "easy"
		}
		g, err := generateVisualQuestion("text-recognition", level, mode)
		if err != nil || !validTextureAnswer(g.answer) {
			t.Errorf("current %s emitted non-clean answer or failed: %v", mode, err)
		}
	}
}

func TestR042CleanVerifierAndExpiry(t *testing.T) {
	e := testEngine(t)
	verifier := append([]byte{cleanTextVerifierVersion}, e.digest(textAnswerPurpose, "fixture:AC7DFG")...)
	for _, tc := range []struct {
		answer string
		good   bool
	}{
		{"AC7DFG", true}, {"ac7dfg", true}, {"Ac7dFg", true}, {"AC7DFH", false}, {"ＡC7DFG", false}, {"AC7DFG\n", false}, {"AC7D8G", false}, {"AC7D0G", false}, {"AC7D1G", false}, {"AC7DIG", false}, {"AC7DLG", false}, {"AC7DSG", false}, {"AC7DBG", false},
	} {
		if e.matchesAnswer(textRecognitionType.ID, "fixture", verifier, tc.answer) != tc.good {
			t.Fatal("ASCII/exact clean verifier", tc.answer)
		}
	}
	if e.matchesAnswer(textRecognitionType.ID, "another", verifier, "ac7dfg") {
		t.Fatal("lost challenge binding")
	}
	enableVisualTestSite(t, e, []string{"texture"})
	q, err := e.issueVisualReplacing(t.Context(), "test", "https://test.example", "hell", textRecognitionType.ID, "visual", "", "texture")
	if err != nil {
		t.Fatal(err)
	}
	c, err := e.parse(q.Token, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	// A controlled expired row AND signed token avoid a 25-second sleep and
	// demonstrate server-side expiry independently of frontend state.
	c.Expires = time.Now().Unix() - 1
	if _, err = e.db.Exec("UPDATE challenges SET expires=? WHERE id=?", c.Expires, c.ID); err != nil {
		t.Fatal(err)
	}
	expired := e.sign(c)
	if _, err = e.redeem(t.Context(), expired, "https://test.example", proof(q.Pow), "AC7DFG"); err == nil {
		t.Fatal("expired challenge accepted")
	}
	if _, err = e.issueVisualReplacing(t.Context(), "test", "https://test.example", "hell", textRecognitionType.ID, "visual", expired, "texture"); err == nil {
		t.Fatal("expired challenge renewed")
	}
}

func TestR042SwimmingEnvelope(t *testing.T) {
	for _, level := range candidateLevels {
		scene, err := newTextureScene("MW9WMQ", level, rand.New(rand.NewPCG(42, 43)))
		if err != nil {
			t.Fatal(err)
		}
		maxSpeed := 0.
		for step := 0; step < 240; step++ {
			seconds := float64(step) / 120
			for i := 0; i < letterCount; i++ {
				x, y, _ := scene.pose(i, seconds)
				nx, ny, _ := scene.pose(i, seconds+1./120)
				maxSpeed = max(maxSpeed, 120*math.Hypot(nx-x, ny-y))
				if step == 0 {
					lx, ly, la := scene.pose(i, seconds+2)
					_, _, a := scene.pose(i, seconds)
					if math.Abs(lx-x)+math.Abs(ly-y)+math.Abs(la-a) > 1e-10 {
						t.Fatal("mask cycle jumps")
					}
				}
			}
			if step%15 == 0 {
				if reason := validateTexture(scene.masks(seconds)); reason != "" {
					t.Fatal(level, seconds, reason)
				}
			}
		}
		if maxSpeed < 10 || maxSpeed > 30 {
			t.Fatal("swimming speed outside envelope", level, maxSpeed)
		}
		t.Logf("%s maximum glyph-center speed %.3f px/s (fixed fixture)", level, maxSpeed)
	}
}

func TestR042CleanBaselineResamplesRejectedLayouts(t *testing.T) {
	for _, level := range candidateLevels {
		calls := 0
		g, err := generateCurrentTextRecognition(level, func(answer, profile string, _ func(int) int) *image.Paletted {
			calls++
			if profile != level || !validTextureAnswer(answer) {
				t.Fatal("invalid live sampling")
			}
			if calls < 3 {
				return nil
			}
			return image.NewPaletted(image.Rect(0, 0, frameWidth*frameColumns, frameHeight*frameRows), veilPalette)
		})
		if err != nil || calls != 3 || g.image == "" {
			t.Fatal("layout rejection was not retried", level, calls, err)
		}
		calls = 0
		g, err = generateCurrentTextRecognition(level, func(string, string, func(int) int) *image.Paletted { calls++; return nil })
		if err == nil || calls != 4 || g.image != "" {
			t.Fatal("rejected layout retry not bounded", level, calls, err)
		}
	}
}
