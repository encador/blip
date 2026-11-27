---
agent: runner
architect: 0123
task: 5
files:
  - work/
---

## Why

The closing smoke found a defect the Fake could not see: nerdctl's
`ps -q` lists short ids, the state record carries the full id, and
the idempotent `up`'s labelled comparison is exact — so a perfectly
healthy recorded container mismatches. The live fixture the failed
run left (state file + healthy labelled container at 127.0.0.1:33047)
stays untouched on this machine: the architect re-runs the smoke
against it after your fix, and a fixed `up` must turn it into exit 0.
Task 5's section in job 0123 carries the measured wire facts and the
case list; the Fake gains the short-id mode that models them.


## Do

Run task 5 of `work/0123-m6-instance.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0123-m6-instance.architect/job.md` - task 5: the contract


## Done when

- task 5's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
