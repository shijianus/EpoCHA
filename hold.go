package main

import (
	"context"
	"math"
	"time"
)

type holdResult struct {
	Progress float64 `json:"progress"`
	Complete bool    `json:"complete"`
}

// Integrating a full period adds 100 points independently of heartbeat spacing.
func holdAdvance(from, to int64, speed, phase float64) float64 {
	const amplitude = 0.30
	period := 100000 / speed
	angle := 2*math.Pi*math.Mod(float64(from), period)/period + phase
	delta := 2 * math.Pi * float64(to-from) / period
	return speed*float64(to-from)/1000 + 100*amplitude/(2*math.Pi)*(math.Cos(angle)-math.Cos(angle+delta))
}

func (e *engine) hold(ctx context.Context, token, origin string, down bool) (holdResult, error) {
	var out holdResult
	c, err := e.parse(token, "challenge")
	if err != nil || origin != c.Origin {
		return out, errRejected
	}
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	var progress, speed, phase float64
	var last int64
	var wasDown int
	err = tx.QueryRowContext(ctx, `SELECT h.progress,h.last_ms,h.down,h.speed,h.phase FROM holds h JOIN challenges c ON h.id=c.id JOIN sites s ON c.site=s.id WHERE h.id=? AND c.origin=? AND c.site=? AND c.state=0 AND c.expires>? AND s.enabled=1`, c.ID, c.Origin, c.Site, time.Now().Unix()).Scan(&progress, &last, &wasDown, &speed, &phase)
	if err != nil {
		return out, errRejected
	}
	now := time.Now().UnixMilli()
	elapsed := float64(now-last) / 1000
	if progress < 100 {
		if wasDown == 1 && elapsed <= 1.5 {
			progress += holdAdvance(last, now, speed, phase)
		} else {
			progress -= elapsed * 32
		}
		progress = max(0, min(100, progress))
	}
	_, err = tx.ExecContext(ctx, "UPDATE holds SET progress=?,last_ms=?,down=? WHERE id=?", progress, now, down, c.ID)
	if err != nil {
		return out, err
	}
	if err = tx.Commit(); err != nil {
		return out, err
	}
	return holdResult{progress, progress >= 100}, nil
}
