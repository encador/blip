---
agent: runner
architect: 0395
task: 1
files:
  - work/
---

## Why

M20 adds one manual dev VM convenience task. Build first, use Go's effective
native install directory, attempt teardown without restart, then install and
print the path. Teardown failure warns but does not block a successful copy.
Use only disposable verification as settled in task 1, and leave reproducible
closing checks and evidence under `/tmp/0395`.

## Do

Run task 1 of `work/0395-task-install.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0395-task-install.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
