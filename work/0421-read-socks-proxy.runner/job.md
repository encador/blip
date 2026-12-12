---
agent: runner
architect: 0413
task: 3
files:
  - work/
---

## Why

Add explicit read-side SOCKS5 routing without widening destination policy or altering direct behavior. Reuse the shared proxy loader, preserve verified TLS and redirect handling, and report the selected endpoint only on proxied stdout entries. Keep live endpoint evidence private.

## Do

Run task 3 of `work/0413-managed-proxies-and-doctor.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0413-managed-proxies-and-doctor.architect/job.md` - task 3: the contract


## Done when

- task 3's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
