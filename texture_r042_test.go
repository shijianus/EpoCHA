package main

import (
	"strings"
	"testing"
	"time"
)

func TestR042CurrentTextContract(t *testing.T) {
	for _, level := range candidateLevels {
		t.Run(level, func(t *testing.T) {
			e := testEngine(t)
			enableVisualTestSite(t, e, allVisualModes())
			var answer string
			e.generateQuestion = func(kind, level, mode string) (generated, error) {
				g, err := generateVisualQuestion(kind, level, mode)
				answer = g.answer
				return g, err
			}
			before := time.Now().Unix()
			q, err := e.issueVisualReplacing(t.Context(), "test", "https://test.example", level, "text-recognition", "visual", "", "texture")
			if err != nil {
				t.Fatal("Texture must be explicitly selectable in every level", err)
			}
			if !validTextureAnswer(answer) || q.CaseSensitive || q.Expires-before > 30 || q.Expires-before < 25 {
				t.Fatal("new text alphabet/case/TTL contract", q.Expires-before)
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
