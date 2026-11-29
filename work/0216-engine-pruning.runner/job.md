---
agent: runner
architect: 0173
task: 7
files:
  - work/
---

## Why

D12/D13 of the measurement run (`~/plans/blip/defects.md`): 80 stock
engines enabled, one answering (google cse) on every query, duckduckgo
CAPTCHA'd — exactly the condition §13 set for lifting the pruning
deferral — and `doctor --probe` runs the whole enabled set sequentially,
82.6 s measured against §8's promised 10–25 s. The contract is frozen
in DESIGN §8 and DECISIONS 2026-11-27: the embedded settings prune to
a measured working set, every kept engine probed green live. This task
is measurement-first: probe candidates live on this machine, prune to
the green set, then freeze — never the other way round.


## Do

Run task 7 of `work/0173-m8-defects.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0173-m8-defects.architect/job.md` - task 7: the contract


## Done when

- task 7's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
