package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"math/big"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

type catalogItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Variation   string `json:"variation"`
	Interaction string `json:"interaction"`
	Assurance   string `json:"assurance"`
	Status      string `json:"status"`
}

func catalog() []catalogItem {
	return []catalogItem{
		{"entry", "简单确认", "一次点击，适合先熟悉验证流程。", "每次独立挑战、工作量随机数与一次性凭证", "button", "interaction-and-work", "工程基线 · 非真人证明"},
		{"hold", "变速长按", "按住前进，松手回退，满格后可放开。", "每次独立速度曲线，三个等级有不同持续时间", "hold", "interaction-and-work", "工程基线 · 非真人证明"},
		{"count", "图形计数", "数一数卡片中的形状。", "布局、形状、数量及答案位置随机", "choices", "experimental-visual", "效果待实测"},
		{"odd", "找出不同", "选择与其余图形不同的一项。", "形状、尺寸、排列、异常位置随机", "choices", "experimental-visual", "效果待实测"},
		{"match", "相同图形", "找到与上方参照一致的图形。", "组合形状、朝向、参照和选项位置随机", "choices", "experimental-visual", "效果待实测"},
		{"rotate", "转动方向", "选出参照顺时针转动后的样子。", "角度、标记位置、形状与选项随机", "choices", "experimental-visual", "效果待实测"},
		{"mirror", "镜中图形", "找到参照在镜中的样子。", "不对称图案、镜像方向和选项随机", "choices", "experimental-visual", "效果待实测"},
		{"sequence", "规律续项", "沿着简单规律选择下一项。", "图案起点、递增步长与选项随机", "choices", "experimental-visual", "效果待实测"},
		{"larger", "大小比较", "选择最大的形状。", "尺寸梯度、形状、位置随机", "choices", "experimental-visual", "效果待实测"},
		{"overlap", "共同区域", "选出与参照两图重叠部分相同的轮廓。", "两个形状的偏移、交集轮廓与选项随机", "choices", "experimental-visual", "效果待实测"},
		{"orientation", "指向一致", "选择与文字方向相同的箭头。", "八个方向及六个不同选项随机", "choices", "experimental-visual", "效果待实测"},
		{"missing", "补全缺角", "选择正好填进缺口的小块。", "四个不同边形的缺口与候选随机", "choices", "experimental-visual", "效果待实测"},
	}
}

type generated struct {
	textureBits                      []byte
	textureImages                    []string
	textureFrames                    int
	renderReport                     renderReport
	instruction, image, mime, answer string
	rows                             int
	text                             [][]string
	hints                            []string
}

var lettersType = catalogItem{"letters", "流动字母", "辨认纹理中起伏的六个字母。", "完整 A–Z 字母表，逐字变形与前后景纹理", "letters", "experimental-visual", "效果待实测"}
var veilLettersType = catalogItem{"letters-veil", "雾纹字母", "辨认流动纹理中的六位字符，区分字母大小写。", "五档视觉题面，混合字母与数字", "letters", "experimental-visual", "实验题型"}
var textRecognitionType = catalogItem{"text-recognition", "二维扰字", textureInstruction, "二维字形形变、笔画分割干扰；六位大写字母或数字，五档难度", "text", "experimental-visual", "实验题型"}

var challengeWork = map[string]int{"classic": 10, "easy": 10, "standard": 12, "enhanced": 14, "hell": 14}

func fogOnlyLevel(level string) bool {
	return level == "classic" || level == "hell"
}

func isLettersType(kind string) bool {
	return kind == lettersType.ID || kind == veilLettersType.ID || kind == textRecognitionType.ID
}

func canonicalQuestionType(kind string) string {
	if isLettersType(kind) {
		return textRecognitionType.ID
	}
	return kind
}

// The materials archive has a frozen client and inventory. The public
// library lists only questions with a playable, server-verified interaction.
func publishedTypes() []catalogItem {
	archive := catalog()
	return []catalogItem{archive[0], archive[1], textRecognitionType}
}

func pick(n int) int {
	x, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic("random source unavailable")
	}
	return int(x.Int64())
}
func shuffled(n int) []int {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := pick(i + 1)
		p[i], p[j] = p[j], p[i]
	}
	return p
}

var ink = color.RGBA{48, 71, 107, 255}
var accent = color.RGBA{58, 112, 201, 255}
var paper = color.RGBA{247, 249, 253, 255}

func rect(im *image.RGBA, x, y, w, h int, c color.Color) {
	draw.Draw(im, image.Rect(x, y, x+w, y+h), &image.Uniform{c}, image.Point{}, draw.Src)
}
func disc(im *image.RGBA, x, y, r int, c color.Color) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				im.Set(x+dx, y+dy, c)
			}
		}
	}
}
func line(im *image.RGBA, x1, y1, x2, y2, w int, c color.Color) {
	n := int(math.Hypot(float64(x2-x1), float64(y2-y1)))
	if n < 1 {
		n = 1
	}
	for i := 0; i <= n; i++ {
		disc(im, x1+(x2-x1)*i/n, y1+(y2-y1)*i/n, w, c)
	}
}
func polygon(im *image.RGBA, points []image.Point, c color.Color) {
	minX, minY, maxX, maxY := 10000, 10000, -10000, -10000
	for _, p := range points {
		minX = min(minX, p.X)
		minY = min(minY, p.Y)
		maxX = max(maxX, p.X)
		maxY = max(maxY, p.Y)
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			inside := false
			for i, j := 0, len(points)-1; i < len(points); j, i = i, i+1 {
				a, b := points[i], points[j]
				if (a.Y > y) != (b.Y > y) && float64(x) < float64(b.X-a.X)*float64(y-a.Y)/float64(b.Y-a.Y)+float64(a.X) {
					inside = !inside
				}
			}
			if inside {
				im.Set(x, y, c)
			}
		}
	}
}
func shape(im *image.RGBA, x, y, r, kind int, c color.Color) {
	switch kind % 4 {
	case 0:
		disc(im, x, y, r, c)
	case 1:
		rect(im, x-r, y-r, r*2, r*2, c)
	case 2:
		polygon(im, []image.Point{{x, y - r}, {x + r, y + r}, {x - r, y + r}}, c)
	case 3:
		polygon(im, []image.Point{{x, y - r}, {x + r, y}, {x, y + r}, {x - r, y}}, c)
	}
}
func textAt(im *image.RGBA, x, y int, s string, c color.Color) {
	d := font.Drawer{Dst: im, Src: &image.Uniform{c}, Face: basicfont.Face7x13, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

func largeText(im *image.RGBA, x, y int, s string, c color.Color) {
	small := image.NewRGBA(image.Rect(0, 0, len(s)*7+1, 16))
	textAt(small, 0, 13, s, c)
	for sy := 0; sy < 16; sy++ {
		for sx := 0; sx < small.Bounds().Dx(); sx++ {
			v := small.RGBAAt(sx, sy)
			if v.A > 0 {
				rect(im, x+sx*2, y+sy*2, 2, 2, v)
			}
		}
	}
}
func arrow(im *image.RGBA, x, y, dir int) {
	a := float64(dir) * math.Pi / 4
	dx, dy := math.Cos(a), math.Sin(a)
	px, py := -dy, dx
	pts := []image.Point{}
	for _, p := range [][2]float64{{-20, -7}, {3, -7}, {3, -16}, {24, 0}, {3, 16}, {3, 7}, {-20, 7}} {
		pts = append(pts, image.Pt(x+int(p[0]*dx+p[1]*px), y+int(p[0]*dy+p[1]*py)))
	}
	polygon(im, pts, ink)
}
func marker(im *image.RGBA, x, y, dir int, mirror bool) {
	disc(im, x, y, 26, accent)
	disc(im, x, y, 21, paper)
	a := float64(dir) * math.Pi / 4
	off := 1.0
	if mirror {
		off = -1
	}
	points := [][2]float64{{-12, -6}, {14, -6}, {14, 8}, {5, 8}, {5, 1}, {-12, 1}}
	p := []image.Point{}
	for _, v := range points {
		vx, vy := v[0], v[1]*off
		p = append(p, image.Pt(x+int(vx*math.Cos(a)-vy*math.Sin(a)), y+int(vx*math.Sin(a)+vy*math.Cos(a))))
	}
	polygon(im, p, ink)
}
func mask(im *image.RGBA, x, y, kind int, c color.Color) {
	rect(im, x-23, y-23, 46, 46, c)
	switch kind {
	case 0:
		disc(im, x+23, y, 12, paper)
	case 1:
		rect(im, x+11, y-12, 16, 24, paper)
	case 2:
		polygon(im, []image.Point{{x + 25, y - 15}, {x + 8, y}, {x + 25, y + 15}}, paper)
	case 3:
		disc(im, x, y+23, 12, paper)
	case 4:
		rect(im, x-12, y+11, 24, 16, paper)
	case 5:
		polygon(im, []image.Point{{x - 15, y + 25}, {x, y + 8}, {x + 15, y + 25}}, paper)
	}
}
func plug(im *image.RGBA, x, y, kind int) {
	switch kind {
	case 0:
		for yy := -12; yy <= 12; yy++ {
			for xx := -12; xx <= 0; xx++ {
				if xx*xx+yy*yy <= 144 {
					im.Set(x+xx+6, y+yy, ink)
				}
			}
		}
	case 1:
		rect(im, x-6, y-12, 12, 24, ink)
	case 2:
		polygon(im, []image.Point{{x + 8, y - 15}, {x - 9, y}, {x + 8, y + 15}}, ink)
	case 3:
		for yy := -12; yy <= 0; yy++ {
			for xx := -12; xx <= 12; xx++ {
				if xx*xx+yy*yy <= 144 {
					im.Set(x+xx, y+yy+6, ink)
				}
			}
		}
	case 4:
		rect(im, x-12, y-6, 24, 12, ink)
	case 5:
		polygon(im, []image.Point{{x - 15, y + 8}, {x, y - 9}, {x + 15, y + 8}}, ink)
	}
}
func overlap(im *image.RGBA, x, y, dx, dy int, reference bool) {
	for py := -32; py <= 32; py++ {
		for px := -32; px <= 32; px++ {
			a := px*px+py*py < 27*27
			b := (px-dx)*(px-dx)+(py-dy)*(py-dy) < 27*27
			if a && b {
				im.Set(x+px, y+py, ink)
			} else if reference && (a || b) {
				im.Set(x+px, y+py, color.RGBA{182, 204, 235, 255})
			}
		}
	}
}

func generate(kind, level string) (generated, error) {
	if kind == textRecognitionType.ID {
		return generateTextRecognition(level)
	}
	if kind == veilLettersType.ID && fogOnlyLevel(level) {
		return generateVeiledLetters(level)
	}
	g := generated{rows: map[string]int{"easy": 2, "standard": 3, "enhanced": 4}[level]}
	if g.rows == 0 {
		return g, errRejected
	}
	if kind == lettersType.ID {
		return generateLetters(level)
	}
	if kind == veilLettersType.ID {
		return generateVeiledLetters(level)
	}
	if kind == "entry" {
		g.instruction = "点击确认，开始验证"
		g.answer = "continue"
		g.rows = 0
		return g, nil
	}
	if kind == "hold" {
		g.instruction = "按住按钮，直到进度走完"
		g.answer = "continue"
		g.rows = 0
		return g, nil
	}
	valid := false
	for _, item := range catalog() {
		if item.ID == kind {
			valid = true
		}
	}
	if !valid {
		return g, errors.New("unsupported type")
	}
	const width = 480
	const rowHeight = 190
	im := image.NewRGBA(image.Rect(0, 0, width, g.rows*rowHeight))
	draw.Draw(im, im.Bounds(), &image.Uniform{paper}, image.Point{}, draw.Src)
	parts := []string{}
	for row := 0; row < g.rows; row++ {
		y := row * rowHeight
		target := pick(6)
		parts = append(parts, strconv.Itoa(target))
		permutation := shuffled(6)
		baseShape := pick(4)
		dir := pick(8)
		value := pick(6) + 2
		textAt(im, 15, y+20, fmt.Sprintf("%02d", row+1), color.RGBA{108, 121, 142, 255})
		for i := 0; i < 6; i++ {
			x := i * 80
			rect(im, x+4, y+97, 72, 80, color.White)
			textAt(im, x+35, y+170, string(rune('A'+i)), color.RGBA{115, 126, 141, 255})
		}
		switch kind {
		case "count":
			g.instruction = "每行数一数上方图形，选择对应的数量"
			for j := 0; j < value; j++ {
				shape(im, 100+j%4*65+pick(9), y+40+j/4*30, 12, baseShape, ink)
			}
			for i := 0; i < 6; i++ {
				n := value + 1 + i
				if i == target {
					n = value
				}
				s := strconv.Itoa(n)
				largeText(im, i*80+40-len(s)*7, y+116, s, ink)
			}
		case "odd":
			g.instruction = "每行选择与其余五个不同的图形"
			for i := 0; i < 6; i++ {
				k := baseShape
				if i == target {
					k = (baseShape + 1 + pick(3)) % 4
				}
				shape(im, i*80+40, y+132, 20, k, ink)
			}
			textAt(im, 175, y+61, "5 SAME / 1 DIFFERENT", ink)
		case "match":
			g.instruction = "每行找到与上方完全相同的图形"
			marker(im, 240, y+48, dir, false)
			for i := 0; i < 6; i++ {
				d := (dir + i + 1) % 8
				if i == target {
					d = dir
				}
				marker(im, i*80+40, y+132, d, false)
			}
		case "rotate":
			g.instruction = "每行把上方图形顺时针转 90°，选择结果"
			marker(im, 222, y+48, dir, false)
			textAt(im, 270, y+53, "+90", ink)
			for i := 0; i < 6; i++ {
				d := (dir + 3 + i) % 8
				if d == (dir+2)%8 {
					d = (dir + 1) % 8
				}
				if i == target {
					d = (dir + 2) % 8
				}
				marker(im, i*80+40, y+132, d, false)
			}
		case "mirror":
			g.instruction = "每行选择上方图形左右翻转后的样子"
			marker(im, 220, y+48, dir, false)
			line(im, 280, y+18, 280, y+78, 1, accent)
			for i := 0; i < 6; i++ {
				d := (4 - dir + 8 + i + 1) % 8
				m := false
				if i == target {
					d = (4 - dir + 8) % 8
					m = true
				}
				marker(im, i*80+40, y+132, d, m)
			}
		case "sequence":
			g.instruction = "每行沿箭头转动的规律，选择下一项"
			step := 1 + pick(2)
			for j := 0; j < 3; j++ {
				arrow(im, 130+j*75, y+48, (dir+j*step)%8)
			}
			textAt(im, 350, y+53, "?", ink)
			want := (dir + 3*step) % 8
			for i := 0; i < 6; i++ {
				d := (want + i + 1) % 8
				if i == target {
					d = want
				}
				arrow(im, i*80+40, y+132, d)
			}
		case "larger":
			g.instruction = "每行选择尺寸最大的图形"
			for i := 0; i < 6; i++ {
				size := 11 + permutation[i]
				if i == target {
					size = 26
				}
				shape(im, i*80+40, y+132, size, baseShape, ink)
			}
			shape(im, 240, y+48, 19, baseShape, accent)
		case "overlap":
			g.instruction = "每行选择与上方深色重叠区域相同的轮廓"
			offsets := [][2]int{{8, 0}, {20, 0}, {34, 0}, {0, 8}, {0, 20}, {0, 34}}
			k := pick(6)
			overlap(im, 240-offsets[k][0]/2, y+48-offsets[k][1]/2, offsets[k][0], offsets[k][1], true)
			permutation = shuffled(6)
			for i, v := range permutation {
				if v == k {
					permutation[i], permutation[target] = permutation[target], permutation[i]
					break
				}
			}
			for i, v := range permutation {
				overlap(im, i*80+40-offsets[v][0]/2, y+132-offsets[v][1]/2, offsets[v][0], offsets[v][1], false)
			}
		case "orientation":
			g.instruction = "每行选择与文字方向一致的箭头"
			names := []string{"向右", "向右下", "向下", "向左下", "向左", "向左上", "向上", "向右上"}
			g.hints = append(g.hints, names[dir])
			textAt(im, 210, y+53, "DIRECTION", ink)
			for i := 0; i < 6; i++ {
				d := (dir + i + 1) % 8
				if i == target {
					d = dir
				}
				arrow(im, i*80+40, y+132, d)
			}
		case "missing":
			g.instruction = "每行选择能填进上方缺口的小块（不旋转）"
			k := pick(6)
			mask(im, 240, y+48, k, accent)
			permutation = shuffled(6)
			for i, v := range permutation {
				if v == k {
					permutation[i], permutation[target] = permutation[target], permutation[i]
					break
				}
			}
			for i, v := range permutation {
				plug(im, i*80+40, y+132, v)
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		return g, err
	}
	if b.Len() > 65536 {
		return g, errors.New("asset budget exceeded")
	}
	g.image = base64.StdEncoding.EncodeToString(b.Bytes())
	g.mime = "image/png"
	g.answer = strings.Join(parts, ",")
	return g, nil
}
