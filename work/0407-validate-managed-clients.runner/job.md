---
agent: runner
architect: 0399
task: 2
files:
  - work/
---

## Why

Verify managed state before SearXNG HTTP without changing flag/env behavior.
Reuse the approved structural checks and retain command-specific output.
Acceptance includes isolated cases, the literal gate, and the approved direct
live scenario on normal rootless dev-VM state at delivery.

## Do

Run task 2 of `work/0399-managed-instance-output.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0399-managed-instance-output.architect/job.md` - task 2: the contract


## Done when

- task 2's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
