package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

type options struct {
	lockPath  string
	command   []string
	logPath   string
	notifyURL string
	timeout   time.Duration
	noWait    bool
	showHelp  bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func parseArgs(args []string) (options, error) {
	opts := options{}
	i := 0
	for i < len(args) {
		arg := args[i]
		if arg == "--" {
			i++
			break
		}
		if arg == "-h" || arg == "--help" {
			opts.showHelp = true
			return opts, nil
		}
		if !strings.HasPrefix(arg, "-") {
			opts.lockPath = arg
			i++
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		if !hasValue {
			if name == "--no-wait" {
				opts.noWait = true
				i++
				continue
			}
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%s needs a value", name)
			}
			value = args[i+1]
			i += 2
		} else {
			i++
		}
		switch name {
		case "--log":
			opts.logPath = value
		case "--notify":
			opts.notifyURL = value
		case "--timeout":
			d, err := time.ParseDuration(value)
			if err != nil {
				return opts, fmt.Errorf("bad timeout: %w", err)
			}
			opts.timeout = d
		default:
			return opts, fmt.Errorf("unknown flag %q", name)
		}
	}
	if opts.lockPath == "" {
		return opts, errors.New("missing lock path")
	}
	if i >= len(args) {
		return opts, errors.New("missing command after --")
	}
	opts.command = args[i:]
	return opts, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "flockrun:", err)
		return 2
	}
	if opts.showHelp {
		fmt.Fprintln(stdout, "usage: flockrun [flags] LOCK -- COMMAND [ARGS...]")
		return 0
	}
	lock, err := Acquire(opts.lockPath, !opts.noWait)
	if err != nil {
		fmt.Fprintln(stderr, "flockrun:", err)
		return 1
	}
	defer func() { _ = lock.Release() }()

	started := time.Now()
	code, runErr := execute(opts, stdout, stderr)
	finished := time.Now()

	rec := RunRecord{
		Started:    started.UTC().Format(time.RFC3339),
		Finished:   finished.UTC().Format(time.RFC3339),
		Command:    strings.Join(opts.command, " "),
		ExitCode:   code,
		LockPath:   opts.lockPath,
		DurationMS: finished.Sub(started).Milliseconds(),
	}
	if opts.logPath != "" {
		if err := AppendRun(opts.logPath, rec); err != nil {
			fmt.Fprintln(stderr, "flockrun: log:", err)
		}
	}
	if opts.notifyURL != "" {
		if err := notifyRun(opts.notifyURL, rec, 5*time.Second); err != nil {
			fmt.Fprintln(stderr, "flockrun: notify:", err)
		}
	}
	if runErr != nil {
		fmt.Fprintln(stderr, "flockrun:", runErr)
	}
	return code
}

func execute(opts options, stdout, stderr io.Writer) (int, error) {
	ctx := context.Background()
	if opts.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.timeout)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, opts.command[0], opts.command[1:]...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	return 1, err
}
