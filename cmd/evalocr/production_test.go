package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/shijianus/EpoCHA/internal/eval"
)

func TestV3ContractRejectedBeforeToolLookup(t *testing.T) {
	dir := t.TempDir()
	gt := writeGround(t, dir, eval.Sample{File: "a.png", Answer: "ABCD23", Generator: "text-image-v3", Version: "unknown"})
	code, err := measure(&options{groundTruth: gt, imageDir: dir, ocrCmd: "/missing-ocr", normalize: "textimage-v3"})
	if code != 1 || err == nil {
		t.Fatalf("bad sample contract must fail before tool lookup: code=%d err=%v", code, err)
	}
}

func TestV3NativeReportUsesProductionTolerance(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.png"), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	gt := writeGround(t, dir, eval.Sample{File: "a.png", Answer: "ABCD23", Generator: "text-image-v3", Version: "v3"})
	old := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	defer func() { os.Stdout = old; reader.Close(); writer.Close() }()
	code, err := measure(&options{groundTruth: gt, imageDir: dir, ocrCmd: fakeOCR(t, `echo ABCD24`), ocrArgs: []string{"{image}"}, timeout: time.Second, normalize: "textimage-v3"})
	if code != 0 || err != nil {
		t.Fatalf("code=%d err=%v", code, err)
	}
	writer.Close()
	os.Stdout = old
	raw, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "严格通过率      : 0.00%") || !strings.Contains(string(raw), "生产接受率      : 100.00%") {
		t.Fatalf("report lost dual scoring: %s", raw)
	}
}
