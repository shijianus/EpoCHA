package m4baseline

import (
	"math"
	"time"
)

type CPUCalibration struct {
	Status         string  `json:"status"`
	Reads          int     `json:"reads"`
	PositiveDeltas int     `json:"positive_deltas"`
	MinPositiveMS  float64 `json:"min_positive_ms"`
	MaxPositiveMS  float64 `json:"max_positive_ms"`
	Note           string  `json:"note"`
}

func calibrateCPU(read func() (float64, float64, error), elapsed time.Duration) CPUCalibration {
	c := CPUCalibration{Status: "BLOCKED", Note: "empirical minimum positive process-CPU delta; conservative resolution bound, not timer unit or accuracy guarantee"}
	u, s, err := read()
	if err != nil {
		return c
	}
	last := u + s
	deadline := time.Now().Add(elapsed)
	for time.Now().Before(deadline) && c.Reads < 200000 {
		u, s, err = read()
		c.Reads++
		value := u + s
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < last {
			return c
		}
		delta := (value - last) * 1000
		if delta > 0 {
			c.PositiveDeltas++
			if c.MinPositiveMS == 0 || delta < c.MinPositiveMS {
				c.MinPositiveMS = delta
			}
			if delta > c.MaxPositiveMS {
				c.MaxPositiveMS = delta
			}
		}
		last = value
	}
	if c.PositiveDeltas >= 8 && c.MinPositiveMS > 0 {
		c.Status = "PASS"
	}
	return c
}
