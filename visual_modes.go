package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/png"
	"slices"
	"time"
)

type textRenderMode struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Presentation string   `json:"presentation"`
	Assurance    string   `json:"assurance"`
	Group        string   `json:"group"`
	Levels       []string `json:"levels"`
}

type textProfile struct {
	ID                string           `json:"id"`
	Name              string           `json:"name"`
	DefaultRenderMode string           `json:"default_render_mode"`
	RenderModes       []textRenderMode `json:"render_modes"`
}

func validRenderSelection(kind, level, mode string) bool {
	return mode == "" || mode == "r027" || canonicalQuestionType(kind) == textRecognitionType.ID && level == "hell"
}

func (e *engine) textProfiles(ctx context.Context, site string) []textProfile {
	modes := e.textRenderModes(ctx, site)
	names := []string{"原版容易", "普通", "增强", "高难度", "地狱"}
	profiles := make([]textProfile, 0, len(candidateLevels))
	for i, level := range candidateLevels {
		profile := textProfile{ID: level, Name: names[i], DefaultRenderMode: "r027", RenderModes: []textRenderMode{}}
		for _, mode := range modes {
			if slices.Contains(mode.Levels, level) {
				profile.RenderModes = append(profile.RenderModes, mode)
			}
		}
		profiles = append(profiles, profile)
	}
	return profiles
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
	modes := []textRenderMode{{"r027", "原版 · 动画", "animated", "experimental-visual", "baseline", append([]string{}, candidateLevels...)}}
	names := []string{"Negative Space · 正负空间", "Deconstructed · 解构字形", "Contour · 轮廓字形", "Fragmented · 分段字形", "Gestalt · 视觉补全", "Texture · 纹理字形"}
	for i, mode := range candidateModes {
		if e.visualModeAllowed(ctx, site, mode) == nil {
			modes = append(modes, textRenderMode{mode, names[i] + " · 静态实验", "static", "experimental-visual", "historical", []string{"hell"}})
		}
	}
	for i, mode := range adaptiveModes {
		if e.visualModeAllowed(ctx, site, mode) == nil {
			modes = append(modes, textRenderMode{mode, []string{"冷蓝流形 · 动画", "曲面正负空间 · 静态"}[i], visualPresentation(mode), "experimental-visual", "historical", []string{"hell"}})
		}
	}
	if e.visualModeAllowed(ctx, site, "relief") == nil {
		modes = append(modes, textRenderMode{"relief", "曲面留白 · 静态实验", "static", "experimental-visual", "candidate", []string{"hell"}})
	}
	return modes
}

func generateVisualQuestion(kind, level, mode string) (generated, error) {
	return generateVisualQuestionContext(context.Background(), kind, level, mode)
}
func generateVisualQuestionContext(ctx context.Context, kind, level, mode string) (generated, error) {
	if !validRenderSelection(kind, level, mode) {
		return generated{}, errRejected
	}
	if mode == "relief" || slices.Contains(adaptiveModes, mode) {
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
		var atlas *image.Paletted
		var report renderReport
		if mode == "relief" {
			atlas, report, err = reliefAtlas(ctx, answer, level, binary.LittleEndian.Uint64(seed[:]))
		} else {
			atlas, report, err = adaptiveAtlas(ctx, answer, mode, level, binary.LittleEndian.Uint64(seed[:]))
		}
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
