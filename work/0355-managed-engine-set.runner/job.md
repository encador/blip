---
agent: runner
architect: 0354
task: 1
files:
  - work/
---

## Why

M15 changes only embedded managed-engine selection and its existing pins.
The frozen list is seven, all enabled, including stock DuckDuckGo HTML
and Brave web regardless of upstream success. The five core engines and
the public lifecycle and search smoke are hard acceptance; do not equate
one provider's upstream failure to a failed configuration. Build the
baseline CLI from architect Base `e416ac42d184a8c51d9f2908ff47b1d02ccb4d0c`.
Keep all live work isolated. Capture enough of the live setup and checks
in the runner log to reproduce the matrix for the architect's close.

## Do

Run task 1 of `work/0354-managed-engine-set.architect/job.md` to delivered or blocked.
The task section is your contract; follow the runner cycle.


## Read

- `work/0354-managed-engine-set.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
