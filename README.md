# flockrun

Advisory lock wrapper: takes a flock on a path, then runs a command while holding it. Two jobs sharing a lock path never overlap.

## Why

Cron jobs and deploy hooks step on each other. flock(2) already solves that; this is a thin CLI so the shell doesn't have to.

## Behavior

- `flockrun /tmp/job.lock -- ./job.sh` blocks until the lock is free.
- `--no-wait` fails fast with exit 1 when the lock is held.
- Child exit code is passed through; bad arguments exit 2.
- `--log runs.csv` appends one row per run: started, finished, command, exit_code, lock_path, duration_ms.
- `--notify http://...` POSTs the same record as JSON after the run.
- `--timeout 30s` cancels a child that runs too long.

## Usage

```
go install github.com/olgaek08/flockrun@latest
flockrun --log runs.csv --notify http://127.0.0.1:8080/hook /tmp/export.lock -- ./export.sh
```

Sample `runs.csv`:

```
started,finished,command,exit_code,lock_path,duration_ms
2024-05-01T02:00:00Z,2024-05-01T02:00:12Z,./export.sh,0,/tmp/export.lock,12104
```

## Caveats

- flock is advisory and per open file; the lock file stays on disk after exit.
- Deleting the lock file mid-run lets a second process lock a fresh inode.
- Unix only. No Windows build, no cgo.

## Tests

```
go test ./...
```
