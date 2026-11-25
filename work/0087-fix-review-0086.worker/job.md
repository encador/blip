---
agent: worker
milestone: M4 — read views (job 0063, task 3 fix-forward)
files:
  - internal/cli/read.go
---

# 0087 — refuse the empty --section value

## Why

Review 0086's accepted finding: `--section ""` reaches
`read.ExtractView` unchecked while `--for ""` is refused — the same
rationale ("an empty value names nothing to select") applies. The
frozen case `TestReadSectionEmptyValueRefused`
(`internal/cli/read_test.go`) fails against the current code.

## Do

In `readView` (`internal/cli/read.go`): any `--section` value that is
empty after trimming → exit 2 `invalid_flag` (the `--for ""`
idiom — same message shape, naming `--section`). Nothing else changes;
the five green plumbing pins around the frozen case are the boundary.

## Read

- `internal/cli/read_test.go` — the failing
  `TestReadSectionEmptyValueRefused` and the green siblings
  (`TestReadForEmptyQueryRefused`, the exclusion and guard pins).
- `internal/cli/read.go` — `readView`, `runRead`.

## Write

- `internal/cli/read.go` and the own log at
  `work/0087-fix-review-0086.worker/log.md`. Nothing else.

## Done when

- `TestReadSectionEmptyValueRefused` is green, the full suite is
  green, `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- The fix cannot satisfy a frozen pin without breaking another —
  stop with the measured evidence.

## Do not

- Behaviour beyond the empty-value refusal. Test edits of any kind.
