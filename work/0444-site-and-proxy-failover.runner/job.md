---
agent: runner
architect: 0443
task: 1
files:
  - work/
---

## Why

M24 Task 1: the owner measured HTTP 202 challenges on `site:` queries, so
reject the operator locally with a clear diagnostic instead of sending a
doomed request. Frozen rules (DESIGN §6, DECISIONS 2026-12-14): in CLI
query validation, after the existing stdin, blank-query and rune-cap
checks and before resolving proxy settings, reject any
whitespace-delimited field beginning with `site:` case-insensitively,
including after one leading `-`, bare included, for argv and stdin alike;
no substring test inside other words or URLs. Exit 2 `invalid_flag`,
empty stdout, one stderr JSON error with the fixed message
`specifying a site with site: is not supported`, never echoing the query
or site value. One removable validation check plus one composed
search-help line, appearing verbatim in top-level help. All other
queries keep their existing behavior; a missing winning proxy file still
reports the query diagnostic, not a proxy error.

## Do

Run task 1 of `work/0443-site-and-proxy-failover.architect/job.md` to delivered or blocked.
The task section is your contract and defines your source/test edit scope. The `files: work/` list is for your job records only. Follow the runner cycle.


## Read

- `work/0443-site-and-proxy-failover.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green, including required runtime checks
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, acceptance contradicts the contract or cannot run within
  its constraints, or the same failure survives two fixes
