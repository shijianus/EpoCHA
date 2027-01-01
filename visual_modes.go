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
	if mode == frozenTextureMode {
		return canonicalQuestionType(kind) == textRecognitionType.ID && level == "enhanced"
	}
	if canonicalQuestionType(kind) == textRecognitionType.ID && level == "hell" {
		return slices.Contains(allVisualModes(), mode)
	}
	return mode == "" || mode == "r027"
}

func textProfiles(hellModes []textRenderMode) []textProfile {
	names := []string{"原版容易", "普通", "增强", "高难度", "地狱"}
	original := textRenderMode{"r027", "原版 · 动画", "animated", "experimental-visual", "baseline", slices.Clone(candidateLevels[:4])}
	profiles := make([]textProfile, 0, len(candidateLevels))
	for i, level := range candidateLevels {
		modes := []textRenderMode{original}
		if level == "hell" {
			modes = []textRenderMode{}
		}
		for _, candidate := range hellModes {
			if slices.Contains(candidate.Levels, level) {
				modes = append(modes, candidate)
			}
		}
		profile := textProfile{ID: level, Name: names[i], RenderModes: modes}
		if len(modes) != 0 {
			profile.DefaultRenderMode = modes[0].ID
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
	modes := []textRenderMode{}
	add := func(id, name, group string) {
		if e.visualModeAllowed(ctx, site, id) == nil {
			modes = append(modes, textRenderMode{id, name, visualPresentation(id), "experimental-visual", group, []string{"hell"}})
		}
	}
	add("adaptive-negative", "曲面正负空间 · 静态", "candidate")
	add("relief", "曲面留白 · 静态实验", "candidate")
	names := []string{"Negative Space · 正负空间", "Deconstructed · 解构字形", "Contour · 轮廓字形", "Fragmented · 分段字形", "Gestalt · 视觉补全", "Texture · 纹理字形"}
	for i, mode := range candidateModes {
		label := names[i] + " · 静态实验"
		if mode == "texture" {
			label = names[i] + " · 动态实验"
		}
		add(mode, label, "historical")
	}
	add("adaptive", "冷蓝流形 · 动画", "historical")
	add("slide", "滑动显字 · 交互实验", "candidate")
	add("flashlight", "手电寻字 · 框内交互", "candidate")
	if e.visualModeAllowed(ctx, site, frozenTextureMode) == nil {
		modes = append(modes, textRenderMode{frozenTextureMode, "Texture · 旧版动态", "animated", "experimental-visual", "historical", []string{"enhanced"}})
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
	if mode == frozenTextureMode || mode == "flashlight" || mode == "slide" || mode == "texture" || mode == "contour" || mode == "relief" || slices.Contains(adaptiveModes, mode) {
		if canonicalQuestionType(kind) != textRecognitionType.ID {
			return generated{}, errRejected
		}
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		answerSampler := sampleTextAnswer
		if mode == "texture" {
			answerSampler = sampleTextureAnswer
		}
		if mode == frozenTextureMode {
			answerSampler = sampleFrozenTextureAnswer
		}
		answer, err := answerSampler()

		if err != nil {
			return generated{}, err
		}
		var seed [8]byte
		if _, err = rand.Read(seed[:]); err != nil {
			return generated{}, err
		}
		var atlas *image.Paletted
		var report renderReport
		seed64 := binary.LittleEndian.Uint64(seed[:])
		switch mode {
		case frozenTextureMode:
			atlas, report, err = frozenTextureAtlas(ctx, answer, level, seed64)
		case "flashlight":
			atlas, report, err = flashlightAtlas(ctx, answer, level, seed64)
		case "slide":
			atlas, report, err = slideAtlas(ctx, answer, level, seed64)
		case "texture":
			atlas, report, err = textureAtlas(ctx, answer, level, seed64)
		case "contour":
			atlas, report, err = contourAtlas(ctx, answer, level, seed64)
		case "relief":
			atlas, report, err = reliefAtlas(ctx, answer, level, seed64)
		default:
			atlas, report, err = adaptiveAtlas(ctx, answer, mode, level, seed64)
		}
		if err != nil {
			return generated{renderReport: report}, err
		}
		g, err := encodeFogLetters(atlas, answer)
		if mode == "flashlight" {
			g.instruction = "从左到右输入六位，区分大小写。"
		}
		if mode == "slide" {
			g.instruction = "左右滑动，输入六位，区分大小写。"
		}
		if mode == "texture" || mode == frozenTextureMode {
			g.instruction = textureInstruction
		}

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
