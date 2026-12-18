---
agent: runner
architect: 0500
task: 1
files:
  - work/
---

## Why

Deliver M28's first-party skill and Rex-style help split without changing
search/read behavior or touching actual user skills. The contract and cases
are frozen in architect job 0500. The owner explicitly excluded locks and
interruption recovery. Keep the root short, with usage, three command names,
the existing flags, and pointers to `blip <command> --help` and
`blip skill show`; only command names in the menus should gain TTY cyan.
The closing audit needs the independent bounded built-candidate smoke evidence
for both destinations, path reporting (including skip and partial failure),
owned-only removal, and plain guide/JSON versus interactive menus.

## Do

Run task 1 of `work/0500-skill-and-help.architect/job.md` to delivered or blocked.
The `files: work/` list is for job records. Assign implementation and test changes to separate writer jobs within the task's scopes. Follow the runner role, including its narrow prose cleanup exception.


## Read

- `work/0500-skill-and-help.architect/job.md` - task 1: the contract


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
