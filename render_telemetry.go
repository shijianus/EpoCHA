package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

func pngPayloadBytes(encoded string) int { return len(strings.TrimRight(encoded, "=")) * 6 / 8 }

type renderMetrics struct {
	Generated, Failed, Issued, Accepted, Rejected, Replaced, Expired uint64
	Attempts, Nanoseconds, Bytes                                     uint64
	Reasons                                                          map[string]uint64
}
type renderTelemetry struct {
	mu     sync.Mutex
	groups map[string]renderMetrics
}
type renderObservation struct {
	Groups     map[string]renderMetrics `json:"groups"`
	HeapBytes  uint64                   `json:"heap_bytes"`
	Goroutines int                      `json:"goroutines"`
	Scope      string                   `json:"scope"`
}
type renderPermit struct {
	at     time.Time
	tokens float64
	active bool
}
type renderIdentity struct {
	Mode, Version, Profile string
	Attempts, Bytes        int
	Nanoseconds            int64
}

func allVisualModes() []string {
	return append(append(append([]string{}, candidateModes...), adaptiveModes...), "relief", "slide", "flashlight", frozenTextureMode)
}
func visualVersion(mode string) string {
	if mode == frozenTextureMode {
		return frozenTextureVersion
	}
	if mode == "flashlight" {
		return flashlightVersion
	}
	if mode == "slide" {
		return slideVersion
	}
	if mode == "texture" {
		return textureVersion
	}
	if mode == "contour" {
		return contourVersion
	}
	if mode == "relief" {
		return "r032.1"
	}
	if mode == "adaptive-negative" {
		return "r033.1"
	}
	if mode == "adaptive" {
		return adaptiveVersion
	}
	if mode == "r027" {
		return "r027"
	}
	return "r028-r029"
}
func visualPresentation(mode string) string {
	if mode == "flashlight" || mode == "slide" {
		return "interactive"
	}
	if mode == "r027" || mode == "adaptive" || mode == "texture" || mode == frozenTextureMode {
		return "animated"
	}
	return "static"
}
func (e *engine) metric(mode, level string, change func(*renderMetrics)) {
	if (mode != "r027" && !slices.Contains(allVisualModes(), mode)) || !slices.Contains(candidateLevels, level) {
		return
	}
	e.telemetry.mu.Lock()
	defer e.telemetry.mu.Unlock()
	key := mode + "/" + level
	m := e.telemetry.groups[key]
	if m.Reasons == nil {
		m.Reasons = map[string]uint64{}
	}
	change(&m)
	e.telemetry.groups[key] = m
}
func (e *engine) renderSnapshot() renderObservation {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	out := renderObservation{Groups: map[string]renderMetrics{}, HeapBytes: mem.HeapAlloc, Goroutines: runtime.NumGoroutine(), Scope: "process lifetime; fixed mode/profile dimensions; internal only"}
	e.telemetry.mu.Lock()
	defer e.telemetry.mu.Unlock()
	for k, v := range e.telemetry.groups {
		v.Reasons = copyReasons(v.Reasons)
		out.Groups[k] = v
	}
	return out
}
func copyReasons(in map[string]uint64) map[string]uint64 {
	out := map[string]uint64{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
func (e *engine) acquireRender(ctx context.Context, site string) (func(), error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	e.budgetMu.Lock()
	defer e.budgetMu.Unlock()
	now := time.Now()
	p, exists := e.renderBudgets[site]
	if !exists {
		if len(e.renderBudgets) >= 32 {
			return nil, errRejected
		}
		p = renderPermit{at: now, tokens: 80}
	}
	p.tokens = min(80, p.tokens+now.Sub(p.at).Seconds()*2)
	p.at = now
	if p.active || p.tokens < 1 {
		return nil, errRejected
	}
	select {
	case e.renderSlots <- struct{}{}:
	default:
		return nil, errRejected
	}
	p.tokens--
	p.active = true
	e.renderBudgets[site] = p
	return func() {
		e.budgetMu.Lock()
		p := e.renderBudgets[site]
		p.active = false
		e.renderBudgets[site] = p
		e.budgetMu.Unlock()
		<-e.renderSlots
	}, nil
}
func (e *engine) recordRedemption(id string, accepted bool) {
	var mode, level string
	if e.db.QueryRow("SELECT render_mode,profile FROM challenge_renders WHERE challenge_id=?", id).Scan(&mode, &level) != nil {
		return
	}
	e.metric(mode, level, func(m *renderMetrics) {
		if accepted {
			m.Accepted++
		} else {
			m.Rejected++
		}
	})
}
func expiredRenderGroups(ctx context.Context, tx *sql.Tx, now int64) (map[string][2]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT r.challenge_id,r.render_mode,r.profile FROM challenge_renders r JOIN challenges c ON c.id=r.challenge_id WHERE c.expires<=?`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][2]string{}
	for rows.Next() {
		var id, mode, profile string
		if err = rows.Scan(&id, &mode, &profile); err != nil {
			return nil, err
		}
		out[id] = [2]string{mode, profile}
	}
	return out, rows.Err()
}

func (e *engine) issuancePolicyTx(ctx context.Context, tx *sql.Tx, site, origin, kind, level, mode string) error {
	var raw string
	if err := tx.QueryRowContext(ctx, "SELECT origins FROM sites WHERE id=? AND enabled=1", site).Scan(&raw); err != nil {
		return errRejected
	}
	var origins []string
	if json.Unmarshal([]byte(raw), &origins) != nil || !slices.Contains(origins, origin) {
		return errRejected
	}
	var types, levels string
	err := tx.QueryRowContext(ctx, "SELECT types,levels FROM policies WHERE site=?", site).Scan(&types, &levels)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil {
		var ts, ls []string
		if json.Unmarshal([]byte(types), &ts) != nil || json.Unmarshal([]byte(levels), &ls) != nil {
			return errRejected
		}
		if len(ts) > 0 && !slices.Contains(ts, kind) || len(ls) > 0 && !slices.Contains(ls, level) {
			return errRejected
		}
	}
	if mode != "r027" {
		if !e.visualModes[mode] {
			return errRejected
		}
		if err := tx.QueryRowContext(ctx, "SELECT modes FROM visual_policies WHERE site=?", site).Scan(&raw); err != nil {
			return errRejected
		}
		var modes []string
		if json.Unmarshal([]byte(raw), &modes) != nil || !slices.Contains(modes, mode) {
			return errRejected
		}
	}
	return nil
}
