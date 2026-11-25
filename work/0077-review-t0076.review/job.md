---
agent: reviewer
milestone: M4 — read views (job 0063, task 2 fix review)
files: []
---

# 0077 — review the task 2 fix-forward

## Why

The fix for review 0075's four-plus-one accepted findings landed in
commit `2c1759d` (worker 0076). The frozen cases in
`internal/read/extract_test.go` are the contract.

## Do

Read the patch at `/tmp/0076/diff.patch` (range `dd17345..2c1759d`,
files `internal/read/rank.go`, `internal/read/views.go`). Judge:

- Fence tracking matches `splitSections`' (slug.go) and a fenced
  block is one atomic paragraph unit, whole even over 900.
- `packParagraphs`: greedy ≤900 packing with the heading carried,
  first paragraph always joining, oversize paragraphs whole; the
  preamble packs through the same path with heading-less passages.
- `capJoined` charges the blank-line joins (M3's `assemble`
  measurement) for section and for content; the outline and links
  caps stay weight-based (`capItems`) and untouched.
- A heading-only section emits its heading as a passage.
- The tokenizer strips link destinations
  (`stripLinkTargets`-style) so labels score and targets never, with
  emitted content still markdown.
- Coverage: any in-scope case this patch leaves uncovered — name
  each; a failing in-scope case rejects the run.
- No behaviour beyond the five named points changed; task 1's views
  and the default view are the boundary.

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0076/diff.patch` — the patch under review.
- `internal/read/rank.go`, `internal/read/views.go`,
  `internal/read/extract.go`, `internal/read/slug.go` in full.
- `internal/read/extract_test.go` — the frozen cases (the contract).

## Done when

- A report in the own log at `work/0077-review-t0076.review/log.md`:
  findings with evidence, uncovered in-scope cases named, an explicit
  verdict on whether the frozen cases are satisfied with the boundary
  untouched.
