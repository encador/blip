---
agent: runner
architect: 0326
task: 1
files:
  - work/
---

## Why

M12 corrects two CLI mismatches without changing the underlying budget
or URL routing: the read help must explain the per-URL shared budget
and its omission-marker exception, and the fallback parsers must enforce
DESIGN §3's top-level-only `--version` rule. The architect job contains
measured baseline evidence, the frozen argument cases and file scopes,
and the disposable built-CLI acceptance check. No other PLAN issues
are assigned to this task.

## Do

Run task 1 of `work/0326-cli-contract-cleanup.architect/job.md` to delivered or blocked.
The task section is your contract; follow the runner cycle.


## Read

- `work/0326-cli-contract-cleanup.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
