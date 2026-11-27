---
agent: runner
architect: 0123
task: 1
files:
  - work/
---

## Why

M6 task 1 lays the package everything else consumes: `internal/runtime`
— the `Backend` abstraction, §9's detection order, the Docker Engine
API client (docker and podman compat, one code path) and the exported
`Fake`. Tasks 2–4 (nerdctl, `instance up`, `down` + CLI) all speak this
surface, so its shape is the phase-0 contract plus the task-1 section
of job 0123 — every decision the section leaves open is yours. The
measured facts the client rests on (unversioned Engine API paths, the
create/inspect body shapes, dialable-socket detection) are in the
architect job's `## Why` and `## Read`.


## Do

Run task 1 of `work/0123-m6-instance.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0123-m6-instance.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
