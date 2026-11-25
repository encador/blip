---
agent: worker
milestone: M4 — read views (job 0063, task 3 second fix-forward)
files:
  - internal/cli/read.go
---

# 0089 — trim the view values

## Why

Review 0088's accepted finding: `--section` refuses values that are
empty after trimming but passes the surviving values untrimmed, and
`--for` never trims at all. The M3 URL rule (D13: shell padding is
not part of the value) decides it. Two frozen cases in
`internal/cli/read_test.go` fail against the current code:
`TestReadSectionPaddedValueTrims`, `TestReadForBlankRefused`.

## Do

In `readView` (`internal/cli/read.go`):

- Trim every `--section` value once — the refusal test and the
  selection both use the trimmed value.
- Trim `--for` — the emptiness refusal (already exit 2
  `invalid_flag`) and the query both use the trimmed value, so
  `--for "   "` is refused like `--for ""`.

Nothing else moves: exclusion still wins over both refusals, both
still precede the fetch, and every other pin is the boundary.

## Read

- `internal/cli/read_test.go` — the two failing frozen cases and the
  green siblings (`TestReadSectionEmptyValueRefused`,
  `TestReadForEmptyQueryRefused`, the exclusion and refusal pins).
- `internal/cli/read.go` — `readView`, `runRead`; `readNamedURLs`'
  trim idiom (the precedent).

## Write

- `internal/cli/read.go` and the own log at
  `work/0089-trim-view-values.worker/log.md`. Nothing else.

## Done when

- The two failing frozen cases are green, the full suite is green,
  `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- The fix cannot satisfy a frozen pin without breaking another —
  stop with the measured evidence.

## Do not

- Behaviour beyond the two trims. Test edits of any kind.
