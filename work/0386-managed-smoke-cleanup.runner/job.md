---
agent: runner
architect: 0385
task: 1
files:
  - work/
---

## Why

Port the reviewed setup prototype to Go, pin bounded cleanup on setup failure and interruption, and add the POSIX gate wrapper. The scope and cases are settled in task 1. Start by applying the exact preserved baseline `git stash apply 2b51813f7a06ba30880237004656b64f0d62099b` on the task branch; do not pop or drop it. The untracked Python helper is reference-only, not part of delivery. Use job-owned scratch and preserve the scenario, wrapper acceptance fixture, and exact rerun commands for the architect's close. Only the required live check pulls the real default SearXNG image from Docker Hub; no public engine queries.

## Do

Run task 1 of `work/0385-managed-smoke-cleanup.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0385-managed-smoke-cleanup.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
