package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestR029CrossOriginSDK(t *testing.T) {
	for _, tool := range []string{"node", "chromium"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("BLOCKED: Linux browser tool missing: " + tool)
		}
	}
	e := testEngine(t)
	var handler http.Handler
	ready := make(chan struct{})
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-ready; handler.ServeHTTP(w, r) }))
	defer service.Close()
	application := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/init.js" {
			w.Header().Set("Content-Type", "text/javascript")
			fmt.Fprint(w, `window.widget=EpoCHA.mount('#slot',{siteKey:'test'});`)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<!doctype html><html><head><script src="%s/widget.js" defer></script><script src="%s/hold.js" defer></script><script src="/init.js" defer></script></head><body><div id="slot"></div></body></html>`, service.URL, service.URL)
	}))
	defer application.Close()
	if err := e.configureVisualModes(allVisualModes()); err != nil {
		t.Fatal(err)
	}
	site := siteConfig{ID: "test", Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", "test-secret")), Origins: []string{application.URL}, VisualModes: []string{"negative", "relief", "adaptive-negative", "adaptive", "flashlight"}}
	if err := e.syncSites([]siteConfig{site}); err != nil {
		t.Fatal(err)
	}
	api, static := newAPIHandler(e, service.URL, "test", "test-secret"), newHandler()
	handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) > 5 && r.URL.Path[:5] == "/api/" || r.URL.Path == "/siteverify" {
			api.ServeHTTP(w, r)
		} else {
			static.ServeHTTP(w, r)
		}
	})
	close(ready)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "docs/r029-sdk.mjs", service.URL, application.URL)
	log, err := cmd.CombinedOutput()
	if out := os.Getenv("EPOCHA_R029_SDK_OUT"); out != "" {
		if writeErr := os.WriteFile(filepath.Join(out, "sdk.txt"), log, 0600); writeErr != nil {
			t.Fatal(writeErr)
		}
	}
	if err != nil {
		t.Fatalf("cross-origin SDK: %v\n%s", err, log)
	}
	t.Log(string(log))
}
