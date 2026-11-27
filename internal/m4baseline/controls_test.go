package m4baseline

import (
	"context"
	"fmt"
	"github.com/shijianus/EpoCHA/internal/m4baseline/solver"
	"os"
	"testing"
	"time"
)

func TestIndependentPublicControlSuite(t *testing.T) {
	results := runControls(solver.CheckedSolve)
	if len(results) != 7 {
		t.Fatal("missing fixture")
	}
	for id, c := range results {
		if !c.passed() {
			t.Errorf("%s controls: %+v", id, c)
		}
	}
	broken := runControls(func(string, []byte) solver.Outcome { return solver.Outcome{Answer: "always-pass"} })
	for id, c := range broken {
		if c.passed() {
			t.Errorf("broken solver qualified %s", id)
		}
	}
}

func TestCPUCalibrationRejectsZeroAndBackwardsClock(t *testing.T) {
	zero := func() (float64, float64, error) { return 0, 0, nil }
	if calibrateCPU(zero, time.Millisecond).Status != "BLOCKED" {
		t.Fatal("zero clock passed")
	}
	v := 1.0
	backwards := func() (float64, float64, error) { v -= 0.001; return v, 0, nil }
	if calibrateCPU(backwards, time.Millisecond).Status != "BLOCKED" {
		t.Fatal("backwards clock passed")
	}
	increasing := func() (float64, float64, error) { v += 0.001; return v, 0, nil }
	c := calibrateCPU(increasing, 10*time.Millisecond)
	if c.Status != "PASS" || c.MinPositiveMS < 0.999 || c.MinPositiveMS > 1.001 {
		t.Fatalf("%+v", c)
	}
}

// Only this test executable responds to the sentinel; production has no such hook.
func init() {
	if os.Getenv("EPOCHA_M4_TEST_CHILD") != "1" || len(os.Args) != 3 || os.Args[1] != "--solve-public" {
		return
	}
	switch os.Args[2] {
	case "timeout":
		time.Sleep(time.Minute)
	case "bad-json":
		fmt.Print("broken")
	case "crash":
		os.Exit(7)
	}
	os.Exit(0)
}

func TestWorkerHardTimeoutAndFailureRemainFailures(t *testing.T) {
	t.Setenv("EPOCHA_M4_TEST_CHILD", "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"timeout", "bad-json", "crash"} {
		budget := 3 * time.Second
		if id == "timeout" {
			budget = 30 * time.Millisecond
		}
		got := subprocessSolve(context.Background(), exe, id, []byte(`{}`), budget)
		want := "worker_error"
		if id == "timeout" {
			want = "timeout"
		}
		if got.Status != want || got.Outcome.Answer != "" {
			t.Fatalf("%s: %+v", id, got)
		}
	}
}
