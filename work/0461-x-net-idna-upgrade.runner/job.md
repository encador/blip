---
agent: runner
architect: 0449
task: 2
files:
  - work/
---

## Why

Task 2 of M25 uses the first fixed `golang.org/x/net` release for the
tracked IDNA advisory. Change only `go.mod` and `go.sum`. Preserve existing
hostname and routing behavior and prove the candidate with the module
comparison, project gate, advisory scan and isolated CLI checks named
in the approved task.

## Do

Run task 2 of `work/0449-pool-failover-contract.architect/job.md` to delivered or blocked.
The `files: work/` list is for job records. Assign implementation and test changes to separate writer jobs within the task's scopes. Follow the runner role, including its narrow prose cleanup exception.


## Read

- `work/0449-pool-failover-contract.architect/job.md` - task 2: the contract


## Done when

- task 2's acceptance is green, including required runtime checks
- each non-record change is attributed to a writer job or the allowed prose cleanup
- each retained writer return has its own completed review before advancing
- shipped runtime changes have independent tester evidence for the delivered candidate
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
