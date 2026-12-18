---
agent: runner
architect: 0511
task: 1
files:
  - work/
---

## Why

A held-open stdin pipe prevents either command from responding to process
cancellation, and `net/http` can emit a non-JSON log line on stderr before
Blip's structured error. Repair the two process boundaries without changing
network cancellation, caps, routes, or argument behavior. Task 1's scoped
cases and local candidate checks are the acceptance; no live requests.

## Do

Run task 1 of `work/0511-read-stress-followups.architect/job.md` to delivered or blocked.
The `files: work/` list is for job records. Assign implementation and test changes to separate writer jobs within the task's scopes. Follow the runner role, including its narrow prose cleanup exception.


## Read

- `work/0511-read-stress-followups.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- each non-record change is attributed to a writer job or the allowed prose cleanup
- each retained writer return has its own completed review before advancing
- shipped runtime changes have independent tester evidence for the delivered candidate
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
