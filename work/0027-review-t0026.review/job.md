# 0027 — review of 0026 (M2 task 2 fix-forward)

agent: reviewer
files: []

## Why

Fix-forward dispatched from a clean tree by architect job 0014
(`work/0014-m2-search.architect/`): worker job 0026 repaired three
cases pinned by review 0025 (run 0024 is history — this patch is the
repair alone). You are the review: judge the patch cold.

## Do

Review the patch at `/tmp/0026/diff.patch` (178 lines): dispatch
restructuring in `internal/cli/cli.go` (a new `runStubCommand`, moved
`--url` validation, factored helpers), a comment fix and helper use in
`internal/cli/search.go`, and one additive line in
`internal/search/search.go`. The acceptance command the architect ran
green is `go build ./... && go vet ./... && gofmt -l . &&
go test ./... -count=1` (19 search cases, 24 M1 cases, 31
search-client cases).

Check the patch against what the fix-forward job required:

1. The stub commands (`read`, `doctor`, `instance up|down`) parse
   post-word arguments with a globals-only interspersed flagset and
   keep M1's semantics: `--help` → global usage exit 0, `--version` →
   version lines exit 0, unknown flag → exit 2 `invalid_flag`, changed
   `--url` validated with `usableHTTPURL`, then the unchanged M1 flow
   (doctor resolves first; post-word `--url` counts as configured).
2. Help/version win over `--url` validation in every position:
   `--url=garbage --help` → usage, `--url=garbage search --help` →
   search usage.
3. The 3xx branch of `search.Do` sets `Status` additively; nothing
   else in that file changed behaviour.
4. Nothing else changed: all previously green cases, `internal/config`,
   `internal/testutil` and every test untouched.

Pay particular attention to the dispatch restructuring — moved
validation is where regressions hide: check that the exit-4 hint path
(`blip search x` unconfigured), the bare-`instance` handling, the
global `--help`/`--version` before any command, and the `doctor`
resolution all still follow their M1 pins, and that a bad pre-command
`--url` is still rejected in every command that ends up using it.

Report every finding with `file:line` and the evidence from the patch,
what breaks and what would change. Then list `## Uncovered`: behaviours
from the four requirements above that no frozen case pins. You do not
rank, decide or edit; the architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your
  log is the deliverable.

## Read

- `/tmp/0026/diff.patch` — the patch under review, all of it
- `internal/cli/cli_test.go`, `internal/cli/config_test.go` — the M1
  pins the restructure must hold
- `internal/cli/search_test.go` — the frozen acceptance, for
  cross-checking coverage
- `internal/cli/cli.go`, `internal/cli/search.go`,
  `internal/search/search.go` — the touched source, for context

## Write

- your log at `work/0027-review-t0026.review/log.md`: findings with
  `file:line`, then `## Uncovered` as concrete cases

## Done when

- every finding carries its evidence, and each requirement is either
  pinned by a frozen case or listed in `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a claim cannot be
  checked from the patch and the files above → say so in the log rather
  than guessing
