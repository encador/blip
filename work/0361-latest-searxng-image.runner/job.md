---
agent: runner
architect: 0360
task: 1
files:
  - work/
---

## Why

The hardcoded dated default prevents upstream image updates. A tag-only change still skips the pull on the healthy reuse path and cannot detect a moved tag. M16 keeps healthy reuse by comparing the actual immutable image against the refreshed target, after state guards and before any destructive work. DESIGN and DECISIONS are frozen on integration; execute only the task 1 contract.

## Do

Run task 1 of `work/0360-latest-searxng-image.architect/job.md` to delivered or blocked.
The task section is your contract; follow the runner cycle.


## Read

- `work/0360-latest-searxng-image.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
