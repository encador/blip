---
agent: runner
architect: 0392
task: 1
files:
  - work/
---

## Why

M19 replaces the M18 helper and check script with three go-task workflows.
Live verification uses the dedicated dev VM's normal current-user rootless
nerdctl and Blip state, with existing managed Blip teardown authorized. Task 1
fixes the artifact at `./bin/blip` and leaves product behavior unchanged.
Preserve reproducible closing verification commands and runner evidence under
`/tmp/0392`; exercise live checks once on the delivered candidate.

## Do

Run task 1 of `work/0392-simplify-dev-workflows.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0392-simplify-dev-workflows.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
