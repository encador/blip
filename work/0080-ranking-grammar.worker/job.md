---
agent: worker
milestone: M4 — read views (job 0063, ranking-text re-split)
files:
  - internal/read/rank.go
---

# 0080 — the ranking-text grammar, completed

## Why

Three review rounds (0075, 0077, 0079) each found a new corner of the
same mechanism, so the tail is re-split with the complete grammar
decided up front rather than another corner patch. The frozen cases in
`internal/read/extract_test.go` now enumerate the whole grammar; one
of them fails against the current code:
`TestExtractForInlineCodeSpansScore` — `rankingText` strips
`](destination)` runs inside inline code spans, but inline code is
code: `handlers[i](request)` in backticks is not a link.

## Do

One change to the `rankingText` scanner in `internal/read/rank.go`:

- Inline code spans are exempt from destination stripping, exactly as
  fenced blocks are. A backtick span (the slug.go `inlinePieces`
  scanner is the pattern: a run of N backticks closes on the next run
  of N) is code text; its contents score verbatim, nothing inside it
  is stripped.

The grammar as a whole, already green and pinned — do not change any
other part of it:

- Fenced blocks: length-aware, whole, never split by
  `splitParagraphs` nor stripped by `rankingText`; content scores.
- Outside fences and spans: `](destination)` runs stripped with
  balanced parens and backslash escapes; link labels, image alt text
  and all ordinary text score.
- The BM25 length term measures the stripped text.

## Read

- `internal/read/extract_test.go` — the failing
  `TestExtractForInlineCodeSpansScore` (the contract) and the green
  grammar pins around it (`TestExtractForCodeTextScores`,
  `TestExtractForFenceNeverSplit`,
  `TestExtractForLongFenceWithBlankLineAtomic`,
  `TestExtractForLongFenceAtomic`,
  `TestExtractForParenDestinationStripped`,
  `TestExtractForLinkedImageLabelsScore`,
  `TestExtractForHeadingLinkLabelScores`,
  `TestExtractForMultilineLabelScores`).
- `internal/read/rank.go` — `rankingText`, `fenceStart`/`fenceEnds`,
  `stripDestinations`; `internal/read/slug.go` — `inlinePieces`' code
  span scanner (the pattern).

## Write

- `internal/read/rank.go` and the own log at
  `work/0080-ranking-grammar.worker/log.md`. Nothing else: no test
  edits, no other files, no commits.

## Done when

- `TestExtractForInlineCodeSpansScore` is green, the full suite (every
  grammar pin included) is green, and
  `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- The span exemption cannot satisfy a frozen pin without breaking
  another — stop with the measured evidence; do not trade pins.

## Do not

- Any other part of the grammar. Test edits of any kind.
