---
agent: reviewer
milestone: M4 — read views (job 0063, task 3 fix review)
files: []
---

# 0088 — review the empty --section refusal

## Why

The fix for review 0086's finding landed in commit `362163c` (worker
0087). The frozen cases in `internal/cli/read_test.go` are the
contract.

## Do

Read the patch at `/tmp/0087/diff.patch` (range `d9a341c..362163c`,
file `internal/cli/read.go`). Judge:

- The refusal: any `--section` value empty after trimming → exit 2
  `invalid_flag`, the message naming `--section`; placed after the
  mutual-exclusion check so exclusion still wins.
- Nothing else moved: the M3 pins, the view plumbing pins, and the
  five green review pins are the boundary.
- Coverage: name any in-scope case left uncovered; weigh
  constructibility. The library is out of scope.

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0087/diff.patch` — the patch under review.
- `internal/cli/read.go` in full.
- `internal/cli/read_test.go` — the frozen cases (the contract).

## Done when

- A report in the own log at `work/0088-review-t0087.review/log.md`:
  findings with evidence, uncovered in-scope cases named, an explicit
  verdict that the frozen cases are satisfied with the boundary
  untouched.
