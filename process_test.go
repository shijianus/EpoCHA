package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type restartFixture struct {
	Path     string
	Key      []byte
	Response string
	Accept   bool
}

func TestVerifySubprocessHelper(t *testing.T) {
	path := os.Getenv("EPOCHA_QA_RESTART_FIXTURE")
	if path == "" {
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f restartFixture
	if json.Unmarshal(b, &f) != nil {
		t.Fatal("fixture invalid")
	}
	e, err := openEngine(f.Path, f.Key)
	if err != nil {
		t.Fatal(err)
	}
	defer e.db.Close()
	_, err = e.verify(context.Background(), "test-secret", f.Response)
	if (err == nil) != f.Accept {
		t.Fatal("restart verification result differs")
	}
}
func TestResponseReplayRejectedAfterActualProcessExit(t *testing.T) {
	e := testEngine(t)
	q := issueTest(t, e)
	r, err := e.redeem(context.Background(), q.Token, "https://test.example", proof(q.Pow), "continue")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "fixture.json")
	f := restartFixture{e.path, e.master, r.Token, true}
	for _, accept := range []bool{true, false} {
		f.Accept = accept
		b, _ := json.Marshal(f)
		if err = os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestVerifySubprocessHelper$")
		cmd.Env = append(os.Environ(), "EPOCHA_QA_RESTART_FIXTURE="+path)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("subprocess: %v: %s", err, output)
		}
	}
}

func TestDataDirectoryLockIsExclusive(t *testing.T) {
	dir := t.TempDir()
	first, err := lockDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := lockDirectory(dir); err == nil {
		second.Close()
		first.Close()
		t.Fatal("second lock accepted")
	}
	if err = first.Close(); err != nil {
		t.Fatal(err)
	}
	third, err := lockDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	third.Close()
	if _, err = os.Stat(filepath.Join(dir, ".epocha.lock")); err != nil {
		t.Fatal("lock file removed")
	}
}
