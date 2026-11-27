---
agent: worker
milestone: M4 — read views (job 0063, ranking-text follow-on)
files:
  - internal/read/rank.go
---

# 0081 — escaped backticks are not span delimiters

## Why

Worker 0080's own report named the one remaining corner of the span
rule, and the frozen pin `TestExtractForEscapedBackticksNotSpans`
(`internal/read/extract_test.go`) fails against the current code: a
literal prose backtick renders as `\``, and `stripDestinations` pairs
two of them into a span, shielding a real link's destination between
them — the destination scores. CommonMark: a backslash-escaped
backtick cannot open or close a code span.

## Do

In `stripDestinations` (`internal/read/rank.go`), a backslash that
precedes a backtick (or any escapable character) is consumed with its
character when scanning for span delimiters — the escaped backtick is
literal text, never an opener or closer. Everything else in the
grammar is green and pinned; change nothing else.

## Read

- `internal/read/extract_test.go` — the failing
  `TestExtractForEscapedBackticksNotSpans` (the contract) and the
  green span pins (`TestExtractForInlineCodeSpansScore`,
  `TestExtractForCodeTextScores`).
- `internal/read/rank.go` — `stripDestinations`, `codeSpanEnd`;
  `internal/read/slug.go` — the `escapable`/escape-consumption
  pattern.

## Write

- `internal/read/rank.go` and the own log at
  `work/0081-escaped-backticks.worker/log.md`. Nothing else.

## Done when

- `TestExtractForEscapedBackticksNotSpans` is green, the full suite is
  green, `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- The fix cannot satisfy a frozen pin without breaking another —
  stop with the measured evidence.

## Do not

- Any other part of the grammar. Test edits of any kind.
