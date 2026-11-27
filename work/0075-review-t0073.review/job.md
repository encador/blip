---
agent: reviewer
milestone: M4 — read views (job 0063, task 2 review)
files: []
---

# 0075 — review task 2 (section + for)

## Why

Task 2 of M4 (architect job 0063) landed in commit `5eef62f` (worker
0073). The frozen cases in `internal/read/extract_test.go` are the
contract; this review judges the diff against them.

## Do

Read the patch at `/tmp/0073/diff.patch` (range `3240a54..5eef62f`,
files `internal/read/views.go`, `internal/read/rank.go`). Judge:

- Section matching: exact id first, exact title as fallback, first
  match on duplicates; all-or-nothing `no_section` naming every
  missing value; document order regardless of argument order; the cap
  dropping whole matched sections from the end with the M3 rules.
- Ranking: chunking at paragraph boundaries to ≤900 runes (heading
  carried by every passage, oversize paragraph whole, preamble
  heading-less); the BM25 constants and rune-count lengths as
  DECISIONS 2026-11-25 pins them; positive-only results; ties by
  document order; `no_match` only when every score is zero; the cap
  dropping the rank tail with the marker.
- Determinism: nothing in the pipeline may introduce
  run-to-run variation (map iteration, sort instability, time).
- The boundary: task 1's views, the default view and `Extract` are
  unchanged (their frozen cases are the contract, never restate what
  they pin).
- Coverage: any in-scope case the frozen tests leave uncovered — name
  each; a failing in-scope case rejects the run.

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0073/diff.patch` — the patch under review.
- `internal/read/views.go`, `internal/read/rank.go`,
  `internal/read/extract.go`, `internal/read/slug.go` in full.
- `internal/read/extract_test.go` — the frozen cases (the contract).
- `DECISIONS.md` 2026-11-25 — the positive-only and rune-length
  rules, the no_section and no_match entries.

## Done when

- A report in the own log at `work/0075-review-t0073.review/log.md`:
  findings with evidence, uncovered in-scope cases named, an explicit
  verdict on whether the frozen cases are satisfied with the boundary
  untouched.
