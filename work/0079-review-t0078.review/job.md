---
agent: reviewer
milestone: M4 — read views (job 0063, task 2 second fix review)
files: []
---

# 0079 — review the ranking-text completion

## Why

The completion of the targets-never-score rule landed across commits
`c75e0f4` (worker 0078's `rank.go`, with its block log) and the
architect's pin corrections (`26c27ea`) that unblocked it. The frozen
cases in `internal/read/extract_test.go` are the contract.

## Do

Read the patch at `/tmp/0078/diff.patch` (range `ea983e3..26c27ea`).
The `internal/read/rank.go` hunks are the code under review; the
`extract_test.go` hunks are the architect's recorded pin corrections
(worker 0078's measured block proved the fixtures defective —
title-duplicate headings, wrong call shape) and are context, not
review targets. Judge:

- `rankingText`: fence-aware (opens on ≥3 backticks/tildes, closes on
  a same-char run at least the opening length — an inner ``` stays
  inert), and outside fences strips `](destination)` runs with
  balanced-paren and backslash-escape parsing (the slug.go linkLabel
  grammar), keeping labels and all ordinary text including code.
- The BM25 length term measures the same stripped text the tokenizer
  sees, so destination length cannot move a score (the parity pin).
- `stripLinkTargets` in `extract.go` is untouched and `plainBody`'s
  M3 threshold behaviour with it is unchanged.
- Coverage: any in-scope case the frozen tests leave uncovered —
  name each; a failing in-scope case rejects the run.
- No behaviour beyond the three named points changed; task 1's
  views, the outline/links caps and the default view are the
  boundary.

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0078/diff.patch` — the patch under review.
- `internal/read/rank.go`, `internal/read/extract.go`,
  `internal/read/slug.go` in full.
- `internal/read/extract_test.go` — the frozen cases (the contract).

## Done when

- A report in the own log at `work/0079-review-t0078.review/log.md`:
  findings with evidence, uncovered in-scope cases named, an explicit
  verdict on whether the frozen cases are satisfied with the boundary
  untouched.
