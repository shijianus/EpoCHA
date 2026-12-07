package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"image/png"
	"slices"
	"time"
)

type textRenderMode struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Presentation string `json:"presentation"`
	Assurance    string `json:"assurance"`
}

func (e *engine) configureVisualModes(modes []string) error {
	allowed := make(map[string]bool, len(modes))
	for _, mode := range modes {
		if !slices.Contains(allVisualModes(), mode) || allowed[mode] {
			return errRejected
		}
		allowed[mode] = true
	}
	e.visualModes = allowed
	return nil
}

func (e *engine) visualModeAllowed(ctx context.Context, site, mode string) error {
	if mode == "r027" {
		return nil
	}
	if !e.visualModes[mode] {
		return errRejected
	}
	var raw string
	if err := e.db.QueryRowContext(ctx, "SELECT modes FROM visual_policies WHERE site=?", site).Scan(&raw); err != nil {
		return errRejected
	}
	var modes []string
	if json.Unmarshal([]byte(raw), &modes) != nil || !slices.Contains(modes, mode) {
		return errRejected
	}
	return nil
}

func (e *engine) textRenderModes(ctx context.Context, site string) []textRenderMode {
	modes := []textRenderMode{{"r027", "R027 Baseline · 动画", "animated", "experimental-visual"}}
	names := []string{"Negative Space · 正负空间", "Deconstructed · 解构字形", "Contour · 轮廓字形", "Fragmented · 分段字形", "Gestalt · 视觉补全", "Texture · 纹理字形"}
	for i, mode := range candidateModes {
		if e.visualModeAllowed(ctx, site, mode) == nil {
			modes = append(modes, textRenderMode{mode, names[i] + " · 静态实验", "static", "experimental-visual"})
		}
	}
	for i, mode := range adaptiveModes {
		if e.visualModeAllowed(ctx, site, mode) == nil {
			modes = append(modes, textRenderMode{mode, []string{"R030 · 冷蓝流形 · 动画", "R030 · 曲面正负空间 · 静态"}[i], visualPresentation(mode), "experimental-visual"})
		}
	}
	return modes
}

func generateVisualQuestion(kind, level, mode string) (generated, error) {
	return generateVisualQuestionContext(context.Background(), kind, level, mode)
}
func generateVisualQuestionContext(ctx context.Context, kind, level, mode string) (generated, error) {
	if slices.Contains(adaptiveModes, mode) {
		if canonicalQuestionType(kind) != textRecognitionType.ID {
			return generated{}, errRejected
		}
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		answer, err := sampleTextAnswer()
		if err != nil {
			return generated{}, err
		}
		var seed [8]byte
		if _, err = rand.Read(seed[:]); err != nil {
			return generated{}, err
		}
		atlas, report, err := adaptiveAtlas(ctx, answer, mode, level, binary.LittleEndian.Uint64(seed[:]))
		if err != nil {
			return generated{renderReport: report}, err
		}
		g, err := encodeFogLetters(atlas, answer)
		g.renderReport = report
		return g, err
	}
	if mode == "" || mode == "r027" {
		return generate(kind, level)
	}
	if canonicalQuestionType(kind) != textRecognitionType.ID || !slices.Contains(candidateModes, mode) {
		return generated{}, errRejected
	}
	index := slices.Index(candidateLevels, level)
	if index < 0 {
		return generated{}, errRejected
	}
	// A wide character combination can fail every layout for one seed family.
	// Resample the whole question while retaining the requested visual system.
	for range 4 {
		answer, err := sampleTextAnswer()
		if err != nil {
			return generated{}, err
		}
		var seedBytes [8]byte
		if _, err = rand.Read(seedBytes[:]); err != nil {
			return generated{}, err
		}
		seed := binary.LittleEndian.Uint64(seedBytes[:])
		f, err := candidateRender(answer, mode, index, seed)
		if err != nil {
			continue
		}
		if candidateValidate(f) != nil {
			continue
		}
		var buf bytes.Buffer
		if err = png.Encode(&buf, f.Image); err != nil {
			return generated{}, err
		}
		if buf.Len() > 65536 {
			return generated{}, errRejected
		}
		return generated{answer: answer, image: base64.StdEncoding.EncodeToString(buf.Bytes()), mime: "image/png", instruction: fogInstruction}, nil
	}
	return generated{}, errRejected
}

// The table is additive: old configurations and rows retain baseline semantics.
func visualPolicyValue(tx *sql.Tx, site string) (string, error) {
	var value string
	err := tx.QueryRow("SELECT modes FROM visual_policies WHERE site=?", site).Scan(&value)
	if err == sql.ErrNoRows {
		return "null", nil
	}
	return value, err
}
