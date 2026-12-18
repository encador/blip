---
agent: runner
architect: 0511
task: 3
files:
  - work/
---

## Why

Give agents the exact uncapped size of each successful body result and
return decoded pass-through text faithfully when it fits. Reuse existing
assembly and cap rules for previews and for HTML/section bodies; update the
help and guide to teach that contract and the actual single/multi-URL split.
Do not add the optional multi-URL test beyond the approved job cases.

## Do

Run task 3 of `work/0511-read-stress-followups.architect/job.md` to delivered or blocked.
The `files: work/` list is for job records. Assign implementation and test changes to separate writer jobs within the task's scopes. Follow the runner role, including its narrow prose cleanup exception.


## Read

- `work/0511-read-stress-followups.architect/job.md` - task 3: the contract


## Done when

- task 3's acceptance is green, including required runtime checks
- each non-record change is attributed to a writer job or the allowed prose cleanup
- each retained writer return has its own completed review before advancing
- shipped runtime changes have independent tester evidence for the delivered candidate
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
