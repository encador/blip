---
agent: runner
architect: 0221
task: 1
files:
  - work/
---

## Why

The stress test measured the budget contract broken end to end
(R1, `~/plans/blip/stress-test.md`, reproduced 2026-11-28):
`--links --max-chars 1` on a 5000-heading fixture returned 398 035
bytes with `chars: 0`, `truncated: false` — every array rides outside
the cap — and `--outline`, the one view an agent calls first, is
truncated by the *referenced body's* chars: 5 of 60 entries kept at the
default cap while the default view discloses its whole outline for
free. Phase 0 pinned the fix as an owner decision: the cap bounds the
**whole returned payload**, allocated navigation-first (outline first,
then `sections` metadata, then the main field from the remainder),
every field reporting its own omissions through the marker forms. This
task makes the code match that contract, and the small view-flag fix
rides along: an explicitly false flag selects nothing.

The frozen bars: 398 035 bytes / `truncated: false` at cap 1; the
asyncio-shaped 60-section page keeping 5 entries at `--outline` cap
20000; `--outline=false --links` exiting 2.

## Do

Run task 1 of `work/0221-m9-bounded-truths.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0221-m9-bounded-truths.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
