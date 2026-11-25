---
agent: reviewer
milestone: M4 — read views (job 0063, task 3 second fix review)
files: []
---

# 0090 — review the view-value trims

## Why

The trim fix for review 0088's finding landed in commit `90d921b`
(worker 0089). The frozen cases in `internal/cli/read_test.go` are
the contract.

## Do

Read the patch at `/tmp/0089/diff.patch` (range `c125d82..90d921b`,
file `internal/cli/read.go`). Judge:

- Each `--section` value trimmed once, the refusal and the selection
  both using the trimmed value; `--for` trimmed the same way.
- Exclusion still wins over both refusals; both still precede the
  fetch.
- Nothing else moved: the M3 pins and the view plumbing pins are the
  boundary.
- Coverage: name any in-scope case left uncovered; weigh
  constructibility. The library is out of scope.

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0089/diff.patch` — the patch under review.
- `internal/cli/read.go` in full.
- `internal/cli/read_test.go` — the frozen cases (the contract).

## Done when

- A report in the own log at `work/0090-review-t0089.review/log.md`:
  findings with evidence, uncovered in-scope cases named, an explicit
  verdict that the frozen cases are satisfied with the boundary
  untouched.
