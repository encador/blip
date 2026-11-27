---
agent: runner
architect: 0173
task: 1
files:
  - work/
---

## Why

D1/D2 of the measurement run (`~/plans/blip/defects.md`): `--max-chars` is
not a cap — a headingless body is returned whole unmarked (RFC 9110:
454 346 chars at a 2000 cap, `truncated:false`), and an oversize first
section is kept whole (60 211 chars at a 5000 cap) while the marker claims
only the dropped sections; the same keep-it-whole lie sits in `capItems`
and `capJoined`, so every view inherits it. The contract is already
narrowed (DESIGN §7 cap block, DECISIONS 2026-11-27): one cascade, no
per-view variants — your task section is that contract's first
implementation.


## Do

Run task 1 of `work/0173-m8-defects.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0173-m8-defects.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
