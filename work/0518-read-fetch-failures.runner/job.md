---
agent: runner
architect: 0511
task: 2
files:
  - work/
---

## Why

Same-origin redirects send source fragments in Referer, and read's generic
transport outcomes hide identifiable causes or mislabel gzip corruption.
Task 2 narrows header redaction and makes existing error evidence useful
without touching destination policy, transport decoding or pool rotation.

## Do

Run task 2 of `work/0511-read-stress-followups.architect/job.md` to delivered or blocked.
The `files: work/` list is for job records. Assign implementation and test changes to separate writer jobs within the task's scopes. Follow the runner role, including its narrow prose cleanup exception.


## Read

- `work/0511-read-stress-followups.architect/job.md` - task 2: the contract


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
