package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func loadingAPI(t *testing.T, e *engine, path string, body any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", path, bytes.NewReader(raw))
	r.Header.Set("Origin", "https://test.example")
	w := httptest.NewRecorder()
	newAPIHandler(e, "https://test.example", "test", "test-secret").ServeHTTP(w, r)
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return w.Code, out
}

func loadingFixture(t *testing.T) *engine {
	t.Helper()
	e := testEngine(t)
	enableVisualTestSite(t, e, []string{"texture"})
	e.generateQuestion = func(_, _, _ string) (generated, error) {
		return generated{answer: "AC7DFQ", mime: "image/png", image: "AA==", textureFrames: 750}, nil
	}
	return e
}

func prepareFixture(t *testing.T, e *engine) map[string]any {
	t.Helper()
	status, q := loadingAPI(t, e, "/api/challenge", map[string]any{"site_key": "test", "origin": "https://test.example", "type": "text-recognition", "mode": "visual", "level": "hell", "render_mode": "texture", "prepare": true})
	if status != 200 || q["requires_activation"] != true {
		t.Fatalf("prepare status=%d, requires_activation=%v", status, q["requires_activation"])
	}
	return q
}

func TestR044TextureLoadingActivationAndConsumption(t *testing.T) {
	e := loadingFixture(t)
	q := prepareFixture(t, e)
	loadToken := q["challenge"].(string)
	c, err := e.parse(loadToken, "texture-load")
	if err != nil || c.Expires-time.Now().Unix() < 88 || c.Expires-time.Now().Unix() > 90 {
		t.Fatal("bounded preparation token", err)
	}
	if _, err := e.parse(loadToken, "challenge"); err == nil {
		t.Fatal("preparation accepted as challenge")
	}
	var p powSpec
	raw, _ := json.Marshal(q["pow"])
	if json.Unmarshal(raw, &p) != nil {
		t.Fatal("proof spec")
	}
	if _, err := e.redeem(t.Context(), loadToken, c.Origin, proof(p), "AC7DFQ"); err == nil {
		t.Fatal("pending challenge redeemed")
	}
	for _, token := range []string{loadToken + "x", e.sign(claims{"texture-load", c.ID, "other", c.Origin, c.Expires, c.Bits})} {
		if status, _ := loadingAPI(t, e, "/api/challenge/activate", map[string]any{"challenge": token, "origin": c.Origin}); status != 400 {
			t.Fatal("invalid token accepted", status)
		}
	}
	if status, _ := loadingAPI(t, e, "/api/challenge/activate", map[string]any{"challenge": loadToken, "origin": "https://other.example"}); status != 400 {
		t.Fatal("origin mismatch accepted")
	}
	status, active := loadingAPI(t, e, "/api/challenge/activate", map[string]any{"challenge": loadToken, "origin": c.Origin})
	if status != http.StatusOK {
		t.Fatal("activation", status)
	}
	start, err := e.parse(active["challenge"].(string), "challenge")
	if err != nil || start.ID != c.ID || start.Expires-time.Now().Unix() < 24 || start.Expires-time.Now().Unix() > 25 {
		t.Fatal("fresh answer deadline", err)
	}
	if status, _ := loadingAPI(t, e, "/api/challenge/activate", map[string]any{"challenge": loadToken, "origin": c.Origin}); status != 400 {
		t.Fatal("activation replay extended TTL")
	}
	r, err := e.redeem(t.Context(), active["challenge"].(string), c.Origin, proof(p), "ac7dfq")
	if err != nil {
		t.Fatal("activated correct answer", err)
	}
	if _, err := e.redeem(t.Context(), active["challenge"].(string), c.Origin, proof(p), "AC7DFQ"); err == nil {
		t.Fatal("challenge replay")
	}
	if _, err := e.verify(t.Context(), "wrong-secret", r.Token); err == nil {
		t.Fatal("wrong secret")
	}
	if v, err := e.verify(t.Context(), "test-secret", r.Token); err != nil || !v.Success {
		t.Fatal("business verification", err)
	}
	if _, err := e.verify(t.Context(), "test-secret", r.Token); err == nil {
		t.Fatal("business token replay")
	}
}

func TestR044TextureActivationFailurePreservesPending(t *testing.T) {
	e := loadingFixture(t)
	q := prepareFixture(t, e)
	token := q["challenge"].(string)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := e.activateTexture(ctx, token, "https://test.example"); err == nil {
		t.Fatal("cancelled activation succeeded")
	}
	if _, err := e.db.Exec(`CREATE TRIGGER deny_activation BEFORE UPDATE OF state ON challenges WHEN NEW.state=0 BEGIN SELECT RAISE(ABORT,'fixture'); END`); err != nil {
		t.Fatal(err)
	}
	if status, _ := loadingAPI(t, e, "/api/challenge/activate", map[string]any{"challenge": token, "origin": "https://test.example"}); status != 400 {
		t.Fatal("failed update accepted")
	}
	var state int
	if err := e.db.QueryRow("SELECT state FROM challenges").Scan(&state); err != nil || state != 2 {
		t.Fatal("failed activation consumed pending state", state, err)
	}
	if _, err := e.db.Exec("DROP TRIGGER deny_activation"); err != nil {
		t.Fatal(err)
	}
	if status, _ := loadingAPI(t, e, "/api/challenge/activate", map[string]any{"challenge": token, "origin": "https://test.example"}); status != 200 {
		t.Fatal("pending activation could not retry", status)
	}
}

func TestR044TextureLoadingConcurrencyRestartAndPolicy(t *testing.T) {
	e := loadingFixture(t)
	q := prepareFixture(t, e)
	other, err := openEngine(e.path, e.master)
	if err != nil {
		t.Fatal(err)
	}
	defer other.db.Close()
	if err := other.configureVisualModes([]string{"texture"}); err != nil {
		t.Fatal(err)
	}
	statuses := make(chan int, 2)
	var wg sync.WaitGroup
	for _, handle := range []*engine{e, other} {
		wg.Go(func() {
			status, _ := loadingAPI(t, handle, "/api/challenge/activate", map[string]any{"challenge": q["challenge"], "origin": "https://test.example"})
			statuses <- status
		})
	}
	wg.Wait()
	close(statuses)
	accepted := 0
	for status := range statuses {
		if status == 200 {
			accepted++
		}
	}
	if accepted != 1 {
		t.Fatal("activation must commit exactly once", accepted)
	}
	if err := other.db.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, err := openEngine(e.path, e.master)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.db.Close()
	if err := restarted.configureVisualModes([]string{"texture"}); err != nil {
		t.Fatal(err)
	}
	if status, _ := loadingAPI(t, restarted, "/api/challenge/activate", map[string]any{"challenge": q["challenge"], "origin": "https://test.example"}); status != 400 {
		t.Fatal("reopened handle accepted replay")
	}
	for _, mutation := range []string{"UPDATE sites SET enabled=0 WHERE id='test'", "UPDATE visual_policies SET modes='[]' WHERE site='test'", "INSERT OR REPLACE INTO policies(site,types,levels) VALUES('test','[]','[\"easy\"]')", "UPDATE challenges SET expires=0 WHERE state=2"} {
		t.Run(mutation, func(t *testing.T) {
			engine := loadingFixture(t)
			pending := prepareFixture(t, engine)
			if _, err := engine.db.Exec(mutation); err != nil {
				t.Fatal(err)
			}
			if status, _ := loadingAPI(t, engine, "/api/challenge/activate", map[string]any{"challenge": pending["challenge"], "origin": "https://test.example"}); status != 400 {
				t.Fatal("revoked or expired preparation activated", status)
			}
		})
	}
}

func TestR044TextureCompositorPreservesEveryPixel(t *testing.T) {
	fast, err := newTextureFlow("AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	reference, err := newTextureFlow("AC7DFQ", "hell", 4201)
	if err != nil {
		t.Fatal(err)
	}
	for frame := range 750 {
		got, _, err := fast.next(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if frame > 0 {
			reference.motion.step(1. / textureFPS)
		}
		mask := reference.scene.masks(float64(frame) / textureFPS)
		want := image.NewPaletted(got.Rect, got.Palette)
		var sn, cs [letterCount + 1]float64
		for i, a := range reference.motion.angle {
			sn[i], cs[i] = math.Sincos(a)
		}
		for y := range frameHeight {
			for x := range frameWidth {
				owner := textureOwner(mask, x, y)
				cx, cy := textureCenter(owner)
				u, v := float64(x)+.5-cx, float64(y)+.5-cy
				sx, sy := cx+cs[owner]*u+sn[owner]*v, cy-sn[owner]*u+cs[owner]*v
				want.Pix[y*frameWidth+x] = reference.bit(owner, int(math.Floor(sx/2)), int(math.Floor(sy/2)))
			}
		}
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatal("compositor changed displayed pixels", frame)
		}
		reference.frame++
	}
}

func TestR044TextureLoadingBudgetAndSelection(t *testing.T) {
	e := loadingFixture(t)
	for i := range 128 {
		id := strings.Repeat("x", i+1)
		if _, err := e.db.Exec("INSERT INTO challenges(id,site,origin,kind,mode,level,expires,issued,verifier,nonce,bits,state) VALUES(?,'test','https://test.example','text-recognition','visual','hell',?,?,?,'nonce',1,2)", id, time.Now().Unix()+90, time.Now().Unix(), []byte{1}); err != nil {
			t.Fatal(err)
		}
	}
	calls := 0
	e.generateQuestion = func(_, _, _ string) (generated, error) { calls++; return generated{}, nil }
	status, _ := loadingAPI(t, e, "/api/challenge", map[string]any{"site_key": "test", "origin": "https://test.example", "type": "text-recognition", "mode": "visual", "level": "hell", "render_mode": "texture", "prepare": true})
	if status != 400 || calls != 0 {
		t.Fatal("pending rows bypassed budget", status, calls)
	}
	status, _ = loadingAPI(t, e, "/api/challenge", map[string]any{"site_key": "test", "origin": "https://test.example", "type": "hold", "mode": "visual", "level": "easy", "prepare": true})
	if status != 400 || calls != 0 {
		t.Fatal("prepare allowed for another question")
	}
}

func TestR044TexturePreparationWithImplicitSelection(t *testing.T) {
	e := loadingFixture(t)
	common := map[string]any{"site_key": "test", "origin": "https://test.example", "type": "text-recognition", "mode": "visual", "level": "hell", "prepare": true}
	status, q := loadingAPI(t, e, "/api/challenge", common)
	if status != 200 || q["requires_activation"] != true {
		t.Fatal("site-default Texture did not prepare", status)
	}
	common["level"], common["render_mode"] = "easy", "r027"
	status, q = loadingAPI(t, e, "/api/challenge", common)
	if status != 200 || q["requires_activation"] == true {
		t.Fatal("non-Texture text must retain direct challenge", status)
	}
}

type blockedTextureWriter struct {
	*httptest.ResponseRecorder
	entered chan struct{}
	release chan struct{}
}

func (w blockedTextureWriter) Write(b []byte) (int, error) {
	close(w.entered)
	<-w.release
	return w.ResponseRecorder.Write(b)
}

func TestR044TextureSlowDeliveryIsBounded(t *testing.T) {
	e := loadingFixture(t)
	h := newAPIHandler(e, "https://test.example", "test", "test-secret")
	body := `{"site_key":"test","origin":"https://test.example","type":"text-recognition","mode":"visual","level":"hell","render_mode":"texture","prepare":true}`
	request := func() *http.Request {
		r := httptest.NewRequest("POST", "/api/challenge", strings.NewReader(body))
		r.Header.Set("Origin", "https://test.example")
		return r
	}
	var wg sync.WaitGroup
	var releases []chan struct{}
	t.Cleanup(func() {
		for _, release := range releases {
			close(release)
		}
		wg.Wait()
	})
	for range 2 {
		w := blockedTextureWriter{httptest.NewRecorder(), make(chan struct{}), make(chan struct{})}
		releases = append(releases, w.release)
		wg.Go(func() { h.ServeHTTP(w, request()) })
		select {
		case <-w.entered:
		case <-time.After(2 * time.Second):
			t.Fatal("fixture did not reach blocked delivery")
		}
		if w.Code != 200 {
			t.Fatal("fixture response", w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, request())
	if w.Code != 429 || w.Header().Get("Retry-After") != "1" {
		t.Fatal("slow deliveries did not bound subsequent allocation", w.Code)
	}
	for _, kind := range []string{"entry", "hold"} {
		r := httptest.NewRequest("POST", "/api/challenge", strings.NewReader(`{"site_key":"test","origin":"https://test.example","type":"`+kind+`","mode":"visual","level":"easy"}`))
		r.Header.Set("Origin", "https://test.example")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal("slow text delivery blocked another question", kind, w.Code)
		}
	}
}

func TestR044TextureActivationAcrossActualProcessExit(t *testing.T) {
	type fixture struct {
		Path, Token string
		Key         []byte
		Accept      bool
	}
	if path := os.Getenv("EPOCHA_QA_TEXTURE_ACTIVATION"); path != "" {
		raw, err := os.ReadFile(path)
		var f fixture
		if err != nil || json.Unmarshal(raw, &f) != nil {
			t.Fatal("invalid private process fixture", err)
		}
		e, err := openEngine(f.Path, f.Key)
		if err != nil {
			t.Fatal(err)
		}
		defer e.db.Close()
		if err := e.configureVisualModes([]string{"texture"}); err != nil {
			t.Fatal(err)
		}
		_, err = e.activateTexture(t.Context(), f.Token, "https://test.example")
		if (err == nil) != f.Accept {
			t.Fatal("actual process activation result differs", err)
		}
		return
	}
	e := loadingFixture(t)
	q := prepareFixture(t, e)
	f := fixture{Path: e.path, Token: q["challenge"].(string), Key: e.master}
	if err := e.db.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "activation.json")
	for _, accept := range []bool{true, false} {
		f.Accept = accept
		raw, _ := json.Marshal(f)
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestR044TextureActivationAcrossActualProcessExit$")
		cmd.Env = append(os.Environ(), "EPOCHA_QA_TEXTURE_ACTIVATION="+path)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("activation subprocess: %v: %s", err, output)
		}
	}
}

func TestR044TextureRandomGenerationReliability(t *testing.T) {
	for i := range 64 {
		_, err := generateVisualQuestion("text-recognition", "hell", "texture")
		if err != nil {
			t.Errorf("generation %d: %v", i, err)
		}
	}
}

func TestR044TextureEveryGlyphAcrossEntireMotionEnvelope(t *testing.T) {
	for _, char := range textureAlphabet {
		flow, err := newTextureFlow(strings.Repeat(string(char), 6), "classic", 4201)
		if err != nil {
			t.Fatal(err)
		}
		for frame := range 900 {
			flow.frame = frame
			if _, err := flow.currentMask(); err != nil {
				t.Errorf("glyph U+%04X, frame %d: %v", char, frame, err)
				break
			}
		}
	}
}
