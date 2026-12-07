package generator

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	mrand "math/rand"
	"strings"
	"testing"
)

func newTestTextImageV4(t *testing.T) TextImage {
	t.Helper()
	g, err := NewTextImageV4(bytes.Repeat([]byte{0x66}, testMACKeyLen))
	if err != nil {
		t.Fatalf("NewTextImageV4: %v", err)
	}
	return g
}

func genOneV4(t *testing.T, g TextImage, difficulty int, seed string) (string, Question) {
	t.Helper()
	answer, err := TextImageV4AnswerFrom(detStream(t, "epocha-v4-gen-"+seed))
	if err != nil {
		t.Fatalf("TextImageV4AnswerFrom: %v", err)
	}
	q, err := g.Generate(context.Background(), Params{Difficulty: difficulty}, detStream(t, "epocha-v4-gen-"+seed))
	if err != nil {
		t.Fatalf("v4 生成失败（难度 %d，seed %s）: %v", difficulty, seed, err)
	}
	return answer, q
}

func TestTextImageV4IdentityAndShape(t *testing.T) {
	g := newTestTextImageV4(t)
	if g.ID() != TextImageV4ID || g.Version() != "v4" || g.Media() != MediaImage {
		t.Fatalf("v4 身份不符: id=%q version=%q media=%q", g.ID(), g.Version(), g.Media())
	}
	for difficulty := 1; difficulty <= MaxDifficulties; difficulty++ {
		params, err := TextImageV4Params(difficulty)
		if err != nil {
			t.Fatal(err)
		}
		if err := params.validate(); err != nil {
			t.Fatalf("v4 d%d 参数不合法: %v", difficulty, err)
		}
		if params.style.LocalWarpAmp < 2 || params.style.LocalWarpAmp > 6 {
			t.Fatalf("v4 d%d 局部形变幅度越界: %+v", difficulty, params.style)
		}
		if params.style.PaperGray-(params.style.InkGray+params.style.InkSpread) < 114 {
			t.Fatalf("v4 d%d 墨纸对比低于有界下限: %+v", difficulty, params.style)
		}
		for sample := 0; sample < 4; sample++ {
			answer, q := genOneV4(t, g, difficulty, seedN("v4-shape", sample*7+difficulty))
			if len(answer) != TextImageV4Length {
				t.Fatalf("v4 d%d 答案长度 %d ≠ %d", difficulty, len(answer), TextImageV4Length)
			}
			if q.MimeType != MimeTypePNG || len(q.Verifier) != verifierNonceSz+TextImageV4Length*charTagSz {
				t.Fatalf("v4 d%d 媒体/verifier 形状不符: mime=%q verifier=%d", difficulty, q.MimeType, len(q.Verifier))
			}
			if len(q.Asset) > MaxImageAssetBytes {
				t.Fatalf("v4 d%d PNG %d 字节，越界", difficulty, len(q.Asset))
			}
			img, err := png.Decode(bytes.NewReader(q.Asset))
			if err != nil {
				t.Fatalf("v4 d%d 不是合法 PNG: %v", difficulty, err)
			}
			if b := img.Bounds(); b.Dx() != params.Width || b.Dy() != params.Height {
				t.Fatalf("v4 d%d PNG 尺寸 %v 与档位 %dx%d 不符", difficulty, b, params.Width, params.Height)
			}
			if !g.Verify(q.Verifier, answer) || !g.Verify(q.Verifier, corruptFirst(answer)) {
				t.Fatalf("v4 d%d 正确答案或单字符容差没有通过", difficulty)
			}
			if g.Verify(q.Verifier, corruptTwo(answer)) {
				t.Fatalf("v4 d%d 两个字符错误竟通过", difficulty)
			}
			pub, err := g.SanitizePublic(mustJSON(t, q.Payload))
			if err != nil || pub["tolerant"] != 1 {
				t.Fatalf("v4 d%d 公开题面不符合契约: public=%+v err=%v", difficulty, pub, err)
			}
		}
	}
}

func TestTextImageV4AnswerFromMatchesGenerate(t *testing.T) {
	g := newTestTextImageV4(t)
	for i := 0; i < 20; i++ {
		seed := seedN("v4-answer", i)
		want, err := TextImageV4AnswerFrom(detStream(t, "epocha-v4-gen-"+seed))
		if err != nil {
			t.Fatal(err)
		}
		got, _ := genOneV4(t, g, 3, seed)
		if got != want {
			t.Fatalf("第 %d 次离线答案与生成答案不符", i)
		}
	}
}

func TestTextImageV4LocalWarpIsDeterministicAndNontrivial(t *testing.T) {
	src := image.NewAlpha(image.Rect(0, 0, 64, 64))
	for y := 12; y < 52; y++ {
		for x := 28; x < 36; x++ {
			src.SetAlpha(x, y, color.Alpha{A: 255})
		}
	}
	first := warpAlphaLocal(src, 5, 32, mrand.New(mrand.NewSource(7)))
	second := warpAlphaLocal(src, 5, 32, mrand.New(mrand.NewSource(7)))
	if !bytes.Equal(first.Pix, second.Pix) {
		t.Fatal("相同渲染熵产生了不同局部形变")
	}
	if bytes.Equal(first.Pix, src.Pix) {
		t.Fatal("局部形变没有改变输入笔画")
	}
}

func TestTextImageV4Bounds(t *testing.T) {
	for difficulty := 1; difficulty <= MaxDifficulties; difficulty++ {
		params, err := TextImageV4Params(difficulty)
		if err != nil {
			t.Fatal(err)
		}
		if err := params.validate(); err != nil {
			t.Fatalf("d%d 有效参数被拒: %v", difficulty, err)
		}
		bad := params
		bad.style.LocalWarpAmp = 7
		if err := bad.validate(); err == nil {
			t.Fatalf("d%d 超限局部形变被接受", difficulty)
		}
		bad = params
		bad.style.InkSpread++
		if params.style.PaperGray-(bad.style.InkGray+bad.style.InkSpread) < 114 {
			if err := bad.validate(); err == nil {
				t.Fatalf("d%d 墨纸对比低于硬下限仍被接受", difficulty)
			}
		}
		bad = params
		bad.Margin = bad.style.LocalWarpAmp + 2*bad.style.BlurPasses + 1
		if err := bad.validate(); err == nil {
			t.Fatalf("d%d 不足的局部形变安全边距被接受", difficulty)
		}
	}
	if _, err := TextImageV4Params(0); err == nil {
		t.Fatal("v4 难度 0 应被拒")
	}
	if _, err := NewTextImageV4(bytes.Repeat([]byte{1}, 16)); err == nil {
		t.Fatal("短 verifier 密钥应被拒")
	}
}

func TestTextImageV4NormalizeAndPrivateLeak(t *testing.T) {
	g := newTestTextImageV4(t)
	if got, ok := g.NormalizeAnswer(" abcdef "); !ok || got != "ABCDEF" {
		t.Fatalf("规范化结果=%q ok=%v", got, ok)
	}
	answer, q := genOneV4(t, g, 5, "v4-private")
	raw := mustJSON(t, q.Payload)
	if bytes.Contains(raw, []byte(answer)) || findPrivateLeak(raw, q.Verifier) {
		t.Fatal("v4 公开 payload 含答案或 verifier")
	}
	if bytes.Contains(q.Asset, []byte(answer)) || bytes.Contains(q.Asset, []byte("PrivateVerifier")) {
		t.Fatal("v4 PNG 原始字节含答案或私有字段名")
	}
	if strings.Contains(string(raw), "PrivateVerifier") {
		t.Fatal("v4 payload 暴露 verifier 字段名")
	}
}
