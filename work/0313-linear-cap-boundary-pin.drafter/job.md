---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Review found no behavior defects, but nominated prefix-inclusive exact fit and multiple dropped paragraph widths as valuable uncovered cases. Baseline for this pin is green; preserve current and pre-optimization output.

## Do

In `internal/read/extract_test.go` only, add one table-driven public `read.Extract` pin over one measured UTF-8 Markdown fixture: nonempty preamble, first section with heading and at least three paragraphs (at least two distinct-width dropped paragraphs, use UTF-8 for at least one), and a trailing headed section. Choose four caps, measured from the real default pipeline with the outline kept: whole content fits at exact width including final LF; one under drops last section whole; the preamble + first heading + first paragraph fits at exact inner width excluding final LF, dropping the other two paragraphs and trailing section with an exact mixed marker including summed chars; one under forces a line/rune cut with exact extra tail marker. Ensure all four assert exact content and correct decoded numeric/boolean fields (including outline length). Keep existing tests unchanged. Do not commit.

Runner review: the pin is approved, but its new header incorrectly says “task 2”; remove that header or identify it as Task 1. No other test changes are needed.

## Read

- `internal/read/extract_test.go` — existing public Extract cap tests and fixture idioms.

## Done when

All subcases measured green against the actual pipeline, fixture and cap measurement documented, and log names assertions and checks.

## Stop if

A case cannot be produced; record actual public output and why rather than loosening expected behavior.
