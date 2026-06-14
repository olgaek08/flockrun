package main

import (
	"encoding/csv"
	"errors"
	"os"
	"strconv"
)

var runHeader = []string{"started", "finished", "command", "exit_code", "lock_path", "duration_ms"}

// RunRecord is one completed child execution.
type RunRecord struct {
	Started    string
	Finished   string
	Command    string
	ExitCode   int
	LockPath   string
	DurationMS int64
}

// AppendRun adds a row to the CSV run log, writing the header on first use.
func AppendRun(path string, rec RunRecord) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	if info.Size() == 0 {
		if err := w.Write(runHeader); err != nil {
			return err
		}
	}
	row := []string{
		rec.Started,
		rec.Finished,
		rec.Command,
		strconv.Itoa(rec.ExitCode),
		rec.LockPath,
		strconv.FormatInt(rec.DurationMS, 10),
	}
	if err := w.Write(row); err != nil {
		return err
	}
	w.Flush()
	return w.Error()
}

// ReadRuns parses an existing run log, header included.
func ReadRuns(path string) ([]RunRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("empty run log")
	}
	runs := make([]RunRecord, 0, len(rows)-1)
	for _, row := range rows[1:] {
		if len(row) != len(runHeader) {
			return nil, errors.New("malformed run row")
		}
		code, err := strconv.Atoi(row[3])
		if err != nil {
			return nil, err
		}
		ms, err := strconv.ParseInt(row[5], 10, 64)
		if err != nil {
			return nil, err
		}
		runs = append(runs, RunRecord{
			Started:    row[0],
			Finished:   row[1],
			Command:    row[2],
			ExitCode:   code,
			LockPath:   row[4],
			DurationMS: ms,
		})
	}
	return runs, nil
}
