package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func main() {
	if runtime.GOOS != "linux" {
		fmt.Fprintln(os.Stderr, "BLOCKED: Linux required")
		os.Exit(3)
	}
	root := flag.String("root", "", "public dataset directory only")
	listen := flag.String("listen", "127.0.0.1:8509", "listen address")
	flag.Parse()
	resolved, e := filepath.EvalSymlinks(*root)
	if e != nil {
		panic(e)
	}
	resolved, e = filepath.Abs(resolved)
	if e != nil {
		panic(e)
	}
	if filepath.Base(resolved) != "public" {
		panic("root must be an explicit public directory")
	}
	files := http.FileServer(http.Dir(resolved))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method", 405)
			return
		}
		path := filepath.Join(resolved, filepath.FromSlash(strings.TrimPrefix(r.URL.Path, "/")))
		target, err := filepath.EvalSymlinks(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if target != resolved && !strings.HasPrefix(target, resolved+string(os.PathSeparator)) {
			http.NotFound(w, r)
			return
		}
		if info, err := os.Stat(target); err != nil || info.IsDir() && target != resolved {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})
	server := http.Server{Addr: *listen, Handler: handler, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, MaxHeaderBytes: 8192}
	fmt.Println("R028 public samples only", *listen)
	if e := server.ListenAndServe(); e != nil {
		panic(e)
	}
}
