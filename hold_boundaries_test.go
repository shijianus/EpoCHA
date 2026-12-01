package main

import (
	"context"
	"math"
	"testing"
	"time"
)

func TestHoldVariableSpeedAndDisconnect(t *testing.T) {
	e := testEngine(t)
	q, err := e.issue(context.Background(), "test", "https://test.example", "easy", "hold", "visual")
	if err != nil {
		t.Fatal(err)
	}
	c, _ := e.parse(q.Token, "challenge")
	advance := func(phase float64) float64 {
		t.Helper()
		now := time.Now().UnixMilli()
		_, err := e.db.Exec("UPDATE holds SET progress=20,last_ms=?,down=1,speed=25,phase=? WHERE id=?", now-400, phase-float64(now)/700, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		r, err := e.hold(context.Background(), q.Token, "https://test.example", true)
		if err != nil {
			t.Fatal(err)
		}
		return r.Progress - 20
	}
	fast, slow := advance(math.Pi/2), advance(3*math.Pi/2)
	if fast < slow*1.5 {
		t.Fatalf("no meaningful speed change: %.2f %.2f", fast, slow)
	}
	_, err = e.db.Exec("UPDATE holds SET progress=70,last_ms=?,down=1 WHERE id=?", time.Now().Add(-2*time.Second).UnixMilli(), c.ID)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.hold(context.Background(), q.Token, "https://test.example", true)
	if err != nil || r.Progress >= 70 || r.Complete {
		t.Fatalf("disconnect advanced progress: %+v %v", r, err)
	}
	if _, err = e.hold(context.Background(), q.Token, "https://other.example", true); err == nil {
		t.Fatal("origin mismatch accepted")
	}
	_, err = e.db.Exec("UPDATE challenges SET expires=? WHERE id=?", time.Now().Add(-time.Second).Unix(), c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.hold(context.Background(), q.Token, "https://test.example", true); err == nil {
		t.Fatal("expired hold accepted")
	}
}
