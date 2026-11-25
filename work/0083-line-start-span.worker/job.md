---
agent: worker
milestone: M4 — read views (job 0063, grammar close-out)
files:
  - internal/read/rank.go
---

# 0083 — a line-start code span is not a fence

## Why

The last red pin of the ranking-text grammar:
`TestExtractForLineStartSpanIsNotAFence` (`internal/read/
extract_test.go`) — html2md renders a paragraph starting with
`<code>```</code>` as `` ```` ``` ```` opens… ``, and `fenceStart`
(`internal/read/rank.go`) reads the leading run as a fence that never
closes in its passage, so `stripDestinations` skips the rest and a
link destination after it scores.

## Do

One change to `fenceStart`: a fence line is a line whose opening run
of ≥3 backticks (or tildes) is followed by **no further backtick on
the same line** (CommonMark forbids backticks in a fence's info
string; html2md writes only a language name there). A line carrying
another backtick after the run — the line-start span shape — is not a
fence; process it as ordinary text (the span scanner handles its own
delimiters).

Everything else in the grammar is green and pinned; change nothing
else. `splitSections`/`splitParagraphs` share the prefix-toggle shape
and are pre-existing M3 behaviour outside this job's scope — do not
change them.

## Read

- `internal/read/extract_test.go` — the failing
  `TestExtractForLineStartSpanIsNotAFence` (the contract) and the
  green fence pins (`TestExtractForFenceNeverSplit`,
  `TestExtractForLongFenceAtomic`,
  `TestExtractForLongFenceWithBlankLineAtomic`).
- `internal/read/rank.go` — `fenceStart`, `fenceEnds`,
  `stripDestinations`.

## Write

- `internal/read/rank.go` and the own log at
  `work/0083-line-start-span.worker/log.md`. Nothing else.

## Done when

- `TestExtractForLineStartSpanIsNotAFence` is green, the full suite
  is green, `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- The fix cannot satisfy a frozen pin without breaking another —
  stop with the measured evidence.

## Do not

- `splitSections`, `splitParagraphs`, or any other part of the
  grammar. Test edits of any kind.
