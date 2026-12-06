package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestDefaultPublicOriginMatchesPublishedPreview(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), defaultPreviewOrigin+"/") {
		t.Fatal("default site origin does not match the published preview")
	}
}

func TestPublicSurface(t *testing.T) {
	h := newHandler()
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/", 200}, {"HEAD", "/", 200}, {"GET", "/app.css", 200},
		{"GET", "/app.js", 200}, {"GET", "/healthz", 200},
		{"GET", "/api/admin/sites", 404}, {"GET", "/siteverify", 404},
		{"GET", "/docs/DESIGN.md", 404}, {"GET", "/../go.mod", 404},
		{"GET", "/%2e%2e/go.mod", 404}, {"POST", "/", 405},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d", w.Code, tc.want)
			}
			if w.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Fatal("missing nosniff")
			}
			if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'") {
				t.Fatal("missing CSP")
			}
			if tc.method == "HEAD" && w.Body.Len() != 0 {
				t.Fatal("HEAD has body")
			}
		})
	}
}

func TestPreviewIdentity(t *testing.T) {
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, httptest.NewRequest("GET", "/materials", nil))
	if !strings.Contains(w.Body.String(), "epocha-api-bank-20261129") || !strings.Contains(w.Body.String(), "工程闭环") {
		t.Fatal("preview boundary missing")
	}
}

func TestBoundedLimiterConcurrent(t *testing.T) {
	l := newLimiter()
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 30; j++ {
				l.allow()
			}
		}()
	}
	wg.Wait()
	if l.allow() {
		t.Fatal("burst must be exhausted")
	}
}

func TestRateLimitResponse(t *testing.T) {
	h := newHandler()
	limited := false
	for i := 0; i < 600; i++ {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if w.Code == http.StatusTooManyRequests {
			limited = true
			if w.Header().Get("Retry-After") == "" {
				t.Fatal("missing retry delay")
			}
			break
		}
	}
	if !limited {
		t.Fatal("unbounded request burst")
	}
}
