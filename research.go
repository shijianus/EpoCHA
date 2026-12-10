package main

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var researchPNG = regexp.MustCompile(`^(samples|blind-images)/[a-f0-9-]+\.png$|^sheets/[a-z0-9-]+\.png$`)

func researchHandler(root string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Method != "GET" && r.Method != "HEAD" {
			w.WriteHeader(405)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/research/")
		if name == "r032" {
			http.Redirect(w, r, "/research/r032/", http.StatusTemporaryRedirect)
			return
		}
		namespace := ""
		if strings.HasPrefix(name, "r032/") {
			namespace = "r032/"
			name = strings.TrimPrefix(name, namespace)
		}
		if r.URL.Path == "/research" || name == "" {
			name = "index.html"
		}
		if name == "blind" {
			name = "blind.html"
		}
		allowed := map[string]string{"index.html": "text/html; charset=utf-8", "blind.html": "text/html; charset=utf-8", "research.js": "text/javascript; charset=utf-8", "blind.js": "text/javascript; charset=utf-8", "style.css": "text/css; charset=utf-8", "manifest.json": "application/json", "blind-manifest.json": "application/json", "machine-summary.json": "application/json", "ocr-summary.json": "application/json", "generation.json": "application/json"}
		mime := allowed[name]
		if namespace != "" && (name == "evaluation-plan.json" || name == "frame-manifest.json") {
			mime = "application/json"
		}
		if researchPNG.MatchString(name) {
			mime = "image/png"
		}
		if root == "" || mime == "" || !filepath.IsLocal(name) {
			http.NotFound(w, r)
			return
		}
		file := filepath.Join(root, filepath.FromSlash(namespace))
		for _, part := range strings.Split(name, "/") {
			file = filepath.Join(file, part)
			st, err := os.Lstat(file)
			if err != nil || st.Mode()&os.ModeSymlink != 0 {
				http.NotFound(w, r)
				return
			}
		}
		st, err := os.Stat(file)
		if err != nil || !st.Mode().IsRegular() || st.Size() > 8<<20 {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", mime)
		http.ServeFile(w, r, file)
	})
}
