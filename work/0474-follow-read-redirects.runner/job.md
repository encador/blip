---
agent: runner
architect: 0465
task: 2
files:
  - work/
---

## Why

Task 1 is integrated. Task 2 removes only the read site limit; enforce five
hops globally per URL, checked destinations and no HTTPS downgrade.
Honor URL userinfo for its own request, never an inherited redirect, and
preserve redaction and search's fixed-origin rule. Use the approved
isolated lab and record reproducible acceptance evidence for close.

## Do

Run task 2 of `work/0465-read-views-and-redirects.architect/job.md` to delivered or blocked.
The `files: work/` list is for job records. Assign implementation and test changes to separate writer jobs within the task's scopes. Follow the runner role, including its narrow prose cleanup exception.


## Read

- `work/0465-read-views-and-redirects.architect/job.md` - task 2: the contract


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
