---
agent: reviewer
milestone: M4 — read views (job 0063, grammar close-out review)
files: []
---

# 0084 — review the grammar close-out

## Why

The grammar close-out landed in commits `0bc1e9b` (architect's fixture
correction per worker 0083's measured block) and `c3f1307` (worker
0083's `fenceStart` change). The frozen cases in
`internal/read/extract_test.go` are the contract.

## Do

Read the patch at `/tmp/0083/diff.patch` (range `fd3ed3b..c3f1307`).
The `rank.go` hunk is the code under review; the `extract_test.go`
hunks are the architect's recorded fixture correction (context, not a
review target). Judge:

- `fenceStart`: a line whose opening run of ≥3 backticks/tildes is
  followed by another backtick on the same line is prose — a real
  fence line's info string never carries backticks (CommonMark), and
  html2md writes only language names there. The line-start span
  shape must leave stripping active on and after its line.
- No other grammar behaviour moved: the fence pins
  (`TestExtractForFenceNeverSplit`, `TestExtractForLongFenceAtomic`,
  `TestExtractForLongFenceWithBlankLineAtomic`), the span pins
  (`TestExtractForInlineCodeSpansScore`,
  `TestExtractForEscapedBackticksNotSpans`,
  `TestExtractForSpanBodyBackslashCloses`, the compositions) and the
  destination pins all hold.
- `splitSections`/`splitParagraphs` untouched (pre-existing M3 shape
  is out of scope by the job's Do-not).
- Coverage: name any in-scope case left uncovered — weigh
  constructibility against html2md's measured rendering before
  reporting (percent-encoded parens, collapsed label breaks,
  escaped literal ticks, language-only info strings are the record).

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0083/diff.patch` — the patch under review.
- `internal/read/rank.go` in full.
- `internal/read/extract_test.go` — the frozen grammar pins (the
  contract).

## Done when

- A report in the own log at `work/0084-review-t0083.review/log.md`:
  findings with evidence, uncovered in-scope cases named with
  constructibility weighed, an explicit verdict on whether the frozen
  cases are satisfied with the boundary untouched.
