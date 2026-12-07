package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testEngine(t *testing.T) *engine {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	e, err := openEngine(filepath.Join(t.TempDir(), "test.db"), key)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.db.Close() })
	if err = e.putSite("test", "test-secret", []string{"https://test.example"}, true); err != nil {
		t.Fatal(err)
	}
	return e
}

func issueTest(t *testing.T, e *engine) challengeDTO {
	t.Helper()
	q, err := e.issue(context.Background(), "test", "https://test.example", "easy", "entry", "visual")
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func TestAPIWrongSecretDoesNotConsume(t *testing.T) {
	e := testEngine(t)
	q := issueTest(t, e)
	r, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.verify(context.Background(), "wrong", r.Token); err == nil {
		t.Fatal("wrong secret accepted")
	}
	if _, err = e.verify(context.Background(), "test-secret", r.Token); err != nil {
		t.Fatal(err)
	}
	if _, err = e.verify(context.Background(), "test-secret", r.Token); err == nil {
		t.Fatal("replay accepted")
	}
}

func TestAPIChallengeOneAttemptAndTamper(t *testing.T) {
	e := testEngine(t)
	q := issueTest(t, e)
	if _, err := e.redeem(context.Background(), q.Token+"x", "https://test.example", proof(q.Pow), "continue"); err == nil {
		t.Fatal("tampered accepted")
	}
	if _, err := e.redeem(context.Background(), q.Token, "https://evil.example", proof(q.Pow), "continue"); err == nil {
		t.Fatal("origin accepted")
	}
	if _, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "wrong"); err == nil {
		t.Fatal("wrong accepted")
	}
	if _, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue"); err == nil {
		t.Fatal("second attempt accepted")
	}
}

func TestSignedDifficultyMatchesAuthoritativeRow(t *testing.T) {
	e := testEngine(t)
	q := issueTest(t, e)
	c, err := e.parse(q.Token, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	if c.Bits != q.Pow.Bits {
		t.Fatal("difficulty not covered by signature")
	}
	if _, err = e.db.Exec("UPDATE challenges SET bits=bits+1 WHERE id=?", c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue"); err == nil {
		t.Fatal("signed difficulty differs from authoritative row")
	}
}

func TestAPIConcurrentTwoHandlesAndRestart(t *testing.T) {
	e := testEngine(t)
	q := issueTest(t, e)
	p := proof(q.Pow)
	e2, err := openEngine(e.path, e.master)
	if err != nil {
		t.Fatal(err)
	}
	defer e2.db.Close()
	var successes atomic.Int32
	var wg sync.WaitGroup
	var response string
	var mu sync.Mutex
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			target := e
			if i%2 == 1 {
				target = e2
			}
			r, err := target.redeem(context.Background(), q.Token, "https://test.example", p, "continue")
			if err == nil {
				successes.Add(1)
				mu.Lock()
				response = r.Token
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatalf("redeem winners=%d", successes.Load())
	}
	if _, err = e.verify(context.Background(), "test-secret", response); err != nil {
		t.Fatal(err)
	}
	e3, err := openEngine(e.path, e.master)
	if err != nil {
		t.Fatal(err)
	}
	defer e3.db.Close()
	if _, err = e3.verify(context.Background(), "test-secret", response); err == nil {
		t.Fatal("restart replay accepted")
	}
}

func TestAPIExpiryAndDisabledSite(t *testing.T) {
	e := testEngine(t)
	q := issueTest(t, e)
	if _, err := e.db.Exec("UPDATE challenges SET expires=0"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue"); err == nil {
		t.Fatal("expired accepted")
	}
	q = issueTest(t, e)
	if _, err := e.db.Exec("UPDATE sites SET enabled=0 WHERE id='test'"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue"); err == nil {
		t.Fatal("disabled accepted")
	}
}

func TestAPIHTTPBoundsAndPrivateData(t *testing.T) {
	e := testEngine(t)
	h := newAPIHandler(e, "https://test.example", "test", "test-secret")
	for _, path := range []string{"/api/admin/sites", "/api/unknown"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Fatalf("unknown API %s: %d", path, w.Code)
		}
	}
	for _, body := range []string{`{"site_key":"test","origin":"https://test.example","level":"easy","type":"entry","mode":"visual","extra":1}`, strings.Repeat("x", 17000)} {
		r := httptest.NewRequest("POST", "/api/challenge", strings.NewReader(body))
		r.Header.Set("Origin", "https://test.example")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code < 400 {
			t.Fatal("invalid body accepted")
		}
	}
	q := issueTest(t, e)
	b, _ := json.Marshal(q)
	for _, s := range []string{"test-secret", "verifier", "master", "expected", "answer"} {
		if bytes.Contains(b, []byte(s)) {
			t.Fatalf("private term in DTO: %s", s)
		}
	}
	if q.Expires <= time.Now().Unix() {
		t.Fatal("expiry missing")
	}
}

func TestCatalogAndFreshAssets(t *testing.T) {
	e := testEngine(t)
	for _, level := range []string{"easy", "standard", "enhanced"} {
		seen := map[string]bool{}
		for _, item := range catalog() {
			if item.ID == "accessible" {
				continue
			}
			seen[item.ID] = true
			if item.ID != "entry" && item.ID != "hold" {
				if _, err := e.issue(context.Background(), "test", "https://test.example", level, item.ID, "visual"); err == nil {
					t.Fatal("archived material signed as a challenge", item.ID)
				}
				g, err := generate(item.ID, level)
				if err != nil || g.image == "" {
					t.Fatal("archive renderer lost", item.ID)
				}
				continue
			}
			q, err := e.issue(context.Background(), "test", "https://test.example", level, item.ID, "visual")
			if err != nil {
				t.Fatal(item.ID, err)
			}
			if q.Token == "" || q.Instruction == "" {
				t.Fatal("empty challenge")
			}
		}
		if len(seen) < 11 {
			t.Fatalf("%s has %d types", level, len(seen))
		}
	}
	q1, _ := generate("count", "easy")
	q2, _ := generate("count", "easy")
	if q1.image == q2.image {
		t.Fatal("fixed material")
	}
}

func TestHoldProgressReleaseAndLatch(t *testing.T) {
	e := testEngine(t)
	q, err := e.issue(context.Background(), "test", "https://test.example", "easy", "hold", "visual")
	if err != nil {
		t.Fatal(err)
	}
	c, err := e.parse(q.Token, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue"); err == nil {
		t.Fatal("unfinished hold accepted")
	}
	if _, err = e.hold(context.Background(), q.Token, "https://test.example", true); err != nil {
		t.Fatal(err)
	}
	if _, err = e.db.Exec("UPDATE holds SET last_ms=?,progress=30,down=1 WHERE id=?", time.Now().Add(-500*time.Millisecond).UnixMilli(), c.ID); err != nil {
		t.Fatal(err)
	}
	r, err := e.hold(context.Background(), q.Token, "https://test.example", false)
	if err != nil || r.Progress <= 30 {
		t.Fatalf("hold did not advance: %+v %v", r, err)
	}
	if _, err = e.db.Exec("UPDATE holds SET last_ms=? WHERE id=?", time.Now().Add(-500*time.Millisecond).UnixMilli(), c.ID); err != nil {
		t.Fatal(err)
	}
	r2, err := e.hold(context.Background(), q.Token, "https://test.example", false)
	if err != nil || r2.Progress >= r.Progress {
		t.Fatalf("release did not retreat: %+v %v", r2, err)
	}
	if _, err = e.db.Exec("UPDATE holds SET last_ms=?,progress=100,down=0 WHERE id=?", time.Now().Add(-10*time.Second).UnixMilli(), c.ID); err != nil {
		t.Fatal(err)
	}
	r, err = e.hold(context.Background(), q.Token, "https://test.example", false)
	if err != nil || !r.Complete || r.Progress != 100 {
		t.Fatal("completed progress did not latch")
	}
	if _, err = e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue"); err != nil {
		t.Fatal(err)
	}
}

func TestRetiredTextChallengeAndSitePolicy(t *testing.T) {
	e := testEngine(t)
	if _, err := e.db.Exec("UPDATE sites SET accessible=0 WHERE id='test'"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.issue(context.Background(), "test", "https://test.example", "easy", "entry", "accessible"); err == nil {
		t.Fatal("policy bypass")
	}
	if _, err := e.issue(context.Background(), "test", "https://test.example", "easy", "accessible", "visual"); err == nil {
		t.Fatal("accessible type bypassed mode policy")
	}
	if _, err := e.db.Exec("UPDATE sites SET accessible=1 WHERE id='test'"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.issue(context.Background(), "test", "https://test.example", "easy", "entry", "accessible"); err == nil {
		t.Fatal("legacy site flag enabled the retired text challenge")
	}
	h := newAPIHandler(e, "https://test.example", "test", "test-secret")
	catalogResponse := httptest.NewRecorder()
	h.ServeHTTP(catalogResponse, httptest.NewRequest("GET", "/api/catalog", nil))
	if catalogResponse.Code != 200 || strings.Contains(catalogResponse.Body.String(), `"id":"accessible"`) {
		t.Fatal("retired text challenge still listed")
	}
	material := httptest.NewRecorder()
	h.ServeHTTP(material, httptest.NewRequest("GET", "/api/material?type=accessible&level=easy", nil))
	if material.Code != 400 {
		t.Fatal("retired text material served")
	}
	if _, err := e.db.Exec(`INSERT INTO policies(site,types,levels) VALUES('test','["count"]','["standard"]')`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.issue(context.Background(), "test", "https://test.example", "easy", "count", "visual"); err == nil {
		t.Fatal("level policy bypass")
	}
	if _, err := e.issue(context.Background(), "test", "https://test.example", "standard", "entry", "visual"); err == nil {
		t.Fatal("type policy bypass")
	}
}

func TestAPICrossSiteAndNoAnswerPersistence(t *testing.T) {
	e := testEngine(t)
	if err := e.putSite("second", "second-secret", []string{"https://test.example"}, true); err != nil {
		t.Fatal(err)
	}
	q := issueTest(t, e)
	r, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.verify(context.Background(), "second-secret", r.Token); err == nil {
		t.Fatal("cross-site secret accepted")
	}
	if _, err = e.verify(context.Background(), "test-secret", r.Token); err != nil {
		t.Fatal("wrong secret consumed legitimate response")
	}
	var verifier []byte
	if err = e.db.QueryRow("SELECT verifier FROM challenges LIMIT 1").Scan(&verifier); err != nil {
		t.Fatal(err)
	}
	if len(verifier) != 32 || bytes.Contains(verifier, []byte("continue")) {
		t.Fatal("plaintext verifier")
	}
}
