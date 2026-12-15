---
agent: runner
architect: 0465
task: 1
files:
  - work/
---

## Why

`read` currently spends budget on outlines in unselected views. M26 Task 1
removes ranking, gives each view only its own JSON data fields and never
emits a clipped link. Test selected empty arrays, omission flags, and
unchanged body/section truncation. Leave fetch, redirects and URL
credentials for Task 2; the contract documents already cover both tasks.

## Do

Run task 1 of `work/0465-read-views-and-redirects.architect/job.md` to delivered or blocked.
The `files: work/` list is for job records. Assign implementation and test changes to separate writer jobs within the task's scopes. Follow the runner role, including its narrow prose cleanup exception.


## Read

- `work/0465-read-views-and-redirects.architect/job.md` - task 1: the contract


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
