---
agent: reviewer
files: []
---

## Why

Fix review for task 4 (runner 0247): the shell branch's needs_js
message was hedged ("likely built by scripts") because a placeholder
shell is a body blip actually extracted, and the contract's honesty
clause (DECISIONS 2026-11-28) forbids claiming script-built text as
fact for any extracted body. The empty branch keeps the unhedged
message (no body extracted).

## Do

Read the patch at `/tmp/0253/diff.patch` (range `7cfe994..e3dc811`, a
one-message change in internal/read/extract.go). Judge it against the
frozen pins (`internal/read/extract_test.go`):
`TestExtractNeedsJSShellMessageHedged` (hedged, shell) and
`TestExtractNeedsJSShellEmptyMessageUnhedged` (unhedged, empty).
Findings with evidence; composed uncovered cases only if a real input
can reach them.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

## Read

- `/tmp/0253/diff.patch` - the patch under review
- `internal/read/extract.go` - changed by the patch (note the
  third message site, `extractionFailure`: reachable only when
  readability produced no article at all, so no body was extracted)
- internal/read/extract_test.go - the contract
- work/0250-needs-js-review.reviewer/log.md - the original finding

## Done when

- every finding carries evidence; uncovered cases are stated so a
  drafter can transcribe them without re-deriving them
