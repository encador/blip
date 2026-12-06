---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Loopback CLI review confirmed two trim compositions at c5cc14f. Both must be red on the current candidate, green at delivery.

## Do

Measure and pin at the public read.Extract/ExtractView boundary using existing extract test idioms. Case A `text/markdown`, exact `    Keep this opening paragraph.\n    ` followed by three backticks, then `\n\nTail text\n`; query `opening`. Expected one ranked passage with ordinary first-line prose trimmed to `Keep this opening paragraph.`, literal four spaces preceding the marker line, and tail unchanged (whole output equals original base). Candidate adds four spaces to first prose line. Case B `text/markdown`, four spaces + triple backticks + `long inline text ` repeated 8 + triple backticks + LF. Cap 15. Keep a rune-cut prefix with four literal spaces before the triple backticks, empty outline, truncated with a within-item marker. Candidate strips indent and synthesizes a fence (` ```long inline ` at first line without indent). Keep tests clear and don't pin unnecessary new marker totals.

## Read

- `internal/read/extract_test.go`, nearby public raw-line fence pins.

## Done when

Both intended reds only; measured and documented. No commit and only allowed test path and own log touched. Put scratch under `/tmp/0315/`.

## Stop if

The literals cannot be reproduced via public boundary or an existing pin must change.
