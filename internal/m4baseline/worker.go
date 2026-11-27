package m4baseline

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os/exec"
	"time"

	"github.com/shijianus/EpoCHA/internal/m4baseline/solver"
)

type WorkerResult struct {
	Outcome  solver.Outcome
	UserMS   float64
	SystemMS float64
	WallMS   float64
	RSSBytes uint64
	CPUValid bool
	Status   string
}

func measurePublic(id string, public []byte) WorkerResult {
	u0, s0, e0 := processCPUSeconds()
	start := time.Now()
	out := solver.CheckedSolve(id, public)
	wall := time.Since(start)
	u1, s1, e1 := processCPUSeconds()
	return WorkerResult{Outcome: out, UserMS: (u1 - u0) * 1000, SystemMS: (s1 - s0) * 1000, WallMS: float64(wall.Nanoseconds()) / 1e6, RSSBytes: rssBytes(), CPUValid: e0 == nil && e1 == nil && u1 >= u0 && s1 >= s0}
}

// ServePublicWorker receives only the public DTO through stdin. No verifier,
// generation seed, expected solution or database path is part of this protocol.
func ServePublicWorker(id string, input io.Reader, output io.Writer) error {
	b, err := io.ReadAll(io.LimitReader(input, (1<<20)+1))
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(measurePublic(id, b))
}

func subprocessSolve(ctx context.Context, command, id string, public []byte, timeout time.Duration) WorkerResult {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, command, "--solve-public", id)
	cmd.Stdin = bytes.NewReader(public)
	var out limitedOutput
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	start := time.Now()
	err := cmd.Run()
	if ctx.Err() != nil {
		return WorkerResult{Outcome: solver.Outcome{GaveUp: true, Note: "timeout"}, Status: "timeout", WallMS: float64(time.Since(start).Nanoseconds()) / 1e6}
	}
	var r WorkerResult
	if err != nil || json.Unmarshal(out.Bytes(), &r) != nil {
		return WorkerResult{Outcome: solver.Outcome{GaveUp: true, Note: "worker_error"}, Status: "worker_error", WallMS: float64(time.Since(start).Nanoseconds()) / 1e6}
	}
	return r
}

type limitedOutput struct{ bytes.Buffer }

func (b *limitedOutput) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 65536 {
		return 0, io.ErrShortBuffer
	}
	return b.Buffer.Write(p)
}
