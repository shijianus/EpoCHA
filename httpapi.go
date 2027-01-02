package main

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func sendJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		sendJSON(w, 400, map[string]string{"error": "invalid-request"})
		return false
	}
	return true
}
func newAPIHandler(e *engine, base, demoSite, demoSecret string) http.Handler {
	materialLimit := newLimiter()
	challengeDeliveries := make(chan struct{}, 2)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		switch r.URL.Path {
		case "/api/catalog", "/api/material", "/api/challenge", "/api/challenge/activate", "/api/redeem", "/api/hold", "/api/demo/verify", "/siteverify":
		default:
			sendJSON(w, 404, map[string]string{"error": "not-found"})
			return
		}
		if r.URL.Path == "/api/catalog" && r.Method == "GET" {
			archive := catalog()
			levels := []map[string]any{
				{"id": "easy", "name": "轻量环境", "rows": 2, "description": "低价值浏览、可回滚的轻量提交"},
				{"id": "standard", "name": "标准环境", "rows": 3, "description": "注册、评论等常规操作"},
				{"id": "enhanced", "name": "增强环境", "rows": 4, "description": "异常频次后的附加检查，不可独立保护高价值操作"},
			}
			for _, level := range levels {
				level["count"] = len(archive)
			}
			modes := e.textRenderModes(r.Context(), demoSite)
			sendJSON(w, 200, map[string]any{
				"published_types": publishedTypes(), "types": archive, "levels": levels,
				"text_levels":       []string{"classic", "easy", "standard", "enhanced", "hell"},
				"text_alphabet":     textureAlphabet,
				"text_render_modes": modes,
				"text_profiles":     textProfiles(modes),
				"unique_types":      len(archive), "configurations": len(archive) * len(levels),
				"production_ready": false, "demo_site": demoSite, "base": base,
			})
			return
		}
		if r.URL.Path == "/api/material" && r.Method == "GET" {
			if !materialLimit.allow() {
				sendJSON(w, 429, map[string]string{"error": "rate-limited"})
				return
			}
			kind := r.URL.Query().Get("type")
			if isLettersType(kind) {
				sendJSON(w, 400, map[string]string{"error": "invalid-request"})
				return
			}
			g, err := generate(kind, r.URL.Query().Get("level"))
			if err != nil || g.image == "" {
				sendJSON(w, 400, map[string]string{"error": "invalid-request"})
				return
			}
			b, err := base64.StdEncoding.DecodeString(g.image)
			if err != nil {
				sendJSON(w, 500, map[string]string{"error": "unavailable"})
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.WriteHeader(200)
			_, _ = w.Write(b)
			return
		}
		if r.Method != "POST" {
			w.Header().Set("Allow", "POST")
			sendJSON(w, 405, map[string]string{"error": "invalid-request"})
			return
		}
		if r.URL.Path != "/siteverify" && r.Header.Get("Origin") != base {
			sendJSON(w, 403, map[string]string{"error": "request-rejected"})
			return
		}
		switch r.URL.Path {
		case "/api/challenge":
			var req struct {
				Prepare    bool   `json:"prepare,omitempty"`
				RenderMode string `json:"render_mode,omitempty"`
				Site       string `json:"site_key"`
				Origin     string `json:"origin"`
				Level      string `json:"level"`
				Type       string `json:"type"`
				Mode       string `json:"mode"`
				Replace    string `json:"replace_challenge,omitempty"`
			}
			if !decode(w, r, &req) {
				return
			}
			if canonicalQuestionType(req.Type) == textRecognitionType.ID {
				select {
				case challengeDeliveries <- struct{}{}:
					defer func() { <-challengeDeliveries }()
				default:
					w.Header().Set("Retry-After", "1")
					sendJSON(w, 429, map[string]string{"error": "rate-limited"})
					return
				}
			}
			q, err := e.issueVisualReplacing(r.Context(), req.Site, req.Origin, req.Level, req.Type, req.Mode, req.Replace, req.RenderMode, req.Prepare)
			if err != nil {
				sendJSON(w, 400, map[string]string{"error": "request-rejected"})
				return
			}
			if q.RenderMode == "texture" && len(q.TextureBits) > 0 {
				sendTextureBits(w, r, q)
			} else {
				sendJSON(w, 200, q)
			}
		case "/api/challenge/activate":
			var req struct {
				Token  string `json:"challenge"`
				Origin string `json:"origin"`
			}
			if !decode(w, r, &req) {
				return
			}
			q, err := e.activateTexture(r.Context(), req.Token, req.Origin)
			if err != nil {
				sendJSON(w, 400, map[string]string{"error": "request-rejected"})
				return
			}
			sendJSON(w, 200, map[string]any{"challenge": q.Token, "expires": q.Expires})
		case "/api/redeem":
			var req struct {
				Token  string `json:"challenge"`
				Origin string `json:"origin"`
				Proof  string `json:"proof"`
				Answer string `json:"answer"`
			}
			if !decode(w, r, &req) {
				return
			}
			result, err := e.redeem(r.Context(), req.Token, req.Origin, req.Proof, req.Answer)
			if err != nil {
				sendJSON(w, 400, map[string]string{"error": "challenge-rejected"})
				return
			}
			sendJSON(w, 200, result)
		case "/api/hold":
			var req struct {
				Token  string `json:"challenge"`
				Origin string `json:"origin"`
				Down   bool   `json:"down"`
			}
			if !decode(w, r, &req) {
				return
			}
			result, err := e.hold(r.Context(), req.Token, req.Origin, req.Down)
			if err != nil {
				sendJSON(w, 400, map[string]string{"error": "challenge-rejected"})
				return
			}
			sendJSON(w, 200, result)
		case "/siteverify":
			var req struct {
				Secret   string `json:"secret"`
				Response string `json:"response"`
				RemoteIP string `json:"remoteip"`
			}
			if strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
				r.Body = http.MaxBytesReader(w, r.Body, 8192)
				if r.ParseForm() != nil {
					sendJSON(w, 200, verification{Errors: []string{"bad-request"}})
					return
				}
				req.Secret = r.PostForm.Get("secret")
				req.Response = r.PostForm.Get("response")
				req.RemoteIP = r.PostForm.Get("remoteip")
			} else if !decode(w, r, &req) {
				return
			}
			v, err := e.verify(r.Context(), req.Secret, req.Response)
			if err != nil {
				v = verification{Errors: []string{"invalid-input-response"}}
			}
			sendJSON(w, 200, v)
		case "/api/demo/verify":
			var req struct {
				Response string `json:"response"`
			}
			if !decode(w, r, &req) {
				return
			}
			c, err := e.parse(req.Response, "response")
			if err != nil || c.Site != demoSite || c.Origin != base {
				sendJSON(w, 400, verification{Errors: []string{"invalid-input-response"}})
				return
			}
			v, err := e.verify(r.Context(), demoSecret, req.Response)
			if err != nil {
				sendJSON(w, 400, verification{Errors: []string{"timeout-or-duplicate"}})
				return
			}
			sendJSON(w, 200, v)
		default:
			sendJSON(w, 404, map[string]string{"error": "not-found"})
		}
	})
}
