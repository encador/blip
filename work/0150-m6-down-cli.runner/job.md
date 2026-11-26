---
agent: runner
architect: 0123
task: 4
files:
  - work/
---

## Why

M6 task 4 closes the milestone's surface: `instance down` and the real
CLI branch — the M1 stub retires, `blip instance up [--runtime] [--image]`
and `down` speak the frozen `instance.Up`/`Down` (task 3, 43 pins), the
2026-11-26 error registry renders through the §3 stderr object, and the
deferred `--` entry (DECISIONS 2026-11-24) resolves here. The
adjudications folded into DESIGN §9 at 9451d3b are contract — read them
with the task-4 section. The drafter re-freezes the stub-era cli cases
(`TestStubCommandURLPrecedence` and the usage-text asserts) to the new
contract; usage keeps a Commands section.


## Do

Run task 4 of `work/0123-m6-instance.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0123-m6-instance.architect/job.md` - task 4: the contract


## Done when

- task 4's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
