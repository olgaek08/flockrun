package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// notifyRun POSTs the run record as JSON to url and requires a 2xx reply.
func notifyRun(url string, rec RunRecord, timeout time.Duration) error {
	payload, err := json.Marshal(map[string]any{
		"started":     rec.Started,
		"finished":    rec.Finished,
		"command":     rec.Command,
		"exit_code":   rec.ExitCode,
		"lock_path":   rec.LockPath,
		"duration_ms": rec.DurationMS,
	})
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("notify returned %s", resp.Status)
	}
	return nil
}
