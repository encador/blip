---
agent: runner
architect: 0308
task: 2
files:
  - work/
---

## Why

M11 task 2 corrects the measured fence disagreements using the raw-line rule
frozen in DESIGN §7 and in the approved task section. Task 1 has landed; its
fit and budget behavior remains pinned. Use the named fresh loopback smoke
and this project gate (formatting output fails the gate):

    go build ./... && go vet ./... && fmt="$(gofmt -l .)" && \
        { [ -z "$fmt" ] || { printf '%s\n' "$fmt"; false; }; } && \
        go test ./... -count=1

## Do

Run task 2 of `work/0308-read-bounds-and-fences.architect/job.md` to delivered or blocked.
The task section is your contract; follow the runner cycle.


## Read

- `work/0308-read-bounds-and-fences.architect/job.md` - task 2: the contract


## Done when

- task 2's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
