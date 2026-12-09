---
agent: runner
architect: 0399
task: 3
files:
  - work/
---

## Why

Point agents and newly drafted jobs to the existing `task check` gate.
Change only `AGENTS.md` apart from job records; preserve triggers, exceptions,
and gate semantics. Verify at the boundary with `task check`; no live run.

## Do

Run task 3 of `work/0399-managed-instance-output.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0399-managed-instance-output.architect/job.md` - task 3: the contract


## Done when

- task 3's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
