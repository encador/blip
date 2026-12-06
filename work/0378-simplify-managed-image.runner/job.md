---
agent: runner
architect: 0377
task: 1
files:
  - work/
---

## Why

M17 follows user approval to remove M16's automatic digest and alias management, keeping upstream `:latest` for new instances and healthy reuse without a pull. Prepare the scoped reverse with the approved `git revert --no-commit` procedure; reuse the pre-M16 tests and make only the required default/help changes and focused coverage additions. DESIGN and DECISIONS are already frozen on integration. Validate the existing M16 container and cold path using the task's isolated live check.

## Do

Run task 1 of `work/0377-simplify-managed-image.architect/job.md` to delivered or blocked.
The task section is your contract; follow the runner cycle.


## Read

- `work/0377-simplify-managed-image.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
