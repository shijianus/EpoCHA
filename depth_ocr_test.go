//go:build linux && depthocr

package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Run explicitly on the Linux test host with -tags depthocr -run '^TestR038OfflineOCR$'.
// The existing six-character scorer cannot grade four-character, case-folded text.
func TestR038OfflineOCR(t *testing.T) {
	const pairs = 100
	const ocr = "epocha-r033-ocr:rdmkumlh"
	type sample struct {
		pair   int
		answer string
	}
	root := t.TempDir()
	truth := map[string]sample{}
	for _, group := range []string{"views", "clear"} {
		if err := os.Mkdir(filepath.Join(root, group), 0700); err != nil {
			t.Fatal(err)
		}
	}
	save := func(group string, data []byte, pair int, answer string) {
		t.Helper()
		name := randomID() + ".png"
		if _, exists := truth[name]; exists {
			t.Fatal("sample ID collision")
		}
		truth[name] = sample{pair, answer}
		if err := os.WriteFile(filepath.Join(root, group, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for i := range pairs {
		g, err := generateVisualQuestionContext(t.Context(), "depth-letters", "standard", "")
		if err != nil || len(g.frames) != 17 {
			t.Fatal("missing views")
		}
		for _, encoded := range g.frames {
			b, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatal(err)
			}
			save("views", b, i, g.answer)
		}
		mask, err := depthMask(g.answer)
		if err != nil {
			t.Fatal(err)
		}
		clear := image.NewGray(mask.Bounds())
		for j, alpha := range mask.Pix {
			clear.Pix[j] = 255 - alpha
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, clear); err != nil {
			t.Fatal(err)
		}
		save("clear", buf.Bytes(), i, g.answer)
	}
	read := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimRight(string(b), "\r\n")
	}
	// Even the clear controls are kept out of the container processing the views.
	for _, group := range []string{"clear", "views"} {
		src, out := filepath.Join(root, group), t.TempDir()
		if err := os.MkdirAll(out, 0700); err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), "docker", "--host=unix:///var/run/docker.sock", "run", "--rm", "--pull=never", "--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges",
			"--cpus=1", "--memory=512m", "--pids-limit=64", "--tmpfs=/tmp:rw,noexec,nosuid,size=32m", "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
			"--mount", "type=bind,src="+src+",dst=/samples,readonly", "--mount", "type=bind,src="+out+",dst=/output", ocr)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("offline OCR: %v: %s", err, b)
		}
		engine := read(filepath.Join(out, "tool-fingerprint.txt"))
		if !strings.Contains(engine, "tesseract 5.3.4") || !strings.Contains(engine, "eng.traineddata") {
			t.Fatal("unexpected OCR engine")
		}
		t.Log(engine)
		calls := strings.Split(read(filepath.Join(out, "calls.tsv")), "\n")
		perPair := 1
		if group == "views" {
			perPair = 17
		}
		if len(calls) != 2*pairs*perPair {
			t.Fatal("incomplete OCR calls")
		}
		for _, psm := range []string{"7", "13"} {
			seen := map[string]bool{}
			matched := map[int]bool{}
			counts := make([]int, pairs)
			var elapsed []int64
			var hits, malformed, failed int
			for _, row := range calls {
				f := strings.Split(row, "\t")
				if len(f) != 4 {
					t.Fatal("malformed OCR call")
				}
				if f[1] != psm {
					continue
				}
				s, ok := truth[f[0]]
				ns, err := strconv.ParseInt(f[3], 10, 64)
				if !ok || seen[f[0]] || err != nil || ns <= 0 {
					t.Fatal("unknown, repeated or untimed call")
				}
				if _, err := os.Stat(filepath.Join(src, f[0])); err != nil {
					t.Fatal("sample outside group")
				}
				seen[f[0]] = true
				counts[s.pair]++
				elapsed = append(elapsed, ns)
				answer, valid := normalizeDepthAnswer(read(filepath.Join(out, f[0]+".psm"+psm+".txt")))
				switch {
				case f[2] != "0":
					failed++
				case !valid:
					malformed++
				case answer == s.answer:
					hits++
					matched[s.pair] = true
				}
			}
			if slices.Min(counts) != perPair || slices.Max(counts) != perPair {
				t.Fatal("incomplete per-question coverage")
			}
			slices.Sort(elapsed)
			t.Logf("%s PSM%s: matched=%d/%d questions, %d/%d images, malformed=%d failures=%d wall_p95_ms=%.2f", group, psm, len(matched), pairs, hits, len(seen), malformed, failed, float64(elapsed[(95*len(elapsed)-1)/100])/1e6)
			if failed > 0 || (group == "views" && hits != 0) || (group == "clear" && hits < 40) {
				t.Errorf("%s PSM%s: recognition gate failed", group, psm)
			}
		}
	}
}
