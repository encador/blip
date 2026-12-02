---
agent: drafter
files:
  - internal/cli/read_test.go
---

## Why

The 0306 review filed five uncovered read-behavior cases; four are pure
compositions of behaviors already pinned at the internal/read package
boundary (fetch_test.go pins the body cap, the 5-hop limit, the bad-Location
refusal and the status-decides rule; extract_test.go pins the start-tag
guard). The one representative worth a CLI pin is http_error's exit: nothing
at the CLI boundary pins that a non-2xx final status is exit 5 with	error.code http_error — the exact claim read's exit-5 line now makes.

## Do

Add one behavioural, table-driven (or single-case, joining the file's
idioms) test to internal/cli/read_test.go: `blip read <url>` where the
fixture (httptest server, the file's existing idiom) answers 404 with a
short text/html body. Expected: exit 5, stderr a single-line JSON error
with error.code http_error, stdout empty. Follow the existing helpers in
that file for running the CLI and parsing stderr — do not invent a new
harness. Comment the pin with its provenance (0306 review, representative
of the discarded permutations, which are pinned in internal/read).

The test must be GREEN immediately (the behavior is correct and pinned at
package level; this pin ties the help claim to the CLI boundary). Run the
full internal/cli suite and the gate:
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.
Commit with subject `0307 rep-pin: <what>` and body
`Log: work/0307-rep-pin.drafter/log.md`.

## Read

- work/0306-review-fix-slice.reviewer/log.md - the uncovered cases
- internal/cli/read_test.go - the idioms and helpers
- internal/read/fetch_test.go - the package-level pins behind the
  discarded permutations

## Done when

- the representative pin is green, suite and gate green
- tests committed on task/0300-help-truths

## Stop if

- the behavior measures false at the CLI boundary — report, do not adjust
  the expectation silently
