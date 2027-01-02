package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func enableVisualTestSite(t *testing.T, e *engine, modes []string) siteConfig {
	t.Helper()
	if err := e.configureVisualModes(candidateModes); err != nil {
		t.Fatal(err)
	}
	site := siteConfig{ID: "test", Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret")), Origins: []string{"https://test.example"}, VisualModes: modes}
	if err := e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	return site
}

func TestR029LiveMatrixAndPrivateBoundary(t *testing.T) {
	e := testEngine(t)
	enableVisualTestSite(t, e, candidateModes)
	ctx := context.Background()
	const origin = "https://test.example"
	images := map[[32]byte]bool{}
	answers := map[string]bool{}
	modes := append([]string{"r027"}, candidateModes...)
	// Capture actual freshly generated answers only inside this test process.
	var answer string
	e.generateQuestion = func(kind, level, mode string) (generated, error) {
		g, err := generateVisualQuestion(kind, level, mode)
		answer = g.answer
		return g, err
	}
	for _, mode := range modes {
		levels := []string{"hell"}
		if mode == "r027" {
			levels = candidateLevels[:4]
		}
		for _, level := range levels {
			t.Run(mode+"/"+level, func(t *testing.T) {
				q, err := e.issueVisualReplacing(ctx, "test", origin, level, "text-recognition", "visual", "", mode)
				if err != nil {
					t.Fatal(err)
				}
				valid := validTextAnswer(answer)
				if mode == "texture" {
					valid = validTextureAnswer(answer)
				}
				if !valid || answers[answer] {
					t.Fatal("fresh mixed character sample missing")
				}
				answers[answer] = true
                var raw []byte
                if mode == "texture" {
                    raw = q.TextureBits
                    if q.Image != "" || q.Mime != textureBitsetMIME || len(raw) != 60*textureFrameBytes || q.TextureFrames != 60 { t.Fatal("Texture bitset budget/format") }
                } else {
                    raw,err=base64.StdEncoding.DecodeString(q.Image)
                    if err!=nil||len(raw)>65536{t.Fatal("asset budget")}
                    im,err:=png.Decode(bytes.NewReader(raw));if err!=nil{t.Fatal(err)}
                    width,height:=264,96
                    if mode=="r027"{width,height=1056,288}
                    if im.Bounds().Dx()!=width||im.Bounds().Dy()!=height{t.Fatal("presentation dimensions")}
                }
				if q.RenderMode != mode || q.Presentation != visualPresentation(mode) {
					t.Fatal("presentation metadata")
				}
				sum := sha256.Sum256(raw)
				if images[sum] {
					t.Fatal("repeated image")
				}
				images[sum] = true
				public, _ := json.Marshal(q)
				for _, value := range []string{answer, `"answer"`, `"verifier"`, `"seed"`, `"glyphs"`} {
					if bytes.Contains(public, []byte(value)) {
						t.Fatal("private material disclosed")
					}
				}
				p := proof(q.Pow)
				if _, err = e.redeem(ctx, q.Token, "https://other.example", p, answer); err == nil {
					t.Fatal("origin bypass")
				}
				r, err := e.redeem(ctx, q.Token, origin, p, answer)
				if err != nil {
					t.Fatal("actual generated answer rejected", err)
				}
				if _, err = e.redeem(ctx, q.Token, origin, p, answer); err == nil {
					t.Fatal("challenge replay")
				}
				if _, err = e.verify(ctx, "wrong-secret", r.Token); err == nil {
					t.Fatal("wrong secret")
				}
				if v, err := e.verify(ctx, "test-secret", r.Token); err != nil || !v.Success {
					t.Fatal("business verification")
				}
				if _, err = e.verify(ctx, "test-secret", r.Token); err == nil {
					t.Fatal("response replay")
				}
			})
		}
	}
}

func TestR029PolicyFailClosedAndReplacement(t *testing.T) {
	e := testEngine(t)
	ctx := context.Background()
	const origin = "https://test.example"
	issue := func(mode, replace string) (challengeDTO, error) {
		return e.issueVisualReplacing(ctx, "test", origin, "hell", "text-recognition", "visual", replace, mode)
	}
	if _, err := issue("negative", ""); err == nil {
		t.Fatal("global default enabled experiments")
	}
	site := enableVisualTestSite(t, e, []string{"negative", "contour"})
	q, err := issue("negative", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"r027", "negative,contour", "texture", "unknown", strings.Repeat("x", 200), "../negative"} {
		if _, err = issue(mode, q.Token); err == nil {
			t.Fatal("mode policy bypass")
		}
	}
	c, _ := e.parse(q.Token, "challenge")
	var state int
	if err = e.db.QueryRow("SELECT state FROM challenges WHERE id=?", c.ID).Scan(&state); err != nil || state != 0 {
		t.Fatal("rejected replacement consumed challenge")
	}
	next, err := issue("contour", q.Token)
	if err != nil || next.Token == q.Token || next.RenderMode != "contour" {
		t.Fatal("cross-mode replacement")
	}
	if err = e.db.QueryRow("SELECT state FROM challenges WHERE id=?", c.ID).Scan(&state); err != nil || state != 1 {
		t.Fatal("replacement not atomic")
	}
	site.VisualModes = nil
	if err = e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	nc, _ := e.parse(next.Token, "challenge")
	if err = e.db.QueryRow("SELECT state FROM challenges WHERE id=?", nc.ID).Scan(&state); err != nil || state != 1 {
		t.Fatal("mode policy change did not invalidate")
	}
	if _, err = issue("negative", ""); err == nil {
		t.Fatal("site default enabled experiments")
	}
	site.VisualModes = []string{"unknown"}
	if err = e.syncSites([]siteConfig{site}); err == nil {
		t.Fatal("unknown config mode")
	}
	if err = e.configureVisualModes([]string{"unknown"}); err == nil {
		t.Fatal("unknown server mode")
	}
	site.VisualModes = []string{"negative"}
	site.Types = []string{"entry"}
	if err = e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	if _, err = issue("negative", ""); err == nil {
		t.Fatal("type policy bypass")
	}
	if _, err = e.issueVisualReplacing(ctx, "test", origin, "easy", "entry", "visual", "", "negative"); err == nil {
		t.Fatal("renderer on another type")
	}
}

func TestR029HTTPFailureAndStrictGrading(t *testing.T) {
	e := testEngine(t)
	enableVisualTestSite(t, e, candidateModes)
	h := newAPIHandler(e, "https://test.example", "test", "test-secret")
	var answer string
	e.generateQuestion = func(kind, level, mode string) (generated, error) {
		g, err := generateVisualQuestion(kind, level, mode)
		answer = g.answer
		return g, err
	}
	issue := func() challengeDTO {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/challenge", strings.NewReader(`{"site_key":"test","origin":"https://test.example","type":"text-recognition","mode":"visual","level":"hell","render_mode":"negative"}`))
		r.Header.Set("Origin", "https://test.example")
		h.ServeHTTP(w, r)
		var q challengeDTO
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &q) != nil {
			t.Fatal("issue", w.Code)
		}
		return q
	}
	for _, wrong := range []string{"wrong", "case", "expired"} {
		q := issue()
		input := answer
		if wrong == "case" {
			for i, c := range []byte(input) {
				if c >= 'A' && c <= 'Z' {
					input = input[:i] + string(c+32) + input[i+1:]
					break
				}
			}
		} else if wrong == "wrong" {
			input = "AAAAA0"
		} else {
			c, _ := e.parse(q.Token, "challenge")
			if _, err := e.db.Exec("UPDATE challenges SET expires=0 WHERE id=?", c.ID); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), input); (err == nil) != (wrong == "case") {
			t.Fatal("wrong acceptance or case-fold rejection", wrong, err)
		}
	}
	q := issue()
	correct := answer
	e.generateQuestion = func(string, string, string) (generated, error) { return generated{}, errRejected }
	body, _ := json.Marshal(map[string]string{"site_key": "test", "origin": "https://test.example", "type": "text-recognition", "mode": "visual", "level": "hell", "render_mode": "negative", "replace_challenge": q.Token})
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/challenge", bytes.NewReader(body))
	r.Header.Set("Origin", "https://test.example")
	h.ServeHTTP(w, r)
	if w.Code != 400 || !strings.Contains(w.Body.String(), "request-rejected") {
		t.Fatal("generation failure not rejected")
	}
	if _, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), correct); err != nil {
		t.Fatal("failed generation consumed old challenge")
	}
}

func TestR029CandidateConcurrencyAndPolicyRevocation(t *testing.T) {
	e := testEngine(t)
	site := enableVisualTestSite(t, e, candidateModes)
	ctx := context.Background()
	const origin = "https://test.example"
	var answer string
	e.generateQuestion = func(kind, level, mode string) (generated, error) {
		g, err := generateVisualQuestion(kind, level, mode)
		answer = g.answer
		return g, err
	}
	q, err := e.issueVisualReplacing(ctx, "test", origin, "hell", "text-recognition", "visual", "", "texture")
	if err != nil {
		t.Fatal(err)
	}
	e2, err := openEngine(e.path, e.master)
	if err != nil {
		t.Fatal(err)
	}
	defer e2.db.Close()
	p := proof(q.Pow)
	var won atomic.Int32
	var wg sync.WaitGroup
	var response string
	var mu sync.Mutex
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			target := e
			if i%2 == 1 {
				target = e2
			}
			r, err := target.redeem(ctx, q.Token, origin, p, answer)
			if err == nil {
				won.Add(1)
				mu.Lock()
				response = r.Token
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if won.Load() != 1 {
		t.Fatal("candidate redeem winners", won.Load())
	}
	site.VisualModes = nil
	if err = e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	if _, err = e2.verify(ctx, "test-secret", response); err == nil {
		t.Fatal("mode revocation left response valid")
	}
}

func TestR029RuntimeBatch(t *testing.T) {
	for _, mode := range append([]string{"r027"}, candidateModes...) {
		durations := []int64{}
		maximum := 0
		levels := []string{"hell"}
		if mode == "r027" {
			levels = candidateLevels[:4]
		}
		for _, level := range levels {
			for range 5 {
				start := time.Now()
				g, err := generateVisualQuestion("text-recognition", level, mode)
				if err != nil {
					t.Fatal(mode, level, err)
				}
				durations = append(durations, time.Since(start).Microseconds())
				raw, err := base64.StdEncoding.DecodeString(g.image)
                if mode == "texture" { raw = g.textureBits }
				if err != nil || len(raw) > 65536 {
					t.Fatal("PNG budget")
				}
				maximum = max(maximum, len(raw))
			}
		}
		sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
		t.Logf("%s n=%d maximum_asset_bytes=%d p50_us=%d p95_us=%d (this host/process only)", mode, len(durations), maximum, durations[len(durations)/2], durations[len(durations)*95/100])
	}
}
