package main

import (
 "bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed web/*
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
		{"/", "web/library.html", "text/html; charset=utf-8"},
		{"/library", "web/library.html", "text/html; charset=utf-8"},
		{"/materials", "web/bank.html", "text/html; charset=utf-8"},
		{"/library.css", "web/library.css", "text/css; charset=utf-8"},
		{"/brand", "web/brand.html", "text/html; charset=utf-8"},
		{"/brand.css", "web/brand.css", "text/css; charset=utf-8"},
		{"/epocha-icon.svg", "web/epocha-icon.svg", "image/svg+xml"},
		{"/epocha-logo.svg", "web/epocha-logo.svg", "image/svg+xml"},
		{"/epocanvas-mark.svg", "web/epocha-icon.svg", "image/svg+xml"},
		{"/epocanvas-mark-light.svg", "web/epocha-icon.svg", "image/svg+xml"},
		{"/epocanvas-mark-mono.svg", "web/epocha-icon.svg", "image/svg+xml"},
		{"/epocanvas-signature.svg", "web/epocha-logo.svg", "image/svg+xml"},
		{"/epocanvas-signature-light.svg", "web/epocha-logo.svg", "image/svg+xml"},
		{"/epocanvas-signature-mono.svg", "web/epocha-logo.svg", "image/svg+xml"},
		{"/library-stamp.svg", "web/library-stamp.svg", "image/svg+xml"},
		{"/challenge-shell.css", "web/challenge-shell.css", "text/css; charset=utf-8"},
		{"/epocanvas-print.svg", "web/epocanvas-print.svg", "image/svg+xml"},
		{"/epocanvas-sail.svg", "web/epocanvas-sail.svg", "image/svg+xml"},
		{"/play", "web/play.html", "text/html; charset=utf-8"},
		{"/frame", "web/frame.html", "text/html; charset=utf-8"},
		{"/widget.js", "web/widget.js", "text/javascript; charset=utf-8"},
		{"/embed.css", "web/embed.css", "text/css; charset=utf-8"},
		{"/frame.js", "web/frame.js", "text/javascript; charset=utf-8"},
		{"/site.js", "web/site.js", "text/javascript; charset=utf-8"},
		{"/site.css", "web/site.css", "text/css; charset=utf-8"},
		{"/frame.css", "web/frame.css", "text/css; charset=utf-8"},
		{"/app.css", "web/app.css", "text/css; charset=utf-8"},
		{"/app.js", "web/app.js", "text/javascript; charset=utf-8"},
		{"/icon.svg", "web/epocha-icon.svg", "image/svg+xml"},
		{"/play/hold", "web/hold.html", "text/html; charset=utf-8"},
		{"/play/letters", "web/letters.html", "text/html; charset=utf-8"},
		{"/play/letters-veil", "web/letters-veil.html", "text/html; charset=utf-8"},
		{"/play/text-recognition", "web/text-recognition.html", "text/html; charset=utf-8"},
		{"/text-recognition-frame", "web/letters-frame.html", "text/html; charset=utf-8"},
		{"/letters-frame", "web/letters-frame.html", "text/html; charset=utf-8"},
		{"/letters-veil-frame", "web/letters-frame.html", "text/html; charset=utf-8"},
		{"/cold-scan.js", "web/cold-scan.js", "text/javascript; charset=utf-8"},
		{"/slide-reveal.js", "web/slide-reveal.js", "text/javascript; charset=utf-8"},
		{"/texture-playback.js", "web/texture-playback.js", "text/javascript; charset=utf-8"},
		{"/flashlight.js", "web/flashlight.js", "text/javascript; charset=utf-8"},
		{"/flashlight.css", "web/flashlight.css", "text/css; charset=utf-8"},
		{"/letters-frame.js", "web/letters-frame.js", "text/javascript; charset=utf-8"},
		{"/letters.css", "web/letters.css", "text/css; charset=utf-8"},
		{"/question-proof.js", "web/question-proof.js", "text/javascript; charset=utf-8"},
		{"/hold-frame", "web/hold-frame.html", "text/html; charset=utf-8"},
		{"/hold.js", "web/hold.js", "text/javascript; charset=utf-8"},
		{"/hold-frame.js", "web/hold-frame.js", "text/javascript; charset=utf-8"},
		{"/hold-page.js", "web/hold-page.js", "text/javascript; charset=utf-8"},
		{"/hold.css", "web/hold.css", "text/css; charset=utf-8"},
		{"/hold-host.css", "web/hold-host.css", "text/css; charset=utf-8"},
		{"/hold-page.css", "web/hold-page.css", "text/css; charset=utf-8"},
		{"/epocanvas-logo.svg", "web/epocha-logo.svg", "image/svg+xml"},
		{"/epocanvas-scan.svg", "web/epocha-icon.svg", "image/svg+xml"},
	} {
		b, err := assets.ReadFile(spec.file)
		if err != nil {
			panic(err)
		}
		routes[spec.path] = resource{b, spec.mime}
	}
	routes["/healthz"] = resource{[]byte("foundation-preview\n"), "text/plain; charset=utf-8"}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ancestors := "frame-ancestors 'none'"
		if r.URL.Path == "/frame" || r.URL.Path == "/hold-frame" || r.URL.Path == "/letters-frame" || r.URL.Path == "/letters-veil-frame" || r.URL.Path == "/text-recognition-frame" {
			ancestors = "frame-ancestors https: http://localhost:* http://127.0.0.1:*"
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'; "+ancestors)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Epocha-Preview", "api-bank-20261129")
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
		path := r.URL.Path
		alias := path == "/play/letters" || path == "/play/letters-veil"
		if path == "/play" && isLettersType(r.URL.Query().Get("type")) {
			kind := r.URL.Query().Get("type")
			if kind == textRecognitionType.ID {
				path = "/play/text-recognition"
			} else {
				path = "/play/" + kind
				alias = true
			}
		}
		if alias {
			destination := "/play/text-recognition"
			if path == "/play/letters" {
				destination += "?level=classic"
			}
			http.Redirect(w, r, destination, http.StatusPermanentRedirect)
			return
		}
		if path == "/play" && r.URL.Query().Get("type") == "hold" {
			path = "/play/hold"
		}
		v, ok := routes[path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if (path == "/text-recognition-frame" || path == "/letters-frame" || path == "/letters-veil-frame") &&
            (r.URL.Query().Get("render_mode") == "texture" || (r.URL.Query().Get("render_mode") == "" && r.URL.Query().Get("level") == "hell")) {
            v.data = bytes.ReplaceAll(v.data, []byte("从左到右输入六位字符，区分大小写。"), []byte("从左到右输入六位大写字母或数字（不区分大小写）。"))
            v.data = bytes.ReplaceAll(v.data, []byte(">动画速度<"), []byte(">暂停动态（隐藏）<"))
        }
		w.Header().Set("Content-Type", v.mime)
		w.Header().Set("Content-Length", strconv.Itoa(len(v.data)))
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write(v.data)
		}
	})
}

const defaultPreviewOrigin = "https://8500-agrddwzirdph7xgmckzvdett74.instabox.tech"

func main() {
	listen := flag.String("listen", "0.0.0.0:8500", "preview HTTP listener")
	researchDir := flag.String("research-dir", "", "optional public research assets directory; never a private dataset root")
	configPath := flag.String("config", "", "private JSON configuration file")
	initOnly := flag.Bool("init", false, "create a private initial demo configuration and exit")
	dbPath := flag.String("db", "", "SQLite path")
	base := flag.String("base", defaultPreviewOrigin, "public origin for initial demo configuration")
	provision := flag.String("provision-site", "", "create a new site offline")
	siteOrigin := flag.String("site-origin", "", "exact origin for the new site")
	secretOut := flag.String("secret-out", "", "new private credential handoff file")
	flag.Parse()
	if *configPath == "" {
		log.Fatal("private configuration is required")
	}
	if *initOnly {
		if err := initConfig(*configPath, *base); err != nil {
			log.Fatal("configuration creation failed")
		}
		log.Print("private configuration created; values are not printed")
		return
	}
	cfg, err := readConfig(*configPath)
	if err != nil {
		log.Fatal("invalid private configuration")
	}
	key, err := base64.RawURLEncoding.DecodeString(cfg.Master)
	if err != nil || len(key) != 32 {
		log.Fatal("invalid key material")
	}
	if *dbPath == "" {
		log.Fatal("database path required")
	}
	lock, err := lockDirectory(filepath.Dir(*dbPath))
	if err != nil {
		log.Fatal(err)
	}
	defer lock.Close()
	e, err := openEngine(*dbPath, key)
	if err != nil {
		log.Fatal("database unavailable")
	}
	defer e.db.Close()
	if err = e.configureVisualModes(cfg.ExperimentalVisualModes); err != nil {
		log.Fatal("invalid visual mode configuration")
	}
	if *provision != "" {
		if err := provisionSite(e, &cfg, *configPath, *provision, *siteOrigin, *secretOut, false); err != nil {
			log.Fatal("site creation failed; any credential handoff file has been retained")
		}
		log.Print("site created; credentials are in the requested private handoff file")
		return
	}
	if err = e.syncSites(cfg.Sites); err != nil {
		log.Fatal("invalid site configuration")
	}
	var demoFound bool
	for _, site := range cfg.Sites {
		if site.ID == cfg.DemoSite {
			demoFound = true
		}
	}
	if !demoFound {
		log.Fatal("demo site is not configured")
	}
	static := newHandler()
	research := researchHandler(*researchDir)
	demoSecret := base64.RawURLEncoding.EncodeToString(e.digest("demo-client", cfg.DemoSite))
	api := newAPIHandler(e, cfg.Base, cfg.DemoSite, demoSecret)
	limit := newLimiter()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/research" || strings.HasPrefix(r.URL.Path, "/research/") {
			if !limit.allow() {
				w.WriteHeader(429)
				return
			}
			research.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/siteverify" {
			if !limit.allow() {
				w.Header().Set("Retry-After", "1")
				sendJSON(w, 429, map[string]string{"error": "rate-limited"})
				return
			}
			timeout := 5 * time.Second
			if r.URL.Path == "/api/challenge" {
				timeout = 9 * time.Second
				if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(100 * time.Second)); err != nil {
					sendJSON(w, 503, map[string]string{"error": "unavailable"})
					return
				}
			}
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()
			api.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		static.ServeHTTP(w, r)
	})
	s := &http.Server{Addr: *listen, Handler: handler, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				raw, _ := json.Marshal(e.renderSnapshot())
				log.Printf("render_metrics=%s", raw)
			}
		}
	}()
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

type siteConfig struct {
	VisualModes []string `json:"visual_modes,omitempty"`
	ID          string   `json:"site_key"`
	Digest      string   `json:"secret_digest"`
	Origins     []string `json:"origins"`
	Accessible  bool     `json:"accessible"`
	Types       []string `json:"types,omitempty"`
	Levels      []string `json:"levels,omitempty"`
}
type configuration struct {
	ExperimentalVisualModes []string     `json:"experimental_visual_modes,omitempty"`
	Master                  string       `json:"master"`
	Base                    string       `json:"base"`
	DemoSite                string       `json:"demo_site"`
	Sites                   []siteConfig `json:"sites"`
}

func initConfig(path, base string) error {
	if !validOrigin(base) {
		return errRejected
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	e := &engine{master: key}
	demo := "epocha-public-trial"
	secret := base64.RawURLEncoding.EncodeToString(e.digest("demo-client", demo))
	cfg := configuration{Master: base64.RawURLEncoding.EncodeToString(key), Base: base, DemoSite: demo, Sites: []siteConfig{{ID: demo, Digest: base64.RawURLEncoding.EncodeToString(e.digest("secret", secret)), Origins: []string{base}}}}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err = f.Write(b); err != nil {
		return err
	}
	return f.Sync()
}
func readConfig(path string) (configuration, error) {
	var cfg configuration
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 65536 {
		return cfg, errRejected
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if json.Unmarshal(b, &cfg) != nil || !validOrigin(cfg.Base) || len(cfg.Sites) < 1 || len(cfg.Sites) > 32 {
		return cfg, errRejected
	}
	return cfg, nil
}
