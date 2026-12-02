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

// Existing challenges have a nonnegative wall-clock phase. New challenges use
// the distance travelled so releasing and pressing again preserves their phase.
const positionBasedHold = -1.0

type holdPoint struct {
	progress float64
	time     float64
}

var holdCurve = func() [33]holdPoint {
	var curve [33]holdPoint
	for i := 1; i < len(curve); i++ {
		t := float64(i) / 32
		p := t - 0.30*math.Sin(2*math.Pi*t)/(2*math.Pi)
		previous := curve[i-1]
		// The widget permits either variable speed or linear reduced motion.
		curve[i] = holdPoint{p, previous.time + min(1.0/32, p-previous.progress)}
	}
	return curve
}()

func holdIncrement(progress float64, from, to int64, speed, phase float64) float64 {
	if phase != positionBasedHold {
		return holdAdvance(from, to, speed, phase)
	}
	nominal := 100000 / speed
	// Preserve the prior full-hold duration wherever both visual modes
	// allow it, and never let a legitimate resume outrun the server clock.
	scale := min(nominal/holdCurve[32].time, nominal+300)
	p := progress / 100
	remaining := float64(max(int64(0), to-from)) / scale
	for i := 1; i < len(holdCurve); i++ {
		next, previous := holdCurve[i], holdCurve[i-1]
		if p >= next.progress {
			continue
		}
		rate := (next.progress - previous.progress) / (next.time - previous.time)
		needed := (next.progress - p) / rate
		if remaining < needed {
			return (p+remaining*rate)*100 - progress
		}
		remaining -= needed
		p = next.progress
	}
	return 100 - progress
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
			progress += holdIncrement(progress, last, now, speed, phase)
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
