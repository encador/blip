---
agent: reviewer
milestone: M4 — read views (job 0063, ranking-grammar re-split review)
files: []
---

# 0082 — review the ranking-grammar re-split (0080 + 0081)

## Why

The re-split of the ranking-text tail landed in commits `8dcbe3b`
(worker 0080, inline code spans exempt) and `a9a3de3` (worker 0081,
escaped backticks are not delimiters). This one review covers both:
the frozen cases in `internal/read/extract_test.go` are the contract.

## Do

Read the combined patch at `/tmp/0080/diff.patch` (range
`b69082d..a9a3de3`, file `internal/read/rank.go`). Judge:

- The span rule complete: a run of N backticks opens, the next run of
  N closes (escape-aware on both ends — a `\`-escaped tick never
  opens or closes); span content is verbatim, nothing inside
  stripped; an unpaired run stays literal.
- Fence exemption and `destinationEnd`'s balanced parsing unchanged
  and still correct against their pins.
- The BM25 length term still measures the stripped text.
- Coverage: name any in-scope case the frozen tests leave uncovered.
  Weigh constructibility before reporting a corner: html2md's actual
  rendering is the pipeline's only input (measured on the record:
  parens in destinations arrive percent-encoded; label breaks
  collapse; a literal prose tick arrives as `` \` ``). Corners no real
  page can render are out of scope by the same evidence rule that
  discarded the tilde and nested-paren cases.
- No behaviour beyond the span rule changed; task 1's views, the
  outline/links caps, `splitParagraphs`, and the default view are the
  boundary.

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0080/diff.patch` — the combined patch under review.
- `internal/read/rank.go` in full; `internal/read/slug.go` — the
  `escapable`/`inlinePieces` patterns the rule mirrors.
- `internal/read/extract_test.go` — the frozen cases (the contract),
  in particular the grammar pins: `TestExtractForInlineCodeSpansScore`,
  `TestExtractForCodeTextScores`,
  `TestExtractForEscapedBackticksNotSpans`,
  `TestExtractForFenceNeverSplit`,
  `TestExtractForLongFenceAtomic`,
  `TestExtractForLongFenceWithBlankLineAtomic`,
  `TestExtractForParenDestinationStripped`,
  `TestExtractForLinkedImageLabelsScore`,
  `TestExtractForHeadingLinkLabelScores`,
  `TestExtractForMultilineLabelScores`,
  `TestExtractForPlainLengthParity`.

## Done when

- A report in the own log at `work/0082-review-t0080.review/log.md`:
  findings with evidence, uncovered in-scope cases named with their
  constructibility weighed, an explicit verdict on whether the frozen
  cases are satisfied with the boundary untouched.
