---
agent: runner
architect: 0308
task: 1
files:
  - work/
---

## Why

M11 task 1 fixes the measured quadratic prefix fitting without changing the
shared read budget or rendered output. The approved section freezes the pins,
same-machine benchmarks, and fresh loopback CLI acceptance. Use this project
gate (formatting output fails the gate):

    go build ./... && go vet ./... && fmt="$(gofmt -l .)" && \
        { [ -z "$fmt" ] || { printf '%s\n' "$fmt"; false; }; } && \
        go test ./... -count=1

## Do

Run task 1 of `work/0308-read-bounds-and-fences.architect/job.md` to delivered or blocked.
The task section is your contract; follow the runner cycle.


## Read

- `work/0308-read-bounds-and-fences.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
