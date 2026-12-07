// Independent, deliberately limited white-box template attack. It reads only
// public PNGs; it never imports the renderer, ground truth, or private masks.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/png"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

type signature struct {
	Bits   [15]uint64
	Height int
	Count  int
}
type prototype struct {
	Char byte
	S    signature
}
type entry struct {
	ID     string `json:"id"`
	Image  string `json:"image"`
	SHA256 string `json:"sha256"`
}
type prediction struct {
	Image  string  `json:"image"`
	Text   string  `json:"text"`
	Error  string  `json:"error,omitempty"`
	Score  float64 `json:"score"`
	WallMS float64 `json:"wall_ms"`
	CPUMS  float64 `json:"cpu_ms"`
}

func pack(mask []bool, w, h int) signature {
	s := signature{}
	left, top, right, bottom := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if mask[y*w+x] {
				left = min(left, x)
				right = max(right, x)
				top = min(top, y)
				bottom = max(bottom, y)
			}
		}
	}
	if right < left {
		return s
	}
	s.Height = bottom - top + 1
	// Nearest sampling of a tight bbox. Height remains an explicit case cue.
	for y := 0; y < 40; y++ {
		for x := 0; x < 24; x++ {
			sx := left + x*(right-left+1)/24
			sy := top + y*(bottom-top+1)/40
			if mask[sy*w+sx] {
				p := y*24 + x
				s.Bits[p/64] |= 1 << uint(p%64)
				s.Count++
			}
		}
	}
	return s
}

func prototypes() ([]prototype, error) {
	all := []prototype{}
	for _, data := range [][]byte{gomonobold.TTF, gobold.TTF, gomedium.TTF} {
		f, e := opentype.Parse(data)
		if e != nil {
			return nil, e
		}
		face, e := opentype.NewFace(f, &opentype.FaceOptions{Size: 49, DPI: 72, Hinting: font.HintingFull})
		if e != nil {
			return nil, e
		}
		for i := range alphabet {
			im := image.NewGray(image.Rect(0, 0, 60, 90))
			draw.Draw(im, im.Bounds(), image.White, image.Point{}, draw.Src)
			d := font.Drawer{Dst: im, Src: image.Black, Face: face, Dot: fixed.P(8, 65)}
			d.DrawString(string(alphabet[i]))
			mask := make([]bool, 60*90)
			for p, v := range im.Pix {
				mask[p] = v < 128
			}
			all = append(all, prototype{alphabet[i], pack(mask, 60, 90)})
		}
		face.Close()
	}
	return all, nil
}

func distance(a, b signature) float64 {
	if a.Count < 15 {
		return 2
	}
	diff, union := 0, 0
	for i := range a.Bits {
		diff += bits.OnesCount64(a.Bits[i] ^ b.Bits[i])
		union += bits.OnesCount64(a.Bits[i] | b.Bits[i])
	}
	return float64(diff)/float64(max(union, 1)) + .018*math.Abs(float64(a.Height-b.Height))
}

func recognize(im image.Image, templates []prototype) (string, float64) {
	if im.Bounds().Dx() != 264 || im.Bounds().Dy() != 96 {
		return "", 2
	}
	gray := make([]uint8, 264*96)
	for y := 0; y < 96; y++ {
		for x := 0; x < 264; x++ {
			gray[y*264+x] = color.GrayModel.Convert(im.At(x, y)).(color.Gray).Y
		}
	}
	best, bestText := math.Inf(1), ""
	// Fixed before holdout: raw thresholds, both polarities and a directional
	// high-pass for hatching. Six uniform reading windows are a public-layout
	// assumption, not ground-truth character localization.
	for method := 0; method < 9; method++ {
		for _, origin := range []int{8, 12, 16} {
			sum := 0.
			var text [6]byte
			for char := 0; char < 6; char++ {
				mask := make([]bool, 40*80)
				for y := 8; y < 88; y++ {
					for xx := 0; xx < 40; xx++ {
						x := origin + 40*char + xx
						if x >= 264 {
							continue
						}
						v := gray[y*264+x]
						on := false
						switch method {
						case 0, 1, 2:
							on = v < uint8(85+method*35)
						case 3, 4:
							on = v > uint8(180+(method-3)*35)
						case 5:
							on = v < 110 && gray[(y+1)*264+max(x-1, 0)] > 150
						case 6:
							on = v < 110 && gray[(y-1)*264+min(x+1, 263)] > 150
						case 7:
							// White-box adaptation fixed on a separate development batch: infer
							// the stripe phase from a public border row, then undo polarity.
							anchor := min(254, max(9, int(math.Round(float64(x)+.64*float64(y-14)))))
							backgroundDark := gray[14*264+anchor] < 110
							on = (v < 110) != backgroundDark
							if y < 15 || y > 80 || x < 10 || x > 253 {
								on = false
							}
						case 8:
							on = v < 155
						}
						mask[(y-8)*40+xx] = on
					}
				}
				if method == 8 {
					mask = closeMask(mask, 40, 80)
				}
				s := pack(mask, 40, 80)
				score := math.Inf(1)
				c := byte('?')
				for _, p := range templates {
					d := distance(s, p.S)
					if d < score {
						score = d
						c = p.Char
					}
				}
				sum += score
				text[char] = c
			}
			if sum < best {
				best = sum
				bestText = string(text[:])
			}
		}
	}
	return bestText, best / 6
}

func closeMask(mask []bool, w, h int) []bool {
	expanded, result := make([]bool, len(mask)), make([]bool, len(mask))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					xx, yy := x+dx, y+dy
					if xx >= 0 && xx < w && yy >= 0 && yy < h && mask[yy*w+xx] {
						expanded[y*w+x] = true
					}
				}
			}
		}
	}
	for y := 2; y < h-2; y++ {
		for x := 2; x < w-2; x++ {
			good := true
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					good = good && expanded[(y+dy)*w+x+dx]
				}
			}
			result[y*w+x] = good
		}
	}
	return result
}

func cpuMS() float64 {
	var r syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &r) != nil {
		return 0
	}
	return float64(r.Utime.Sec+r.Stime.Sec)*1000 + float64(r.Utime.Usec+r.Stime.Usec)/1000
}

func main() {
	if runtime.GOOS != "linux" {
		fmt.Fprintln(os.Stderr, "BLOCKED: Linux required")
		os.Exit(3)
	}
	manifest := flag.String("manifest", "", "public manifest")
	root := flag.String("root", "", "public images root")
	out := flag.String("out", "", "private predictions file")
	flag.Parse()
	if *manifest == "" || *root == "" || *out == "" {
		panic("manifest, root, out required")
	}
	raw, e := os.ReadFile(*manifest)
	if e != nil {
		panic(e)
	}
	var entries []entry
	if e = json.Unmarshal(raw, &entries); e != nil {
		panic(e)
	}
	templates, e := prototypes()
	if e != nil {
		panic(e)
	}
	predictions := []prediction{}
	for _, rec := range entries {
		start, cpu := time.Now(), cpuMS()
		p := prediction{Image: rec.Image}
		path := filepath.Clean(rec.Image)
		if filepath.IsAbs(path) || path == ".." || strings.HasPrefix(path, ".."+string(os.PathSeparator)) {
			panic("image path escapes public root")
		}
		b, e := os.ReadFile(filepath.Join(*root, path))
		if e == nil && fmt.Sprintf("%x", sha256.Sum256(b)) != rec.SHA256 {
			e = fmt.Errorf("image checksum mismatch")
		}
		if e == nil {
			im, _, decodeErr := image.Decode(strings.NewReader(string(b)))
			if decodeErr != nil {
				e = decodeErr
			} else {
				p.Text, p.Score = recognize(im, templates)
			}
		}
		if e != nil {
			p.Error = e.Error()
		}
		p.WallMS = float64(time.Since(start).Microseconds()) / 1000
		p.CPUMS = cpuMS() - cpu
		predictions = append(predictions, p)
	}
	raw, e = json.MarshalIndent(map[string]any{"engine": "fixed-template-v2", "configuration": "3 approved Go fonts; 9 pixel transforms x 3 uniform-grid offsets; includes public stripe inversion and closing, fixed after development batch and before fresh holdout; case-sensitive; no truth or renderer imports", "predictions": predictions}, "", "  ")
	if e != nil {
		panic(e)
	}
	f, e := os.OpenFile(*out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		panic(e)
	}
	if _, e = f.Write(append(raw, '\n')); e != nil {
		panic(e)
	}
	if e = f.Close(); e != nil {
		panic(e)
	}
	fmt.Printf("predictions=%d, no ground truth read\n", len(predictions))
}
