---
agent: reviewer
files: []
---

# 0060 — review of task 0059 (read CLI, multi-URL, exit codes)

## Why

Architect job 0038, task 3 (final): worker 0059 wired `read` into the
CLI. The patch below is the whole task diff; you review it against the
frozen contract. `internal/read` (tasks 1–2) is frozen library
context.

## Do

Review the patch for contract violations and defects: behaviour that
contradicts the frozen tests or the task rules below, and any
regression in the existing pins (search, config, dispatch order).

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0059/diff.patch` — the whole task diff (range 4b069e9..c5a0a54:
  `internal/cli/read.go`; the fixture correction 629eaa1 changed only
  the test file and is context, not your patch).
- The tests the patch must satisfy: `internal/cli/read_test.go` (all
  14 cases), and for regressions `internal/cli/search_test.go`,
  `internal/cli/cli_test.go`, `internal/cli/config_test.go`.
- `internal/cli/read.go`, `internal/cli/cli.go`, `internal/cli/search.go`
  (for context around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Task rules the patch implements: positional URLs or `-` (one URL per
stdin line; `-` plus positional and empty stdin → 2 `invalid_flag`);
`--max-chars` int, default 20000, non-numeric or negative → 2, 0 passes
to Extract's default; `--allow-private` through to one
`read.NewFetcher` per invocation built from every named URL; a
constructor error → 2 `invalid_flag`; per URL Fetch then Extract with
the code-to-exit mapping `blocked_target` 2, `needs_js`/`empty` 3,
`unreachable` 4, `http_error`/`too_large`/`redirect_blocked` 5; single
URL → one-element single-line JSON array (exit 0) or the stderr error
object with empty stdout; multi-URL → one input-order array, failed
entries exactly `{url, error:{code, message}}` without content, exit 0
if ≥1 produced content else 7; `read` never resolves an instance URL
(`--url` validated and ignored). No other behaviour may change.

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
