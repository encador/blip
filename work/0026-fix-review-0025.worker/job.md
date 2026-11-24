# 0026 — M2 task 2 fix-forward: review 0025 cases

agent: worker
files:
  - internal/cli/cli.go
  - internal/cli/search.go
  - internal/search/search.go (additive only: the 3xx branch sets Status; no other behaviour changes)

## Why

Fix-forward for worker job 0024 (named in
`work/0024-cli-search-retry.worker/`): its run is rejected on three
cases pinned by review 0025 (test commit d74fa20); every other case is
green and not yours to touch. The three failures share one root cause:
`SetInterspersed(false)` stopped the top-level flagset from seeing
globals after the command word, so the non-search commands lost M1's
handling of them, and `--url` validation started hiding the help.

## Do

Three failures to fix, and nothing else:

1. `TestGlobalsAfterCommandWord` — restore M1's semantics for the
   stub commands (`read`, `doctor`, `instance up|down`): after the
   command word, parse the remaining arguments with a globals-only
   `pflag.FlagSet` (interspersed, as the top level was in M1):
   `--help` → the global usage, exit 0; `--version` → the version
   lines, exit 0; an unknown flag → exit 2 `invalid_flag`; a changed
   `--url` validated with the existing `usableHTTPURL`. Then the M1
   flow continues unchanged: `doctor` resolves the instance first
   (exit 4 `no_url` when unconfigured, the changed `--url` counts as
   configured) and ends in its stub; `read`/`instance` end in their
   stubs.
2. `TestHelpWinsOverURLValidation` — M1 checked `--help`/`--version`
   before validating a passed `--url`, and the search path must keep
   that order in both positions: `--url=garbage --help` prints the
   global usage (exit 0), and `--url=garbage search --help` prints the
   search usage (exit 0). The practical shape: hold the top-level
   `--url` validation until after the command's own flagset has been
   parsed for help/version (search already parses its own repeated
   globals), instead of validating before dispatch.
3. `TestExternalBangNoLocation` — a 3xx without `Location` must name
   the status: `external bang redirect (status 302) not followed`.
   The CLI fallback prints `search.Error.Status`, which `search.Do`
   never sets on the 3xx branch — set it there (one additive line in
   `internal/search/search.go`; do not change any other behaviour of
   that branch or file).

Also align the misleading comment the review flagged
(`internal/cli/search.go`'s post-command `--url` "wins" note — state
the actual precedence: a passed `--url` is validated in either
position; a bad one in either position is exit 2).

Then run the full suite: all of `internal/cli` (now 19 search cases
plus the M1 files) and `internal/search` (31 cases) must pass in
`go test ./... -count=1`, with build, vet and gofmt clean.

## Do not

- Do not touch any test, `internal/testutil/`, `internal/config/`, or
  any behaviour beyond the three cases and the comment; do not add
  dependencies; do not implement `read`, `doctor` or `instance`.

## Read

- `internal/cli/search_test.go` — the three failing cases and the 16
  green search cases you must not regress
- `internal/cli/cli_test.go`, `internal/cli/config_test.go` — the M1
  pins the fix must restore, not reshape
- `internal/cli/cli.go` — the dispatch and where the top-level
  validation now runs
- `internal/cli/search.go` — the search flagset and error mapping
- `internal/search/search.go` — the 3xx branch (`KindExternalBang`)

## Write

- `internal/cli/cli.go`, `internal/cli/search.go`, and the one
  additive line in `internal/search/search.go`
- your log at `work/0026-fix-review-0025.worker/log.md`

## Done when

- `go test ./internal/cli/ -count=1` and `go test ./... -count=1` are
  fully green (19 search cases, 24 M1 cases, 31 search-client cases)
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean

## Stop if

- a pinned case seems wrong or unpassable for a reason this job does
  not cover → `Blocked:` with the case and the run output
- a fix would alter any green case's behaviour → stop and report which
- the same failure survives two fixes → stop, report the commands you ran
