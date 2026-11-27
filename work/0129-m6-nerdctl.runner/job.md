---
agent: runner
architect: 0123
task: 2
files:
  - work/
---

## Why

M6 task 2 replaces the `nerdctlBackend` stub task 1 left in
`internal/runtime/runtime.go` with the exec-based CLI backend — the one
runtime this machine actually has, so it is also the path the closing
live smoke rides. The Backend surface is frozen (task 1, 28 pins); this
task implements its nerdctl half. The caveats that make nerdctl
special are contract, not judgment: the port is allocated in Go
(rootless auto-allocation is not implemented upstream), no `--rm`, the
settings file is bind-mounted read-only as a file. Every measured fact
the argv rests on (docker-shape `inspect --format {{json .}}` with a
sha `.Image`, `ps -a --filter label=… -q`, `stop -t`) is in job
0123's `## Why` and the task-2 section; the runtime.go stub removal is
in your writer's file scope — check the task section as edited today.


## Do

Run task 2 of `work/0123-m6-instance.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0123-m6-instance.architect/job.md` - task 2: the contract


## Done when

- task 2's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
