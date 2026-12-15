---
agent: runner
architect: 0413
task: 1
files:
  - work/
---

## Why

Simplify doctor to its existing enabled-engine probe path before the proxy tasks. Preserve the preflight, full engine identity, and offline behavior while removing the two engine-selection flags.

## Do

Run task 1 of `work/0413-managed-proxies-and-doctor.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0413-managed-proxies-and-doctor.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
