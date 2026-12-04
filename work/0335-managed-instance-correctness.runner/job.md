---
agent: runner
architect: 0334
task: 1
files:
  - work/
---

## Why

M13's approved contract corrects three measured `instance up` failures:
returning an unverified recorded URL, accepting redirected readiness, and
creating with an unreadable matching-byte settings file. Integration has
frozen DESIGN §9–10 and appended the rationale to DECISIONS. Task 1 is the
whole milestone; leave doctor, runtime wire and other surfaces alone.

## Do

Run task 1 of `work/0334-managed-instance-correctness.architect/job.md` to delivered or blocked.
The task section is your contract; follow the runner cycle.


## Read

- `work/0334-managed-instance-correctness.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
