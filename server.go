package main

import (
	"context"
	"embed"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

//go:embed web/index.html web/app.css web/app.js web/icon.svg
var assets embed.FS

type limiter struct {
	mu     sync.Mutex
	tokens float64
	last   time.Time
}

func newLimiter() *limiter { return &limiter{tokens: 240, last: time.Now()} }
func (l *limiter) allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.tokens = min(240, l.tokens+now.Sub(l.last).Seconds()*60)
	l.last = now
	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}

func newHandler() http.Handler {
	l := newLimiter()
	type resource struct {
		data []byte
		mime string
	}
	routes := make(map[string]resource, 4)
	for _, spec := range []struct{ path, file, mime string }{
		{"/", "web/index.html", "text/html; charset=utf-8"},
		{"/app.css", "web/app.css", "text/css; charset=utf-8"},
		{"/app.js", "web/app.js", "text/javascript; charset=utf-8"},
		{"/icon.svg", "web/icon.svg", "image/svg+xml"},
	} {
		b, err := assets.ReadFile(spec.file)
		if err != nil {
			panic(err)
		}
		routes[spec.path] = resource{b, spec.mime}
	}
	routes["/healthz"] = resource{[]byte("foundation-preview\n"), "text/plain; charset=utf-8"}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Epocha-Preview", "foundation-20261129")
		if !l.allow() {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		v, ok := routes[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", v.mime)
		w.Header().Set("Content-Length", strconv.Itoa(len(v.data)))
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write(v.data)
		}
	})
}

func main() {
	listen := flag.String("listen", "0.0.0.0:8500", "preview HTTP listener")
	flag.Parse()
	s := &http.Server{Addr: *listen, Handler: newHandler(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.Shutdown(shutdown)
	}()
	log.Printf("EpoCHA foundation preview listening on %s", *listen)
	if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
