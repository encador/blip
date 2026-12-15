---
agent: runner
architect: 0449
task: 1
files:
  - work/
---

## Why

Task 1 of M25 corrects three measured M24 failover mismatches: a complete
HTTP body with a broken gzip member was mistaken for a wire interruption;
Go replayed a pooled read GET on the same SOCKS endpoint after a close
before headers; and IPv4-mapped IPv6 and IPv4 spellings of one proxy spent
two attempts. Restore the existing contract and leave the dependency fix
to Task 2. Required CLI acceptance uses only the isolated fixtures and
limits in the approved architect job.

## Do

Run task 1 of `work/0449-pool-failover-contract.architect/job.md` to delivered or blocked.
The `files: work/` list is for job records. Assign implementation and test changes to separate writer jobs within the task's scopes. Follow the runner role, including its narrow prose cleanup exception.


## Read

- `work/0449-pool-failover-contract.architect/job.md` - task 1: the contract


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
