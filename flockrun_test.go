package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseArgsFlagsAndCommand(t *testing.T) {
	opts, err := parseArgs([]string{"--log", "runs.csv", "--timeout", "5s", "/tmp/a.lock", "--", "sh", "-c", "true"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if opts.lockPath != "/tmp/a.lock" {
		t.Fatalf("lock path = %q", opts.lockPath)
	}
	if opts.logPath != "runs.csv" {
		t.Fatalf("log path = %q", opts.logPath)
	}
	if opts.timeout != 5*time.Second {
		t.Fatalf("timeout = %v", opts.timeout)
	}
	if len(opts.command) != 3 || opts.command[0] != "sh" {
		t.Fatalf("command = %v", opts.command)
	}
}

func TestParseArgsRejectsMissingCommand(t *testing.T) {
	if _, err := parseArgs([]string{"/tmp/a.lock"}); err == nil {
		t.Fatal("expected error for missing command")
	}
}

func TestAcquireIsExclusive(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.lock")
	first, err := Acquire(path, false)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	defer func() { _ = first.Release() }()
	if _, err := Acquire(path, false); err == nil {
		t.Fatal("second acquire should fail while lock is held")
	}
}

func TestAppendRunWritesHeaderOnce(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "runs.csv")
	rec := RunRecord{Started: "s", Finished: "f", Command: "job.sh", ExitCode: 0, LockPath: "/tmp/x", DurationMS: 12}
	if err := AppendRun(path, rec); err != nil {
		t.Fatalf("append: %v", err)
	}
	if err := AppendRun(path, rec); err != nil {
		t.Fatalf("append: %v", err)
	}
	runs, err := ReadRuns(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(runs) != 2 {
		t.Fatalf("rows = %d, want 2", len(runs))
	}
	if runs[0].Command != "job.sh" || runs[1].DurationMS != 12 {
		t.Fatalf("unexpected rows: %+v", runs)
	}
}

func TestNotifyRunPostsJSON(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("bad json: %v", err)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	rec := RunRecord{Command: "job.sh", ExitCode: 3, LockPath: "/tmp/x", Started: "s", Finished: "f", DurationMS: 5}
	if err := notifyRun(srv.URL, rec, 2*time.Second); err != nil {
		t.Fatalf("notify: %v", err)
	}
	if got["exit_code"].(float64) != 3 {
		t.Fatalf("exit_code = %v", got["exit_code"])
	}
}

func TestRunHoldsLockAndLogs(t *testing.T) {
	dir := t.TempDir()
	lockPath := filepath.Join(dir, "job.lock")
	logPath := filepath.Join(dir, "runs.csv")
	var out bytes.Buffer
	code := run([]string{"--log", logPath, lockPath, "--", "sh", "-c", "exit 0"}, &out, &out)
	if code != 0 {
		t.Fatalf("code = %d, output = %s", code, out.String())
	}
	runs, err := ReadRuns(logPath)
	if err != nil {
		t.Fatalf("read runs: %v", err)
	}
	if len(runs) != 1 || runs[0].ExitCode != 0 {
		t.Fatalf("unexpected runs: %+v", runs)
	}
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("lock file: %v", err)
	}
}
