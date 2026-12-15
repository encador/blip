---
agent: runner
architect: 0399
task: 1
files:
  - work/
---

## Why

Make refresh explicit and bound teardown to attributable resources. Add the
fixed fail-fast directory lock, cold creation or healthy reuse without
replacement, and truthful lifecycle output. Task 1 uses disposable behavior
fixtures and the literal project gate; no live managed run yet.

## Do

Run task 1 of `work/0399-managed-instance-output.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0399-managed-instance-output.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
