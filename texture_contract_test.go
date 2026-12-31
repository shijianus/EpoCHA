package main

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestR037TextureAnswerContract(t *testing.T) {
	for range 100 {
		answer, err := sampleTextureAnswer()
		if err != nil || !validTextureAnswer(answer) || answer != strings.ToUpper(answer) {
			t.Fatal("invalid Texture sample", err)
		}
	}
	for _, answer := range []string{"H4P7QG", "Ab7Def", "AC7DF", "AC7DFGG", "AC7D0G", "AC7DOG", "AC7DIG", "AC7D1G", "AC7D5G", "AC7DSG", "AC7D2G", "AC7DZG", "ＡC7DFG"} {
		if validTextureAnswer(answer) {
			t.Fatalf("invalid alphabet accepted: %q", answer)
		}
	}
	e := testEngine(t)
	fixture := append([]byte{textureTextVerifierVersion}, e.digest(textAnswerPurpose, "fixture:AC7DFG")...)
	for _, tc := range []struct {
		answer string
		want   bool
	}{{"AC7DFG", true}, {"ac7dfg", true}, {"Ac7dFg", true}, {"AC7DFH", false}, {"AC7 DFG", false}, {"ＡC7DFG", false}, {"AC7DFG\n", false}} {
		if got := e.matchesAnswer(textRecognitionType.ID, "fixture", fixture, tc.answer); got != tc.want {
			t.Fatalf("Texture answer %q: got %v, want %v", tc.answer, got, tc.want)
		}
	}
	if e.matchesAnswer(textRecognitionType.ID, "another-id", fixture, "ac7dfg") ||
		e.matchesAnswer(textRecognitionType.ID, "fixture", fixture[:32], "ac7dfg") {
		t.Fatal("Texture verifier lost challenge binding or length check")
	}
	legacy := append([]byte{textVerifierVersion}, e.digest(textAnswerPurpose, "fixture:Ac7DFg")...)
	if !e.matchesAnswer(textRecognitionType.ID, "fixture", legacy, "Ac7DFg") ||
		e.matchesAnswer(textRecognitionType.ID, "fixture", legacy, "ac7dfg") {
		t.Fatal("legacy text case contract changed")
	}
}

func TestR037TexturePublicAndConsumption(t *testing.T) {
	e := testEngine(t)
	enableVisualTestSite(t, e, []string{"texture"})
	var answer string
	e.generateQuestion = func(kind, level, mode string) (generated, error) {
		g, err := generateVisualQuestion(kind, level, mode)
		answer = g.answer
		return g, err
	}
	const origin = "https://test.example"
	for _, correct := range []bool{false, true} {
		q, err := e.issueVisualReplacing(t.Context(), "test", origin, "hell", textRecognitionType.ID, "visual", "", "texture")
		if err != nil || q.CaseSensitive || q.RendererVersion != "r037.6" || q.Presentation != "static" || q.Assurance != "experimental-visual" {
			t.Fatal("Texture public contract", err)
		}
		public, _ := json.Marshal(q)
		for _, value := range []string{answer, `"answer"`, `"seed"`, `"mask"`, `"verifier"`} {
			if bytes.Contains(public, []byte(value)) {
				t.Fatal("private Texture material in response")
			}
		}
		work := proof(q.Pow)
		if _, err := e.redeem(t.Context(), q.Token, "https://other.example", work, answer); err == nil {
			t.Fatal("origin bypass")
		}
		input := "BBBBBB"
		if correct {
			input = strings.ToLower(answer)
		}
		r, err := e.redeem(t.Context(), q.Token, origin, work, input)
		if (err == nil) != correct {
			t.Fatal("Texture grading", err)
		}
		if _, err := e.redeem(t.Context(), q.Token, origin, work, answer); err == nil {
			t.Fatal("Texture challenge replay")
		}
		if correct {
			if _, err := e.verify(t.Context(), "wrong-secret", r.Token); err == nil {
				t.Fatal("wrong secret")
			}
			if v, err := e.verify(t.Context(), "test-secret", r.Token); err != nil || !v.Success {
				t.Fatal("business verification", err)
			}
			if _, err := e.verify(t.Context(), "test-secret", r.Token); err == nil {
				t.Fatal("Texture response replay")
			}
		}
	}
}

func TestR037TextureLayoutDiagnostic(t *testing.T) {
	for seed := range uint64(12) {
		rng := rand.New(rand.NewPCG(seed, seed^0x3701face))
		m, err := textureMasks("AC7DFG", rng)
		if err != nil {
			t.Fatalf("seed %d masks: %v", seed, err)
		}
		p, err := texturePhases(&m, rng)
		if err != nil {
			t.Fatalf("seed %d phases: %v", seed, err)
		}
		if _, err := textureDecoys(p, rng); err != nil {
			t.Fatalf("seed %d decoys: %v", seed, err)
		}
		_, f, err := renderTexture("AC7DFG", seed)
		if err != nil {
			t.Errorf("seed %d render: %v", seed, err)
			continue
		}
		if reason := validateTexture(f); reason != "" {
			t.Errorf("seed %d guard: %s", seed, reason)
		}
	}
}

func TestR037TextureAlphabetLayouts(t *testing.T) {
	for _, char := range textureAlphabet {
		answer := strings.Repeat(string(char), letterCount)
		for seed := range uint64(8) {
			rng := rand.New(rand.NewPCG(seed, seed^0x3701face))
			m, err := textureMasks(answer, rng)
			if err != nil {
				t.Errorf("synthetic %c seed %d masks: %v", char, seed, err)
				continue
			}
			if _, err := texturePhases(&m, rng); err != nil {
				t.Errorf("synthetic %c seed %d phases: %v", char, seed, err)
			}
		}
	}
}
