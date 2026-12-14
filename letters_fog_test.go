package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/png"
	"testing"
)

func TestFogProfilesRenderBoundedAtlas(t *testing.T) {
	for _, level := range []string{"classic", "easy", "standard", "enhanced", "hell"} {
		for range 12 {
			q, err := generateVeiledLetters(level)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := base64.StdEncoding.DecodeString(q.image)
			if err != nil || len(raw) > 65536 {
				t.Fatal("fog sprite exceeds the image contract")
			}
			im, err := png.Decode(bytes.NewReader(raw))
			if err != nil || im.Bounds().Dx() != frameWidth*frameColumns || im.Bounds().Dy() != frameHeight*frameRows {
				t.Fatal("invalid fog sprite")
			}
		}
	}
}

func TestNewFogLevelsAreScopedAndRetainExactCase(t *testing.T) {
	e := testEngine(t)
	site := enableVisualTestSite(t, e, []string{"negative"})
	ctx := context.Background()
	const origin = "https://test.example"
	for _, level := range []string{"classic", "hell"} {
		q, err := e.issue(ctx, "test", origin, level, "letters-veil", "visual")
		wantMode := map[string]string{"classic": "r027", "hell": "negative"}[level]
		if err != nil || q.Level != level || q.RenderMode != wantMode || !q.CaseSensitive || q.Choices != 0 {
			t.Fatalf("fog contract %s: %v", level, err)
		}
		for _, kind := range []string{"entry", "hold", "missing", "count"} {
			if _, err := e.issue(ctx, "test", origin, level, kind, "visual"); err == nil {
				t.Fatalf("%s accepted fog level %s", kind, level)
			}
		}
	}
	site.Types = []string{"text-recognition"}
	site.Levels = []string{"classic"}
	if err := e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.issue(ctx, "test", origin, "hell", "letters-veil", "visual"); err == nil {
		t.Fatal("fog level bypassed site policy")
	}
}

func TestReplaceFogChallengeConsumesOldToken(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	const origin = "https://test.example"
	q, err := e.issue(ctx, "test", origin, "standard", "letters-veil", "visual")
	if err != nil {
		t.Fatal(err)
	}
	c, err := e.parse(q.Token, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec("UPDATE challenges SET verifier=? WHERE id=?", append([]byte{2}, e.digest("answer/text-recognition-v1", c.ID+":Ab0lI1")...), c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.issueReplacing(ctx, "test", origin, "standard", "count", "visual", q.Token); err == nil {
		t.Fatal("a token from a different type replaced the fog challenge")
	}
	newQuestion, err := e.issueReplacing(ctx, "test", origin, "standard", "letters-veil", "visual", q.Token)
	if err != nil || newQuestion.Token == q.Token {
		t.Fatalf("replacement failed: %v", err)
	}
	if _, err := e.redeem(ctx, q.Token, origin, proof(q.Pow), "Ab0lI1"); err == nil {
		t.Fatal("previous challenge could still be redeemed")
	}
	if _, err := e.issueReplacing(ctx, "test", origin, "standard", "letters-veil", "visual", q.Token); err == nil {
		t.Fatal("a replaced challenge could be used again to mint a replacement")
	}
}
