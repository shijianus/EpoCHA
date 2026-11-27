package m4baseline

import (
	"context"
	"testing"
)

func TestCurrentBaselineCanProduceValidMeasurement(t *testing.T) {
	s, rows, err := Run(context.Background(), Config{Challenges: 3, Difficulty: 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 21 {
		t.Fatalf("rows=%d", len(rows))
	}
	for _, r := range s.Results {
		if r.MeasurementStatus != "VALID" || r.Verdict == "BLOCKED" {
			t.Errorf("%s: %s/%s", r.Generator, r.MeasurementStatus, r.Verdict)
		}
	}
	if s.Config["controls"] == nil || s.Config["cpu_calibration"] == nil {
		t.Error("control/calibration evidence absent")
	}
}

func TestInterruptedAttemptsRemainInDenominator(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s, rows, err := Run(ctx, Config{Challenges: 10, Generators: []string{"tile-rotation-v1"}}, nil)
	if err == nil {
		t.Fatal("missing interruption")
	}
	if len(rows) != 10 || s.Overall.Total != 10 || s.Results[0].Total != 10 {
		t.Fatalf("lost denominator: rows=%d overall=%d", len(rows), s.Overall.Total)
	}
	if s.Results[0].Verdict != "BLOCKED" {
		t.Fatal("interrupted run qualified")
	}
}
