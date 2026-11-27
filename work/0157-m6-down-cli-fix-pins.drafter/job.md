---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Review 0156 of the task-4 fix (writer 0155, runner 0150) found no
defects, only five uncovered cases — all compositions of
already-pinned rules (state-remove failure, list failure,
first-failure-wins, NotFound tolerance). Per the triage rule, two
representatives are pinned instead of each permutation.

## Do

Transcribe review 0156's composed cases into
`internal/instance/instance_test.go`, in the existing down-case
idioms. Measure each through the real Fake pipeline first — these
should be green as composed; if one is not, report it, do not
invent around it.

1. **State-remove failure does not stop the sweep** (review case 1):
   the state path is a non-empty directory (`state.Load` therefore
   fails, no record), one labelled container seeded — `Down`
   sweeps the container (stop+remove recorded), exits 4
   `runtime_error` with one JSON object naming the state path
   (`remove <path>`), empty stdout.
2. **First failure wins, the sweep continues** (review cases 3/5
   composed): seeded recorded container + state + one labelled
   leftover, `fake.Fail("stop")` — the leftover's stop fails too,
   but its remove is attempted and succeeds (NotFound-less), the
   state file is deleted, exit 4 `runtime_error` naming
   `stop container seeded-1` (the first failure), empty stdout, one
   JSON object. Adjust the injection as needed to keep the leftover
   removable (e.g. FailNext on the first stop only) as long as the
   pinned facts hold: first-failure message, state deleted, every
   container attempted.

Freeze, run the suite: both green, everything else green. Do not
commit.

## Read

- `work/0156-m6-down-cli-fix-review.reviewer/log.md` — the composed
  cases
- `internal/instance/down.go` — the best-effort flow
- `internal/instance/instance_test.go` — the down helpers

## Done when

- both cases written, measured green, the whole suite green, your
  log records it

## Stop if

- a composed case is not green on the current tree — report the
  measured difference
